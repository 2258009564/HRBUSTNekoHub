package middleware

import (
	"net/http"
	"strconv"
	"time"

	"hrbust-nekohub/internal/pkg/clientip"
	"hrbust-nekohub/internal/ratelimit"

	"github.com/gin-gonic/gin"
)

// IPRateLimit applies a per-client-IP sliding window. The IP comes from the
// RealIP middleware, which honours X-Forwarded-For only for configured trusted
// proxies (SetTrustedProxies).
func IPRateLimit(limiter *ratelimit.Limiter, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil {
			c.Next()
			return
		}
		ok, retry := limiter.Allow(clientip.From(c))
		if !ok {
			abortRateLimited(c, message, retry)
			return
		}
		c.Next()
	}
}

// UserRateLimit applies a per-authenticated-user sliding window.
func UserRateLimit(limiter *ratelimit.Limiter, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil {
			c.Next()
			return
		}
		user := CurrentUser(c)
		if user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		ok, retry := limiter.Allow(strconv.FormatUint(uint64(user.ID), 10))
		if !ok {
			abortRateLimited(c, message, retry)
			return
		}
		c.Next()
	}
}

func abortRateLimited(c *gin.Context, message string, retry time.Duration) {
	seconds := int((retry + time.Second - 1) / time.Second)
	if seconds < 1 {
		seconds = 1
	}
	c.Header("Retry-After", strconv.Itoa(seconds))
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"error":               message,
		"retry_after_seconds": seconds,
	})
}
