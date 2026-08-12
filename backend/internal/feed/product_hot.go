package feed

import (
	"context"
	"strconv"
	"time"

	"feedsystem_video_go/internal/product"
	rediscache "feedsystem_video_go/internal/middleware/redis"

	"github.com/gin-gonic/gin"
)

// HotProductHandler 热门商品流
type HotProductHandler struct {
	cache        *rediscache.Client
	productRepo  *product.Repository
	seckillCache *product.SeckillCache
}

func NewHotProductHandler(cache *rediscache.Client, repo *product.Repository, sc *product.SeckillCache) *HotProductHandler {
	return &HotProductHandler{cache: cache, productRepo: repo, seckillCache: sc}
}

// ListHot GET /api/v1/feed/products/hot?window=1h
func (h *HotProductHandler) ListHot(c *gin.Context) {
	window := c.DefaultQuery("window", "1h")
	hotKey := product.GetHotSalesKey(window)

	// 1. 从 ZSet 取 TOP 50
	ctx, cancel := context.WithTimeout(c.Request.Context(), 50*time.Millisecond)
	defer cancel()

	members, err := h.cache.ZRevRange(ctx, hotKey, 0, 49)
	if err != nil || len(members) == 0 {
		// Redis 不可用 → 降级查 MySQL
		h.listFromDB(c)
		return
	}

	// 2. 批量查商品详情
	var goodsIDs []string
	for _, m := range members {
		if _, err := strconv.ParseUint(m, 10, 64); err == nil {
			goodsIDs = append(goodsIDs, m)
		}
	}

	products, err := h.productRepo.BatchGetByGoodsIDs(c.Request.Context(), goodsIDs)
	if err != nil || len(products) == 0 {
		h.listFromDB(c)
		return
	}

	seckillMap := h.seckillCache.BatchCheck(c.Request.Context(), goodsIDs)

	// 按 ZSet 原始顺序排列
	byID := make(map[string]product.Product, len(products))
	for _, p := range products {
		byID[p.GoodsID] = p
	}
	cards := make([]FeedCard, 0, len(members))
	for _, m := range members {
		if p, ok := byID[m]; ok {
			s := seckillMap[p.GoodsID]
			cards = append(cards, FeedCard{
				ID:           p.GoodsID,
				CoverURL:     p.CoverURL,
				Title:        p.Name,
				Price:        p.OriginalPrice,
				StoreName:    p.StoreName,
				IsSeckill:    s.Active,
				SeckillPrice: s.SeckillPrice,
				SeckillTag:   s.Tag,
			})
		}
	}
	c.JSON(200, cards)
}

func (h *HotProductHandler) listFromDB(c *gin.Context) {
	products, _ := h.productRepo.ListNewest(c.Request.Context(), 0, 50)
	if products == nil {
		products = []product.Product{}
	}
	cards := make([]FeedCard, len(products))
	for i, p := range products {
		cards[i] = FeedCard{
			ID:        p.GoodsID,
			CoverURL:  p.CoverURL,
			Title:     p.Name,
			Price:     p.OriginalPrice,
			StoreName: p.StoreName,
		}
	}
	c.JSON(200, cards)
}
