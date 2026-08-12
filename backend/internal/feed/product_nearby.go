package feed

import (
	"strconv"

	"feedsystem_video_go/internal/product"
	rediscache "feedsystem_video_go/internal/middleware/redis"

	"github.com/gin-gonic/gin"
)

// NearbyProductHandler 附近流
type NearbyProductHandler struct {
	cache        *rediscache.Client
	productRepo  *product.Repository
	seckillCache *product.SeckillCache
}

func NewNearbyProductHandler(cache *rediscache.Client, repo *product.Repository, sc *product.SeckillCache) *NearbyProductHandler {
	return &NearbyProductHandler{cache: cache, productRepo: repo, seckillCache: sc}
}

// ListNearby GET /api/v1/feed/products/nearby?lng=116.40&lat=39.90&radius=5000
func (h *NearbyProductHandler) ListNearby(c *gin.Context) {
	lngStr := c.DefaultQuery("lng", "0")
	latStr := c.DefaultQuery("lat", "0")
	radiusStr := c.DefaultQuery("radius", "5000")

	lng, _ := strconv.ParseFloat(lngStr, 64)
	lat, _ := strconv.ParseFloat(latStr, 64)
	radius, _ := strconv.ParseFloat(radiusStr, 64)
	if radius <= 0 {
		radius = 5000
	}

	if h.cache != nil && lng != 0 && lat != 0 {
		// Redis GEO 查询附近店铺
		geoKey := product.GetStoresGeoKey()
		locations, err := h.cache.GeoSearch(c.Request.Context(), geoKey, lng, lat, radius, 50)
		if err == nil && len(locations) > 0 {
			storeIDs := make([]string, 0, len(locations))
			for _, loc := range locations {
				storeIDs = append(storeIDs, loc.Name)
			}
			products, err := h.productRepo.ListByStores(c.Request.Context(), storeIDs, 0, 50)
			if err == nil && len(products) > 0 {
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
				return
			}
		}
	}

	// 降级：查最新商品
	products, _ := h.productRepo.ListNewest(c.Request.Context(), 0, 50)
	if products == nil {
		products = []product.Product{}
	}
	cards := make([]FeedCard, len(products))
	for i, p := range products {
		cards[i] = FeedCard{
			ID: p.GoodsID, CoverURL: p.CoverURL, Title: p.Name,
			Price: p.OriginalPrice, StoreName: p.StoreName,
		}
	}
	c.JSON(200, cards)
}
