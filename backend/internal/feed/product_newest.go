package feed

import (
	"feedsystem_video_go/internal/product"

	"github.com/gin-gonic/gin"
)

// NewestProductHandler 最新商品流
type NewestProductHandler struct {
	productRepo  *product.Repository
	seckillCache *product.SeckillCache
}

func NewNewestProductHandler(repo *product.Repository, cache *product.SeckillCache) *NewestProductHandler {
	return &NewestProductHandler{productRepo: repo, seckillCache: cache}
}

// ListNewest GET /api/v1/feed/products/newest?page=1&size=20
func (h *NewestProductHandler) ListNewest(c *gin.Context) {
	page := 0
	size := 20
	products, err := h.productRepo.ListNewest(c.Request.Context(), page, size)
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
			ID:          p.GoodsID,
			CoverURL:    p.CoverURL,
			Title:       p.Name,
			Price:       p.OriginalPrice,
			StoreName:   p.StoreName,
			IsSeckill:   s.Active,
			SeckillPrice: s.SeckillPrice,
			SeckillTag:  s.Tag,
		}
	}
	c.JSON(200, cards)
}

// FeedCard 商品 Feed 卡片
type FeedCard struct {
	ID           string `json:"id"`
	CoverURL     string `json:"cover_url"`
	Title        string `json:"title"`
	Price        string `json:"price"`
	StoreName    string `json:"store_name"`
	IsSeckill    bool   `json:"is_seckill"`
	SeckillPrice string `json:"seckill_price,omitempty"`
	SeckillTag   string `json:"seckill_tag,omitempty"`
}
