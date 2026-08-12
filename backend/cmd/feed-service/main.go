package main

import (
	"context"
	"feedsystem_video_go/internal/config"
	"feedsystem_video_go/internal/db"
	apphttp "feedsystem_video_go/internal/http"
	rediscache "feedsystem_video_go/internal/middleware/redis"
	"feedsystem_video_go/internal/observability"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found; continuing")
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "configs/config.yaml"
	}
	log.Printf("[feed-service] Loading config from %s", configPath)
	cfg, usedDefault, err := config.LoadLocalDev(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	if usedDefault {
		log.Printf("Config File %s not found, using default local config", configPath)
	}

	// 连接数据库（只读 feed 所需数据：videos + products）
	sqlDB, err := db.NewDB(cfg.Database)
	if err != nil {
		log.Fatalf("[feed-service] Failed to connect database: %v", err)
	}
	defer db.CloseDB(sqlDB)
	log.Printf("[feed-service] Database connected")

	// 连接 Redis（Feed 缓存 + 热门 ZSet + GEO）
	var cache *rediscache.Client
	redisClient, err := rediscache.NewFromEnv(&cfg.Redis)
	if err != nil {
		log.Printf("[feed-service] Redis config error (cache disabled): %v", err)
	} else {
		pingCtx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		if err := redisClient.Ping(pingCtx); err != nil {
			log.Printf("[feed-service] Redis not available (cache disabled): %v", err)
			_ = redisClient.Close()
		} else {
			defer redisClient.Close()
			cache = redisClient
			log.Printf("[feed-service] Redis connected")
		}
	}

	// Pprof
	pprofServer, err := observability.NewPprofServer(
		"FeedService",
		cfg.ObservabilityConfig.Pprof.Enabled,
		"localhost:6062",
	)
	if err != nil {
		log.Printf("[feed-service] Failed to start pprof: %v", err)
	}
	if pprofServer != nil {
		defer pprofServer.Close()
	}

	// 设置路由（只注册 Feed + 视频相关路由）
	r := apphttp.SetFeedRouter(sqlDB, cache)
	log.Printf("[feed-service] Server is running on port %d", cfg.Server.Port)
	if err := r.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		log.Fatalf("[feed-service] Failed to run: %v", err)
	}
}
