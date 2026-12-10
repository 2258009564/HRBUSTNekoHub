package middleware

import (
	"log/slog"
	"net"
	"sync"
	"time"

	"hrbust-nekohub/internal/pkg/clientip"

	"github.com/gin-gonic/gin"
)

// RealIP resolves the client IP once per request, stores it for audit/rate
// limiting and rewrites Request.RemoteAddr so nested engines and stdlib
// handlers observe the same address.
//
// When the request arrives from a private (non-loopback) peer and no
// forwarding header could be honoured, the reverse proxy is not passing the
// real client through — audit rows would record the proxy IP. That case is
// logged as a throttled warning so misconfiguration is visible in production.
func RealIP(logger *slog.Logger, trustedProxies []string) gin.HandlerFunc {
	var (
		mu       sync.Mutex
		lastWarn time.Time
		lastPeer string
	)
	return func(c *gin.Context) {
		peer := c.Request.RemoteAddr
		ip := c.ClientIP()
		if ip == "" {
			c.Next()
			return
		}
		clientip.Set(c, ip)
		if host, _, err := net.SplitHostPort(peer); err != nil || host != ip {
			c.Request.RemoteAddr = net.JoinHostPort(ip, "0")
		}

		peerHost, _, err := net.SplitHostPort(peer)
		if err != nil {
			peerHost = peer
		}
		forwarded := c.GetHeader("X-Forwarded-For") != "" || c.GetHeader("X-Real-IP") != "" ||
			c.GetHeader("CF-Connecting-IP") != "" || c.GetHeader("True-Client-IP") != ""
		proxyHop := peerHost == ip && isPrivate(peerHost) && !isLoopback(peerHost)

		if logger != nil && proxyHop {
			mu.Lock()
			shouldWarn := peerHost != lastPeer || time.Since(lastWarn) > 10*time.Minute
			if shouldWarn {
				lastWarn = time.Now()
				lastPeer = peerHost
			}
			mu.Unlock()
			if shouldWarn {
				hint := "the reverse proxy is not forwarding the client IP; add proxy_set_header X-Real-IP $remote_addr and proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for to the nginx /api/ location"
				if forwarded {
					hint = "forwarding headers arrived but were ignored; add this proxy address (or its CIDR) to TRUSTED_PROXIES"
				}
				logger.Warn("audit log would record a proxy address instead of the client",
					"client_ip", ip,
					"remote_addr", peer,
					"trusted_proxies", trustedProxies,
					"hint", hint)
			}
		}
		c.Next()
	}
}

func isPrivate(raw string) bool {
	ip := net.ParseIP(raw)
	if ip == nil {
		return false
	}
	return ip.IsPrivate() || ip.IsLinkLocalUnicast()
}

func isLoopback(raw string) bool {
	ip := net.ParseIP(raw)
	return ip != nil && ip.IsLoopback()
}
