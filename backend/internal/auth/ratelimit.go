package auth

import (
	"sync"
	"time"
)

// RateLimiter implements a thread-safe sliding-window failure limiter keyed by IP and username.
type RateLimiter struct {
	mu       sync.Mutex
	maxFails int
	window   time.Duration
	buckets  map[string][]time.Time
}

func NewRateLimiter(maxFails int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		maxFails: maxFails,
		window:   window,
		buckets:  make(map[string][]time.Time),
	}
}

func (l *RateLimiter) pruneLocked(key string, now time.Time) []time.Time {
	cutoff := now.Add(-l.window)
	list := l.buckets[key]
	keep := list[:0]
	for _, ts := range list {
		if ts.After(cutoff) {
			keep = append(keep, ts)
		}
	}
	if len(keep) == 0 {
		delete(l.buckets, key)
		return nil
	}
	l.buckets[key] = keep
	return keep
}

// Allow returns (allowed, retryAfterSeconds).
func (l *RateLimiter) Allow(keys ...string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	maxRetry := 0
	for _, k := range keys {
		if k == "" {
			continue
		}
		list := l.pruneLocked(k, now)
		if len(list) >= l.maxFails {
			retry := int(list[0].Add(l.window).Sub(now).Seconds()) + 1
			if retry < 1 {
				retry = 1
			}
			if retry > maxRetry {
				maxRetry = retry
			}
		}
	}
	return maxRetry == 0, maxRetry
}

func (l *RateLimiter) RecordFailure(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	for _, k := range keys {
		if k == "" {
			continue
		}
		list := l.pruneLocked(k, now)
		l.buckets[k] = append(list, now)
	}
}

func (l *RateLimiter) Reset(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		delete(l.buckets, k)
	}
}
