// Package clientip exposes the single, canonical way to read the resolved
// client IP of a request. Audit logging, rate limiting and access logs all go
// through it so they can never disagree about who the caller is.
package clientip

import "github.com/gin-gonic/gin"

// ContextKey is the gin context key holding the resolved client IP.
const ContextKey = "clientIP"

// Set stores the resolved client IP for the current request.
func Set(c *gin.Context, ip string) {
	if c != nil && ip != "" {
		c.Set(ContextKey, ip)
	}
}

// From returns the resolved client IP, falling back to Gin's own resolution
// when the RealIP middleware did not run (for example on nested engines).
func From(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get(ContextKey); ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return c.ClientIP()
}
