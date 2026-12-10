package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"hrbust-nekohub/internal/pkg/clientip"

	"github.com/gin-gonic/gin"
)

func TestRealIPHonoursForwardedHeaderFromTrustedProxy(t *testing.T) {
	trusted := []string{"127.0.0.1", "::1", "172.16.0.0/12"}
	r := gin.New()
	if err := r.SetTrustedProxies(trusted); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	var got string
	r.Use(RealIP(nil, trusted))
	r.GET("/ping", func(c *gin.Context) { got = clientip.From(c) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	// Docker publishes the container port on the host, so the nginx hop
	// arrives from the bridge gateway.
	req.RemoteAddr = "172.20.0.1:51234"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if got != "203.0.113.9" {
		t.Fatalf("client ip = %q, want 203.0.113.9", got)
	}
}

func TestRealIPUsesXRealIPFallback(t *testing.T) {
	trusted := []string{"127.0.0.1", "::1", "172.16.0.0/12"}
	r := gin.New()
	if err := r.SetTrustedProxies(trusted); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	var got string
	r.Use(RealIP(nil, trusted))
	r.GET("/ping", func(c *gin.Context) { got = clientip.From(c) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "172.20.0.1:51234"
	req.Header.Set("X-Real-IP", "198.51.100.7")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if got != "198.51.100.7" {
		t.Fatalf("client ip = %q, want 198.51.100.7", got)
	}
}

func TestRealIPIgnoresForwardedHeaderFromUntrustedPeer(t *testing.T) {
	trusted := []string{"127.0.0.1", "::1", "172.16.0.0/12"}
	r := gin.New()
	if err := r.SetTrustedProxies(trusted); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	var got string
	r.Use(RealIP(nil, trusted))
	r.GET("/ping", func(c *gin.Context) { got = clientip.From(c) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "203.0.113.50:443"
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if got != "203.0.113.50" {
		t.Fatalf("client ip = %q, want 203.0.113.50", got)
	}
}

func TestRealIPSkipsTrustedHopsInChain(t *testing.T) {
	trusted := []string{"127.0.0.1", "::1", "172.16.0.0/12"}
	r := gin.New()
	if err := r.SetTrustedProxies(trusted); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	var got string
	r.Use(RealIP(nil, trusted))
	r.GET("/ping", func(c *gin.Context) { got = clientip.From(c) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "172.20.0.1:51234"
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 172.18.0.5")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if got != "203.0.113.9" {
		t.Fatalf("client ip = %q, want 203.0.113.9", got)
	}
}
