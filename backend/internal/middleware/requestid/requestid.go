package requestid

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

type ctxKey struct{}

// Middleware 为每个 HTTP 请求注入唯一的 RequestID。
// RequestID 通过 Response Header (X-Request-ID) 返回给客户端，
// 同时写入 gin.Context 和 context.Context，供下游 Service/Repository 使用。
func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateID()
		}
		c.Set("requestID", requestID)
		c.Header("X-Request-ID", requestID)

		// 写入 context.Context，Service 层通过 FromContext 取出
		ctx := context.WithValue(c.Request.Context(), ctxKey{}, requestID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// FromContext 从 context.Context 取出 RequestID。
func FromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKey{}).(string); ok {
		return v
	}
	return ""
}

func generateID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(b)
}
