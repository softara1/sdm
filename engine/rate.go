package engine

import (
	"context"
	"sync"
	"time"
)

// RateLimiter is a process-wide token bucket shared by every segment of
// every download, so the configured cap is the app's total speed, not a
// per-connection one. A zero rate means unlimited.
type RateLimiter struct {
	mu     sync.Mutex
	rate   int64 // bytes per second; <= 0 means unlimited
	tokens float64
	last   time.Time
}

// SetRate changes the cap in bytes per second; <= 0 removes it.
func (l *RateLimiter) SetRate(rate int64) {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.rate = rate
	l.tokens = float64(rate)
	if l.tokens < 65536 {
		l.tokens = 65536
	}
	l.last = time.Now()
	l.mu.Unlock()
}

// Rate reports the current cap in bytes per second (0 = unlimited).
func (l *RateLimiter) Rate() int64 {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.rate
}

// Wait blocks until n bytes may flow under the cap, or ctx ends.
func (l *RateLimiter) Wait(ctx context.Context, n int64) error {
	if l == nil {
		return nil
	}
	for {
		l.mu.Lock()
		if l.rate <= 0 {
			l.mu.Unlock()
			return nil
		}
		now := time.Now()
		l.tokens += float64(now.Sub(l.last).Seconds()) * float64(l.rate)
		l.last = now
		burst := float64(l.rate)
		if burst < 65536 {
			burst = 65536
		}
		if l.tokens > burst {
			l.tokens = burst
		}
		if l.tokens >= float64(n) {
			l.tokens -= float64(n)
			l.mu.Unlock()
			return nil
		}
		deficit := float64(n) - l.tokens
		wait := time.Duration(deficit / float64(l.rate) * float64(time.Second))
		l.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}
