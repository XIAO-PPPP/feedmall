package http

import (
	"feedsystem_video_go/internal/middleware/requestid"
	rediscache "feedsystem_video_go/internal/middleware/redis"
	"feedsystem_video_go/internal/product"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetProductRouter 注册商品服务的路由（商品 + 秒杀活动 + 管理后台）。
func SetProductRouter(db *gorm.DB, cache *rediscache.Client) *gin.Engine {
	r := gin.Default()
	r.Use(requestid.Middleware())
	SetupMetrics(r)
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Printf("SetTrustedProxies failed: %v", err)
	}

	r.GET("/healthz", func(c *gin.Context) {
		reqID, _ := c.Get("requestID")
		c.JSON(200, gin.H{"status": "ok", "service": "product-service", "request_id": reqID})
	})

	productRepo := product.NewRepository(db)
	seckillCache := product.NewSeckillCache(cache)
	productHandler := product.NewHandler(productRepo, seckillCache)

	// 公开接口
	r.GET("/api/v1/products", productHandler.ListProducts)
	r.GET("/api/v1/products/:goods_id/seckill-status", func(c *gin.Context) {
		goodsID := c.Param("goods_id")
		statuses := seckillCache.BatchCheck(c.Request.Context(), []string{goodsID})
		if s, ok := statuses[goodsID]; ok {
			c.JSON(200, s)
		} else {
			c.JSON(200, gin.H{"active": false})
		}
	})

	// 内部批量接口（Feed 服务调用）
	r.POST("/internal/products/batch", productHandler.BatchGetProducts)

	// 管理员接口
	adminGroup := r.Group("/api/v1/admin")
	{
		adminGroup.POST("/products", productHandler.CreateProduct)
		adminGroup.PUT("/products/:goods_id", productHandler.UpdateProduct)
		adminGroup.DELETE("/products/:goods_id", productHandler.DeleteProduct)
		adminGroup.POST("/seckill", productHandler.CreateSeckill)
		adminGroup.GET("/seckill", productHandler.ListSeckillActivities)
		adminGroup.GET("/seckill/:activity_id/status", productHandler.GetSeckillStatus)
	}

	return r
}
