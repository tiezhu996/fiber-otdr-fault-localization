package middleware

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestLimiterConcurrentSweep(t *testing.T) {
	limiter := NewRateLimiter(3, 50*time.Millisecond)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			for j := 0; j < 200; j++ {
				limiter.Allow(fmt.Sprintf("ip-%d", n), time.Now())
			}
		}(i)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for j := 0; j < 200; j++ {
			limiter.SweepExpired(time.Now())
		}
	}()
	close(start)
	wg.Wait()
}

func TestLimiterCleanupKeepsActiveBucket(t *testing.T) {
	limiter := NewRateLimiter(3, time.Minute)
	// Backdate the last sweep so the janitor throttle is satisfied.
	limiter.lastSweep = time.Now().Add(-2 * time.Minute)
	now := time.Now()
	allowed, _ := limiter.Allow("client-a", now)
	if !allowed {
		t.Fatalf("first request should be allowed")
	}
	limiter.SweepExpired(now.Add(5 * time.Second))
	snapshot := limiter.Snapshot()
	entry, ok := snapshot["client-a"]
	if !ok {
		t.Fatalf("active bucket was swept away: %#v", snapshot)
	}
	if entry.count != 1 {
		t.Fatalf("expected count 1, got %d", entry.count)
	}
	// A bucket whose window has fully elapsed must be reclaimed.
	limiter.Allow("client-b", now)
	limiter.SweepExpired(now.Add(2 * time.Minute))
	snapshot = limiter.Snapshot()
	if _, ok := snapshot["client-b"]; ok {
		t.Fatalf("expired bucket should have been reclaimed: %#v", snapshot)
	}
}

func TestLimiterSnapshotIsolation(t *testing.T) {
	limiter := NewRateLimiter(3, time.Minute)
	now := time.Now()
	limiter.Allow("client-a", now)
	snapshot := limiter.Snapshot()
	snapshot["client-a"] = visitor{count: 999, expiresAt: time.Now().Add(time.Hour)}
	again := limiter.Snapshot()
	if again["client-a"].count == 999 {
		t.Fatalf("snapshot mutation leaked into limiter state")
	}
}

func TestLimiterBudgetAccurate(t *testing.T) {
	limiter := NewRateLimiter(5, time.Minute)
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	granted := 0
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ok, _ := limiter.Allow("same-key", time.Now())
			if ok {
				mu.Lock()
				granted++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	if granted > 5 {
		t.Fatalf("budget over-admitted: granted %d for limit 5", granted)
	}
	snapshot := limiter.Snapshot()
	if entry, ok := snapshot["same-key"]; ok && entry.count > 5 {
		t.Fatalf("stored count %d exceeds limit 5", entry.count)
	}
}
