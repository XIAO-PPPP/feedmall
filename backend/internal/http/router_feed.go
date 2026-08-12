package http

import (
	"feedsystem_video_go/internal/feed"
	"feedsystem_video_go/internal/middleware/jwt"
	"feedsystem_video_go/internal/middleware/requestid"
	rediscache "feedsystem_video_go/internal/middleware/redis"
	"feedsystem_video_go/internal/product"
	"feedsystem_video_go/internal/account"
	"feedsystem_video_go/internal/video"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetFeedRouter 注册 Feed 服务的路由（精简版——只包含 Feed 流 + 视频查询）。
func SetFeedRouter(db *gorm.DB, cache *rediscache.Client) *gin.Engine {
	r := gin.Default()
	r.Use(requestid.Middleware())
	SetupMetrics(r)
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Printf("SetTrustedProxies failed: %v", err)
	}

	r.GET("/healthz", func(c *gin.Context) {
		reqID, _ := c.Get("requestID")
		c.JSON(200, gin.H{"status": "ok", "service": "feed-service", "request_id": reqID})
	})
	r.Static("/static", "./.run/uploads")

	// Repository 层
	productRepo := product.NewRepository(db)
	videoRepo := video.NewVideoRepository(db)
	likeRepo := video.NewLikeRepository(db)
	accountRepo := account.NewAccountRepository(db)
	seckillCache := product.NewSeckillCache(cache)

	// ====== 原有视频 Feed 流（不变） ======
	feedRepo := feed.NewFeedRepository(db)
	feedSvc := feed.NewFeedService(feedRepo, likeRepo, cache)
	feedHandler := feed.NewFeedHandler(feedSvc)

	videoFeedGroup := r.Group("/api/v1/feed")
	{
		videoFeedGroup.Use(jwt.SoftJWTAuth(accountRepo, cache))
		videoFeedGroup.POST("/listLatest", feedHandler.ListLatest)
		videoFeedGroup.POST("/listLikesCount", feedHandler.ListLikesCount)
		videoFeedGroup.POST("/listByPopularity", feedHandler.ListByPopularity)
		videoFeedGroup.POST("/listByTag", feedHandler.ListByTag)
	}
	protectedVideoFeed := videoFeedGroup.Group("")
	protectedVideoFeed.Use(jwt.JWTAuth(accountRepo, cache))
	{
		protectedVideoFeed.POST("/listByFollowing", feedHandler.ListByFollowing)
	}

	// ====== 商品 Feed 流（4 种） ======
	newestHandler := feed.NewNewestProductHandler(productRepo, seckillCache)
	hotHandler := feed.NewHotProductHandler(cache, productRepo, seckillCache)
	nearbyHandler := feed.NewNearbyProductHandler(cache, productRepo, seckillCache)
	followingHandler := feed.NewFollowingProductHandler(productRepo, seckillCache)

	productFeedGroup := r.Group("/api/v1/feed/products")
	{
		productFeedGroup.GET("/newest", newestHandler.ListNewest)
		productFeedGroup.GET("/hot", hotHandler.ListHot)
		productFeedGroup.GET("/nearby", nearbyHandler.ListNearby)
	}
	protectedProductFeed := productFeedGroup.Group("")
	protectedProductFeed.Use(jwt.JWTAuth(accountRepo, cache))
	{
		protectedProductFeed.GET("/following", followingHandler.ListFollowing)
	}

	// ====== 视频查询 ======
	videoSvc := video.NewVideoService(videoRepo, cache, nil)
	videoH := video.NewVideoHandler(videoSvc, nil)
	vidGroup := r.Group("/api/v1/video")
	{
		vidGroup.POST("/listByAuthorID", videoH.ListByAuthorID)
		vidGroup.POST("/getDetail", videoH.GetDetail)
	}

	return r
}
