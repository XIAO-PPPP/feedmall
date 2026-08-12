package metrics

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// 简单的 Prometheus 格式指标收集器（零外部依赖）
type Collector struct {
	mu            sync.RWMutex
	requestTotal  map[string]int64 // key: "method:path:status"
	requestDur    map[string]float64
	activeConns   int64
	startTime     time.Time
}

var defaultCollector = &Collector{
	requestTotal: make(map[string]int64),
	requestDur:   make(map[string]float64),
	startTime:    time.Now(),
}

// Middleware 统计请求数和耗时
func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defaultCollector.mu.Lock()
		defaultCollector.activeConns++
		defaultCollector.mu.Unlock()

		start := time.Now()
		c.Next()

		duration := time.Since(start).Seconds()
		key := fmt.Sprintf("%s:%s:%d", c.Request.Method, c.FullPath(), c.Writer.Status())

		defaultCollector.mu.Lock()
		defaultCollector.requestTotal[key]++
		defaultCollector.requestDur[key] += duration
		defaultCollector.activeConns--
		defaultCollector.mu.Unlock()
	}
}

// Handler 输出 Prometheus 文本格式的 /metrics
func Handler(c *gin.Context) {
	defaultCollector.mu.RLock()
	defer defaultCollector.mu.RUnlock()

	c.Writer.Header().Set("Content-Type", "text/plain; version=0.0.4")

	fmt.Fprintf(c.Writer, "# HELP feedmall_uptime_seconds Service uptime\n")
	fmt.Fprintf(c.Writer, "# TYPE feedmall_uptime_seconds gauge\n")
	fmt.Fprintf(c.Writer, "feedmall_uptime_seconds %d\n", int(time.Since(defaultCollector.startTime).Seconds()))

	fmt.Fprintf(c.Writer, "# HELP feedmall_active_connections Current active connections\n")
	fmt.Fprintf(c.Writer, "# TYPE feedmall_active_connections gauge\n")
	fmt.Fprintf(c.Writer, "feedmall_active_connections %d\n", defaultCollector.activeConns)

	fmt.Fprintf(c.Writer, "# HELP feedmall_http_requests_total Total requests by method, path, status\n")
	fmt.Fprintf(c.Writer, "# TYPE feedmall_http_requests_total counter\n")
	for k, v := range defaultCollector.requestTotal {
		fmt.Fprintf(c.Writer, "feedmall_http_requests_total{%s} %d\n", labels(k), v)
	}

	fmt.Fprintf(c.Writer, "# HELP feedmall_http_request_duration_seconds Request duration by method and path\n")
	fmt.Fprintf(c.Writer, "# TYPE feedmall_http_request_duration_seconds summary\n")
	for k, v := range defaultCollector.requestDur {
		fmt.Fprintf(c.Writer, "feedmall_http_request_duration_seconds_sum{%s} %f\n", labels(k), v)
	}
}

func labels(key string) string {
	parts := splitN(key, ":", 3)
	if len(parts) != 3 {
		return `key="` + key + `"`
	}
	return fmt.Sprintf(`method="%s",path="%s",status="%s"`, parts[0], parts[1], parts[2])
}

func splitN(s, sep string, n int) []string {
	result := make([]string, 0, n)
	for i := 0; i < n-1; i++ {
		idx := indexOf(s, sep)
		if idx < 0 {
			break
		}
		result = append(result, s[:idx])
		s = s[idx+len(sep):]
	}
	result = append(result, s)
	return result
}

func indexOf(s, sep string) int {
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			return i
		}
	}
	return -1
}

// Prometheus 需要 int64 格式的 timestamp
func init() {
	_ = strconv.FormatInt
}

// healthCheckHandler 输出健康状态文本
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "ok")
}
