package http

import (
	"feedsystem_video_go/internal/account"
	"feedsystem_video_go/internal/middleware/jwt"
	"feedsystem_video_go/internal/middleware/ratelimit"
	"feedsystem_video_go/internal/middleware/requestid"
	rediscache "feedsystem_video_go/internal/middleware/redis"
	"feedsystem_video_go/internal/social"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetUserRouter(db *gorm.DB, cache *rediscache.Client) *gin.Engine {
	r := gin.Default()
	r.Use(requestid.Middleware())
	SetupMetrics(r)
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Printf("SetTrustedProxies failed: %v", err)
	}

	r.GET("/healthz", func(c *gin.Context) {
		reqID, _ := c.Get("requestID")
		c.JSON(200, gin.H{"status": "ok", "service": "user-service", "request_id": reqID})
	})
	r.Static("/static", "./.run/uploads")

	// 限流
	loginLimiter := ratelimit.Limit(cache, "account_login", 10, time.Minute, ratelimit.KeyByIP)
	registerLimiter := ratelimit.Limit(cache, "account_register", 5, time.Hour, ratelimit.KeyByIP)

	// 账号模块
	accountRepo := account.NewAccountRepository(db)
	accountSvc := account.NewAccountService(accountRepo, cache)
	accountHandler := account.NewAccountHandler(accountSvc)

	accountGroup := r.Group("/api/v1/account")
	{
		accountGroup.POST("/register", registerLimiter, accountHandler.CreateAccount)
		accountGroup.POST("/login", loginLimiter, accountHandler.Login)
		accountGroup.POST("/refresh", accountHandler.Refresh)
		accountGroup.POST("/findByID", accountHandler.FindByID)
		accountGroup.POST("/findByUsername", accountHandler.FindByUsername)
		accountGroup.POST("/getProfile", func(c *gin.Context) {
			// 简化：直接调 findById
			accountHandler.FindByID(c)
		})
	}
	protectedAccount := accountGroup.Group("")
	protectedAccount.Use(jwt.JWTAuth(accountRepo, cache))
	{
		protectedAccount.POST("/logout", accountHandler.Logout)
		protectedAccount.POST("/rename", accountHandler.Rename)
		protectedAccount.POST("/uploadAvatar", accountHandler.UploadAvatar)
		protectedAccount.POST("/updateProfile", accountHandler.UpdateProfile)
	}

	// 社交模块（关注）
	socialRepo := social.NewSocialRepository(db)
	socialSvc := social.NewSocialService(socialRepo, accountRepo, nil, cache)
	socialHandler := social.NewSocialHandler(socialSvc)
	socialGroup := r.Group("/api/v1/social")
	protectedSocial := socialGroup.Group("")
	protectedSocial.Use(jwt.JWTAuth(accountRepo, cache))
	{
		protectedSocial.POST("/follow", socialHandler.Follow)
		protectedSocial.POST("/unfollow", socialHandler.Unfollow)
		protectedSocial.POST("/getAllFollowers", socialHandler.GetAllFollowers)
		protectedSocial.POST("/getAllVloggers", socialHandler.GetAllVloggers)
		protectedSocial.POST("/getCounts", socialHandler.GetCounts)
	}

	return r
}
