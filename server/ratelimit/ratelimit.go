// Package ratelimit limits how often each client can do something.
package ratelimit

import (
	"sync"
	"time"
)

const window = time.Minute

// Limiter counts actions for each key and starts over every minute.
// shortcut: a client can use two limits around a minute change, use a token bucket if that matters.
type Limiter struct {
	limit int
	now   func() time.Time

	mutex       sync.Mutex
	windowStart time.Time
	counts      map[string]int
}

// New allows each key up to limit actions per minute.
func New(limit int, now func() time.Time) *Limiter {
	return &Limiter{limit: limit, now: now, windowStart: now(), counts: make(map[string]int)}
}

// Allow records one action and reports whether it is within the limit.
func (limiter *Limiter) Allow(key string) bool {
	limiter.mutex.Lock()
	defer limiter.mutex.Unlock()

	if now := limiter.now(); now.Sub(limiter.windowStart) >= window {
		limiter.windowStart = now
		clear(limiter.counts)
	}
	if limiter.counts[key] >= limiter.limit {
		return false
	}
	limiter.counts[key]++
	return true
}
