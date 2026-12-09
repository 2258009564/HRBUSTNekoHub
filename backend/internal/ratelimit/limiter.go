package ratelimit

import (
	"sync"
	"time"
)

// Limiter is an in-process sliding-window counter keyed by an arbitrary string
// (IP, user id, email). It is intentionally simple: a single backend instance,
// no external store, and opportunistic cleanup to bound memory.
type Limiter struct {
	mu        sync.Mutex
	window    time.Duration
	limit     int
	now       func() time.Time
	hits      map[string][]time.Time
	lastPrune time.Time
}

func New(window time.Duration, limit int, nowFn func() time.Time) *Limiter {
	if window <= 0 {
		window = time.Minute
	}
	if limit < 1 {
		limit = 1
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Limiter{
		window: window,
		limit:  limit,
		now:    nowFn,
		hits:   make(map[string][]time.Time),
	}
}

// Allow records an attempt when under the limit.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	if l == nil {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.pruneLocked(now)
	list := l.trimLocked(key, now)
	if len(list) >= l.limit {
		return false, retryAfter(list[0], l.window, now)
	}
	l.hits[key] = append(list, now)
	return true, 0
}

// Blocked reports whether key has reached the limit without recording an attempt.
func (l *Limiter) Blocked(key string) (bool, time.Duration) {
	if l == nil {
		return false, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	list := l.trimLocked(key, now)
	if len(list) >= l.limit {
		return true, retryAfter(list[0], l.window, now)
	}
	return false, 0
}

// Hit records a failure/attempt without checking the limit.
func (l *Limiter) Hit(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.pruneLocked(now)
	list := l.trimLocked(key, now)
	l.hits[key] = append(list, now)
}

func (l *Limiter) Reset(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, key)
}

func (l *Limiter) trimLocked(key string, now time.Time) []time.Time {
	list := l.hits[key]
	start := now.Add(-l.window)
	kept := list[:0]
	for _, ts := range list {
		if ts.After(start) {
			kept = append(kept, ts)
		}
	}
	if len(kept) == 0 {
		delete(l.hits, key)
		return nil
	}
	l.hits[key] = kept
	return kept
}

// pruneLocked drops keys that have no activity inside the window once the map
// grows large. This keeps memory bounded under scanning traffic without a
// background goroutine.
func (l *Limiter) pruneLocked(now time.Time) {
	if len(l.hits) < 4096 {
		return
	}
	if !l.lastPrune.IsZero() && now.Sub(l.lastPrune) < l.window {
		return
	}
	start := now.Add(-l.window)
	for key, list := range l.hits {
		kept := list[:0]
		for _, ts := range list {
			if ts.After(start) {
				kept = append(kept, ts)
			}
		}
		if len(kept) == 0 {
			delete(l.hits, key)
		} else {
			l.hits[key] = kept
		}
	}
	l.lastPrune = now
}

func retryAfter(oldest time.Time, window time.Duration, now time.Time) time.Duration {
	d := oldest.Add(window).Sub(now)
	if d < time.Second {
		return time.Second
	}
	return d
}
