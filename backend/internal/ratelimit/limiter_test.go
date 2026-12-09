package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterWindowAndRetry(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	l := New(time.Minute, 2, clock)

	if ok, _ := l.Allow("ip"); !ok {
		t.Fatal("first attempt should pass")
	}
	if ok, _ := l.Allow("ip"); !ok {
		t.Fatal("second attempt should pass")
	}
	if ok, retry := l.Allow("ip"); ok || retry <= 0 {
		t.Fatalf("third attempt should be blocked with retry, got ok=%v retry=%v", ok, retry)
	}

	now = now.Add(61 * time.Second)
	if ok, _ := l.Allow("ip"); !ok {
		t.Fatal("attempt after window should pass")
	}
}

func TestFailureGuardReset(t *testing.T) {
	now := time.Now()
	clock := func() time.Time { return now }
	g := NewFailureGuard(time.Minute, 2, clock)

	if ok, _ := g.Allow("User@Example.com"); !ok {
		t.Fatal("fresh account should pass")
	}
	g.RecordFailure("user@example.com")
	g.RecordFailure("user@example.com")
	if ok, _ := g.Allow("USER@example.com"); ok {
		t.Fatal("normalized key should be locked")
	}

	g.Reset("user@example.com")
	if ok, _ := g.Allow("user@example.com"); !ok {
		t.Fatal("reset should unlock the account")
	}
}
