package product

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	rediscache "feedsystem_video_go/internal/middleware/redis"
)

type SeckillCache struct {
	cache *rediscache.Client
}

func NewSeckillCache(cache *rediscache.Client) *SeckillCache {
	return &SeckillCache{cache: cache}
}

type SeckillStatus struct {
	Active      bool   `json:"active"`
	SeckillPrice string `json:"seckill_price,omitempty"`
	StockLeft   int    `json:"stock_left"`
	Tag         string `json:"tag,omitempty"`
}

// BatchCheck 批量查询商品秒杀状态（一次 Redis Pipeline）
func (sc *SeckillCache) BatchCheck(ctx context.Context, goodsIDs []string) map[string]SeckillStatus {
	result := make(map[string]SeckillStatus, len(goodsIDs))
	if sc.cache == nil {
		return result
	}

	cacheKeys := make([]string, len(goodsIDs))
	for i, id := range goodsIDs {
		cacheKeys[i] = sc.cache.Key("feedmall:seckill:%s", id)
	}

	cacheCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()

	results, err := sc.cache.MGet(cacheCtx, cacheKeys...)
	if err != nil {
		return result
	}

	for i, res := range results {
		if res != nil {
			if str, ok := res.(string); ok {
				var status SeckillStatus
				if err := json.Unmarshal([]byte(str), &status); err == nil {
					result[goodsIDs[i]] = status
				}
			}
		}
	}
	return result
}

// SetSeckillStatus 缓存秒杀状态
func (sc *SeckillCache) SetSeckillStatus(ctx context.Context, goodsID string, status SeckillStatus) error {
	if sc.cache == nil {
		return nil
	}
	b, _ := json.Marshal(status)
	key := sc.cache.Key("feedmall:seckill:%s", goodsID)
	return sc.cache.SetBytes(ctx, key, b, 5*time.Minute)
}

// GetStockKey Redis 库存 Key
func (sc *SeckillCache) GetStockKey(goodsID string) string {
	return sc.cache.Key("feedmall:stock:%s", goodsID)
}

// GetTakeLimitKey Redis 限购 Key
func (sc *SeckillCache) GetTakeLimitKey(goodsID string, userID uint) string {
	return sc.cache.Key("feedmall:limit:%s:%d", goodsID, userID)
}

// GetOrderCacheKey 订单幂等缓存 Key
func (sc *SeckillCache) GetOrderCacheKey(outTradeNo string) string {
	return sc.cache.Key("feedmall:order:%s", outTradeNo)
}

// GetLockKey 分布式锁 Key
func (sc *SeckillCache) GetLockKey(goodsID string, userID uint) string {
	return sc.cache.Key("feedmall:lock:%s:%d", goodsID, userID)
}

// GetHotSalesKey 热门 ZSet Key
func GetHotSalesKey(window string) string {
	return fmt.Sprintf("feedmall:hot:sales:%s", window)
}

// GetStoresGeoKey 店铺 GEO Key
func GetStoresGeoKey() string {
	return "feedmall:lbs:stores"
}
