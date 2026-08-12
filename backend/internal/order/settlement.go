package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	rediscache "feedsystem_video_go/internal/middleware/redis"
)

type SettlementService struct {
	repo  *Repository
	cache *rediscache.Client
}

func NewSettlementService(repo *Repository, cache *rediscache.Client) *SettlementService {
	return &SettlementService{repo: repo, cache: cache}
}

// Settle 支付成功 → 结算：更新订单状态 + 支付单状态
func (s *SettlementService) Settle(ctx context.Context, req SettleRequest) error {
	if req.OutTradeNo == "" {
		return errors.New("out_trade_no is required")
	}

	// 1. 查单
	order, err := s.repo.FindByOutTradeNo(ctx, req.OutTradeNo)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}
	if order.Status == "paid" {
		return nil // 幂等
	}
	if order.Status != "locked" {
		return fmt.Errorf("order status is %s, cannot settle", order.Status)
	}

	// 2. 更新订单 + 支付单
	if err := s.repo.MarkPaid(ctx, req.OutTradeNo); err != nil {
		return err
	}
	if err := s.repo.MarkPaymentPaid(ctx, req.OutTradeNo); err != nil {
		return err
	}

	// 3. 写入热门销量 ZSet（Feed 热门流数据源）
	if s.cache != nil {
		hotKey := s.cache.Key("feedmall:hot:sales:1h")
		_ = s.cache.ZincrBy(ctx, hotKey, order.GoodsID, 1)
		_ = s.cache.Expire(ctx, hotKey, 2*time.Hour)

		dayKey := s.cache.Key("feedmall:hot:sales:day")
		_ = s.cache.ZincrBy(ctx, dayKey, order.GoodsID, 1)
		_ = s.cache.Expire(ctx, dayKey, 24*time.Hour)
	}

	return nil
}
