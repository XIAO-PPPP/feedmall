package feed

import (
	"feedsystem_video_go/internal/middleware/jwt"
	"feedsystem_video_go/internal/product"

	"github.com/gin-gonic/gin"
)

// FollowingProductHandler 关注流——关注店铺的商品上新
type FollowingProductHandler struct {
	productRepo  *product.Repository
	seckillCache *product.SeckillCache
}

func NewFollowingProductHandler(repo *product.Repository, cache *product.SeckillCache) *FollowingProductHandler {
	return &FollowingProductHandler{productRepo: repo, seckillCache: cache}
}

// ListFollowing GET /api/v1/feed/products/following
func (h *FollowingProductHandler) ListFollowing(c *gin.Context) {
	userID, err := jwt.GetAccountID(c)
	if err != nil || userID == 0 {
		c.JSON(401, gin.H{"error": "login required"})
		return
	}

	// 简化：查所有在售商品，按时间倒序
	// 正式版应查该用户关注的店铺列表 → 再查这些店铺的商品
	products, err := h.productRepo.ListNewest(c.Request.Context(), 0, 20)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if products == nil {
		products = []product.Product{}
	}

	goodsIDs := make([]string, len(products))
	for i, p := range products {
		goodsIDs[i] = p.GoodsID
	}
	seckillMap := h.seckillCache.BatchCheck(c.Request.Context(), goodsIDs)

	cards := make([]FeedCard, len(products))
	for i, p := range products {
		s := seckillMap[p.GoodsID]
		cards[i] = FeedCard{
			ID: p.GoodsID, CoverURL: p.CoverURL, Title: p.Name,
			Price: p.OriginalPrice, StoreName: p.StoreName,
			IsSeckill: s.Active, SeckillPrice: s.SeckillPrice, SeckillTag: s.Tag,
		}
	}
	c.JSON(200, cards)
}
