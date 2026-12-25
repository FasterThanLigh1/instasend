package ratelimit

import (
	"testing"
	"time"
)

func TestLimitIsPerKeyAndPerMinute(t *testing.T) {
	now := time.Now()
	limiter := New(2, func() time.Time { return now })

	if !limiter.Allow("first") || !limiter.Allow("first") {
		t.Fatal("actions within the limit were refused")
	}
	if limiter.Allow("first") {
		t.Fatal("action over the limit was allowed")
	}
	if !limiter.Allow("second") {
		t.Fatal("another key was refused")
	}
	now = now.Add(window)
	if !limiter.Allow("first") {
		t.Fatal("the limit did not reset after a minute")
	}
}
