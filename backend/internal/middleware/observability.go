package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"hrbust-nekohub/internal/metrics"
	"hrbust-nekohub/internal/pkg/clientip"

	"github.com/gin-gonic/gin"
)

const RequestIDKey = "requestID"

// GetRequestID returns the request id stored by RequestID middleware.
func GetRequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	return c.GetString(RequestIDKey)
}

// RequestID accepts a sane inbound X-Request-ID (for tracing across the
// reverse proxy) or generates one, and mirrors it on the response.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := sanitizeRequestID(c.GetHeader("X-Request-ID"))
		if id == "" {
			id = randomID()
		}
		c.Set(RequestIDKey, id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

func sanitizeRequestID(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) < 8 || len(raw) > 64 {
		return ""
	}
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return ""
	}
	return raw
}

func randomID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b[:])
}

// AccessLog emits one structured line per request. Health probes are logged at
// debug level to avoid drowning production logs.
func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		if logger == nil {
			return
		}
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		latency := time.Since(start)
		status := c.Writer.Status()

		attrs := []any{
			"request_id", GetRequestID(c),
			"method", c.Request.Method,
			"path", path,
			"status", status,
			"latency_ms", latency.Milliseconds(),
			"client_ip", clientip.From(c),
			"bytes", c.Writer.Size(),
		}
		if user := CurrentUser(c); user != nil {
			attrs = append(attrs, "user_id", user.ID, "role", user.Role)
		}
		if ua := c.GetHeader("User-Agent"); ua != "" {
			if len(ua) > 160 {
				ua = ua[:160]
			}
			attrs = append(attrs, "user_agent", ua)
		}

		switch {
		case path == "/api/health" || path == "/api/ready":
			logger.Debug("request", attrs...)
		case status >= 500:
			logger.Error("request", attrs...)
		case status >= 400:
			logger.Warn("request", attrs...)
		default:
			logger.Info("request", attrs...)
		}
	}
}

// Recovery converts panics into a JSON 500 with a request id and logs the stack.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				if logger != nil {
					logger.Error("panic recovered",
						"request_id", GetRequestID(c),
						"method", c.Request.Method,
						"path", c.Request.URL.Path,
						"panic", r,
						"stack", string(debug.Stack()),
					)
				}
				if !c.Writer.Written() {
					c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
						"error":      "服务器内部错误",
						"request_id": GetRequestID(c),
					})
					return
				}
				c.Abort()
			}
		}()
		c.Next()
	}
}

// Metrics records request volume, status classes and latency after the handler.
func Metrics(collector *metrics.Collector) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		path := c.FullPath()
		if path == "" {
			path = "unmatched"
		}
		collector.Observe(c.Request.Method, path, c.Writer.Status(), time.Since(start))
	}
}
