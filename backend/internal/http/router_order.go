package http

import (
	"feedsystem_video_go/internal/middleware/requestid"
	rediscache "feedsystem_video_go/internal/middleware/redis"
	"feedsystem_video_go/internal/order"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetOrderRouter(db *gorm.DB, cache *rediscache.Client) *gin.Engine {
	r := gin.Default()
	r.Use(requestid.Middleware())
	SetupMetrics(r)
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Printf("SetTrustedProxies failed: %v", err)
	}

	r.GET("/healthz", func(c *gin.Context) {
		reqID, _ := c.Get("requestID")
		c.JSON(200, gin.H{"status": "ok", "service": "order-service", "request_id": reqID})
	})

	orderRepo := order.NewRepository(db)
	lockSvc := order.NewLockService(orderRepo, cache)
	settleSvc := order.NewSettlementService(orderRepo, cache)
	refundSvc := order.NewRefundService(orderRepo)
	orderHandler := order.NewHandler(lockSvc, settleSvc, refundSvc, orderRepo)

	orderGroup := r.Group("/api/v1/order")
	{
		orderGroup.POST("/lock", orderHandler.Lock)
		orderGroup.POST("/settle", orderHandler.Settle)
		orderGroup.POST("/refund", orderHandler.Refund)
		orderGroup.GET("/:out_trade_no", orderHandler.GetOrder)
	}

	// 支付超时扫描
	order.StartTimeoutScanner(orderRepo, refundSvc)

	return r
}
