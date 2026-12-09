package ratelimit

import (
	"strings"
	"time"
)

// FailureGuard tracks failed authentication attempts per normalized account
// identifier (email). Successful authentication resets the counter.
type FailureGuard struct {
	limiter *Limiter
}

func NewFailureGuard(window time.Duration, maxFailures int, nowFn func() time.Time) *FailureGuard {
	return &FailureGuard{limiter: New(window, maxFailures, nowFn)}
}

func (g *FailureGuard) Allow(key string) (bool, time.Duration) {
	if g == nil || g.limiter == nil {
		return true, 0
	}
	blocked, retry := g.limiter.Blocked(normalizeKey(key))
	return !blocked, retry
}

func (g *FailureGuard) RecordFailure(key string) {
	if g == nil || g.limiter == nil {
		return
	}
	g.limiter.Hit(normalizeKey(key))
}

func (g *FailureGuard) Reset(key string) {
	if g == nil || g.limiter == nil {
		return
	}
	g.limiter.Reset(normalizeKey(key))
}

func normalizeKey(key string) string {
	return strings.ToLower(strings.TrimSpace(key))
}
