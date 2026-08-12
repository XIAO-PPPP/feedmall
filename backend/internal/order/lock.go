package order

import (
	"context"
	"errors"
	"time"

	rediscache "feedsystem_video_go/internal/middleware/redis"

	"gorm.io/gorm"
)

var (
	ErrOrderExists   = errors.New("order already exists")
	ErrStockNotEnough = errors.New("stock not enough")
	ErrTakeLimit      = errors.New("take limit exceeded")
	ErrLockFailed     = errors.New("lock failed")
)

type LockService struct {
	repo  *Repository
	cache *rediscache.Client
}

func NewLockService(repo *Repository, cache *rediscache.Client) *LockService {
	return &LockService{repo: repo, cache: cache}
}

// Lock 锁单主流程：幂等检查 → 分布式锁 → 校验库存 → 创建订单 → 支付单
// 只保留直接购买路径，暂不实现拼团。
func (s *LockService) Lock(ctx context.Context, req LockRequest) (*LockResult, error) {
	if req.GoodsID == "" || req.OutTradeNo == "" || req.UserID == 0 {
		return nil, errors.New("invalid lock request")
	}

	// 1. 幂等检查：已存在订单 → 直接返回
	existing, err := s.repo.FindByOutTradeNo(ctx, req.OutTradeNo)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return &LockResult{
			OutTradeNo:  existing.OutTradeNo,
			GoodsID:     existing.GoodsID,
			SeckillPrice: existing.SeckillPrice,
			Status:      existing.Status,
			Created:     false,
		}, nil
	}

	// 2. 分布式锁（防止并发超卖）
	lockKey := s.cache.Key("feedmall:lock:%s:%d", req.GoodsID, req.UserID)
	token, locked, err := s.cache.Lock(ctx, lockKey, 10*time.Second)
	if err != nil || !locked {
		return nil, ErrLockFailed
	}
	defer func() {
		_ = s.cache.Unlock(context.Background(), lockKey, token)
	}()

	// 3. 锁内双重检查
	existing, _ = s.repo.FindByOutTradeNo(ctx, req.OutTradeNo)
	if existing != nil {
		return &LockResult{
			OutTradeNo:  existing.OutTradeNo,
			GoodsID:     existing.GoodsID,
			SeckillPrice: existing.SeckillPrice,
			Status:      existing.Status,
			Created:     false,
		}, nil
	}

	// 4. 检查秒杀库存（Redis）
	stockKey := s.cache.Key("feedmall:stock:%s", req.GoodsID)
	stockLeft, err := s.cache.DecrBy(ctx, stockKey, 1)
	if err != nil || stockLeft < 0 {
		// 库存不足，回滚
		if stockLeft < 0 {
			_, _ = s.cache.IncrBy(ctx, stockKey, 1)
		}
		return nil, ErrStockNotEnough
	}

	// 5. 检查限购
	limitKey := s.cache.Key("feedmall:limit:%s:%d", req.GoodsID, req.UserID)
	count, err := s.cache.IncrBy(ctx, limitKey, 1)
	if err == nil && count > 1 { // 初版每人限购 1 件
		_, _ = s.cache.IncrBy(ctx, stockKey, 1) // 回滚库存
		_, _ = s.cache.IncrBy(ctx, limitKey, -1)
		return nil, ErrTakeLimit
	}

	// 6. 创建订单 + 支付单（事务）
	seckillPrice := "0.01" // 简化：从 Redis 或 DB 获取实际秒杀价
	order := &Order{
		OutTradeNo:  req.OutTradeNo,
		UserID:      req.UserID,
		GoodsID:     req.GoodsID,
		SeckillPrice: seckillPrice,
		Status:      "locked",
		LockedAt:    time.Now(),
	}

	err = s.repo.TxLock(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		payment := &Payment{
			OutTradeNo: req.OutTradeNo,
			PayAmount:  seckillPrice,
			Status:     "pending",
		}
		return tx.Create(payment).Error
	})
	if err != nil {
		// 回滚 Redis
		_, _ = s.cache.IncrBy(ctx, stockKey, 1)
		_, _ = s.cache.IncrBy(ctx, limitKey, -1)
		return nil, err
	}

	// 7. 缓存订单结果（幂等缓存，30 分钟）
	cacheKey := s.cache.Key("feedmall:order:%s", req.OutTradeNo)
	if s.cache != nil {
		_ = s.cache.SetBytes(context.Background(), cacheKey, []byte("locked"), 30*time.Minute)
	}
	_ = s.cache.Expire(ctx, limitKey, 24*time.Hour)

	return &LockResult{
		OutTradeNo:  req.OutTradeNo,
		GoodsID:     req.GoodsID,
		SeckillPrice: seckillPrice,
		Status:      "locked",
		ExpireAt:    time.Now().Add(30 * time.Minute).Format(time.RFC3339),
		Created:     true,
	}, nil
}

