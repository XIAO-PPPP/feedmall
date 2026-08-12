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
	log.Printf("[order-service] Loading config from %s", configPath)
	cfg, usedDefault, err := config.LoadLocalDev(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	if usedDefault {
		log.Printf("Config File %s not found, using default", configPath)
	}

	sqlDB, err := db.NewDB(cfg.Database)
	if err != nil {
		log.Fatalf("[order-service] Failed to connect database: %v", err)
	}
	defer db.CloseDB(sqlDB)

	var cache *rediscache.Client
	redisClient, err := rediscache.NewFromEnv(&cfg.Redis)
	if err != nil {
		log.Printf("[order-service] Redis config error: %v", err)
	} else {
		pingCtx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		if err := redisClient.Ping(pingCtx); err != nil {
			log.Printf("[order-service] Redis not available: %v", err)
			_ = redisClient.Close()
		} else {
			defer redisClient.Close()
			cache = redisClient
			log.Printf("[order-service] Redis connected")
		}
	}

	pprofServer, err := observability.NewPprofServer("OrderService", cfg.ObservabilityConfig.Pprof.Enabled, "localhost:6064")
	if err != nil {
		log.Printf("[order-service] Failed to start pprof: %v", err)
	}
	if pprofServer != nil {
		defer pprofServer.Close()
	}

	r := apphttp.SetOrderRouter(sqlDB, cache)
	log.Printf("[order-service] Server is running on port %d", cfg.Server.Port)
	if err := r.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		log.Fatalf("[order-service] Failed to run: %v", err)
	}
}
