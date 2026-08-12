package main

import (
	"log"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "gateway"})
	})
	r.GET("/metrics", func(c *gin.Context) {
		// 简化：直接返回 Prometheus 格式
		c.String(200, `# HELP gateway_up Gateway is running
# TYPE gateway_up gauge
gateway_up 1
`)
	})

	// 代理目标映射
	feedService := mustParse("FEED_SERVICE_URL", "http://127.0.0.1:8081")
	productService := mustParse("PRODUCT_SERVICE_URL", "http://127.0.0.1:8082")
	orderService := mustParse("ORDER_SERVICE_URL", "http://127.0.0.1:8083")
	userService := mustParse("USER_SERVICE_URL", "http://127.0.0.1:8084")
	backendService := mustParse("BACKEND_SERVICE_URL", "http://127.0.0.1:8080")

	// 用 NoRoute 做通用代理回退
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case matchPrefix(path, "/api/v1/feed"):
			proxyTo(feedService)(c)
		case matchPrefix(path, "/api/v1/products"), matchPrefix(path, "/internal/products"):
			proxyTo(productService)(c)
		case matchPrefix(path, "/api/v1/order"):
			proxyTo(orderService)(c)
		case matchPrefix(path, "/api/v1/account"), matchPrefix(path, "/api/v1/social"):
			proxyTo(userService)(c)
		case matchPrefix(path, "/api/v1/admin"):
			proxyTo(productService)(c)
		default:
			proxyTo(backendService)(c)
		}
	})

	port := os.Getenv("GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("[gateway] listening on :%s", port)
	r.Run(":" + port)
}

func proxyTo(target *url.URL) gin.HandlerFunc {
	proxy := httputil.NewSingleHostReverseProxy(target)
	return func(c *gin.Context) {
		// 透传 RequestID
		if reqID := c.GetHeader("X-Request-ID"); reqID != "" {
			c.Request.Header.Set("X-Request-ID", reqID)
		}
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

func matchPrefix(path, prefix string) bool {
	return strings.HasPrefix(path, prefix)
}

func mustParse(envName, defaultURL string) *url.URL {
	raw := os.Getenv(envName)
	if raw == "" {
		raw = defaultURL
	}
	u, err := url.Parse(raw)
	if err != nil {
		// 开发环境回退到默认值，避免 Parse 失败
		u, _ = url.Parse(defaultURL)
	}
	return u
}
