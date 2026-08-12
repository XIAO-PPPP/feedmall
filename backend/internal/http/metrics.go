package http

import (
	"feedsystem_video_go/internal/middleware/metrics"

	"github.com/gin-gonic/gin"
)

// SetupMetrics 给 Gin Engine 加指标中间件和 /metrics 端点
func SetupMetrics(r *gin.Engine) {
	r.Use(metrics.Middleware())
	r.GET("/metrics", metrics.Handler)
}
