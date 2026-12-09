package metrics

import (
	"testing"
	"time"
)

func TestCollectorSnapshot(t *testing.T) {
	c := New()
	c.Observe("GET", "/api/materials", 200, 12*time.Millisecond)
	c.Observe("GET", "/api/materials", 500, 120*time.Millisecond)
	c.Observe("POST", "/api/materials/presign-upload", 200, 30*time.Millisecond)
	c.Observe("POST", "/api/materials/presign-upload", 429, 2*time.Millisecond)

	s := c.Snapshot()
	if s.RequestsTotal != 4 || s.Status2xx != 2 || s.Status4xx != 1 || s.Status5xx != 1 {
		t.Fatalf("unexpected status counts: %+v", s)
	}
	if s.RateLimitedTotal != 1 {
		t.Fatalf("rate limited = %d", s.RateLimitedTotal)
	}
	if s.UploadPresignSuccess != 1 || s.UploadPresignFailed != 1 {
		t.Fatalf("presign counters = %d/%d", s.UploadPresignSuccess, s.UploadPresignFailed)
	}
	if s.ErrorRatePercent != 25 {
		t.Fatalf("error rate = %v, want 25", s.ErrorRatePercent)
	}
	if s.LatencyP95MS <= 0 {
		t.Fatalf("p95 = %v", s.LatencyP95MS)
	}
	if len(s.TopErrorRoutes) != 2 {
		t.Fatalf("top error routes = %+v", s.TopErrorRoutes)
	}
}
