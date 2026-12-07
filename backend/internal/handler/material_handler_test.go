package handler

import (
	"testing"
	"time"
)

func TestDownloadLimiterPairCooldownAndWindow(t *testing.T) {
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	limiter := newDownloadLimiter(func() time.Time { return now })

	if ok, msg := limiter.allow(10, 1); !ok || msg != "" {
		t.Fatalf("first download should pass, got ok=%v msg=%q", ok, msg)
	}
	if ok, _ := limiter.allow(10, 1); ok {
		t.Fatal("immediate repeat on same material should be rate limited")
	}

	now = now.Add(downloadPairCooldown)
	if ok, msg := limiter.allow(10, 1); !ok {
		t.Fatalf("download after cooldown should pass, got %q", msg)
	}

	// Hit per-user burst limit across distinct materials (2 prior calls + 13 loop calls = 15 total).
	for i := uint64(2); i < downloadUserLimit; i++ {
		if ok, msg := limiter.allow(10, i); !ok {
			t.Fatalf("download #%d should pass before limit, got %q", i, msg)
		}
	}
	if ok, _ := limiter.allow(10, 999); ok {
		t.Fatal("exceeding per-user minute limit should be blocked")
	}

	// Another user remains unaffected.
	if ok, msg := limiter.allow(11, 1); !ok {
		t.Fatalf("other user should not be blocked, got %q", msg)
	}

	// Sliding window expires after 1 minute.
	now = now.Add(downloadUserWindow + time.Second)
	if ok, msg := limiter.allow(10, 999); !ok {
		t.Fatalf("user limit should reset after 1 minute window, got %q", msg)
	}
}
