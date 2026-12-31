package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/tests"
	_ "github.com/webdavao/site/server/migrations"
)

func TestMemoryLimiterSlidingWindow(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	l := NewMemoryLimiter()
	l.now = func() time.Time { return now }

	for i := 0; i < 2; i++ {
		allowed, retryAfter, err := l.Allow(t.Context(), "sub:ip:a", 2, 10*time.Minute)
		if err != nil || !allowed || retryAfter != 0 {
			t.Fatalf("attempt %d: got allowed=%v retry=%v err=%v", i+1, allowed, retryAfter, err)
		}
	}

	allowed, retryAfter, err := l.Allow(t.Context(), "sub:ip:a", 2, 10*time.Minute)
	if err != nil || allowed || retryAfter != 10*time.Minute {
		t.Fatalf("3rd attempt: got allowed=%v retry=%v err=%v, want false / 10m", allowed, retryAfter, err)
	}

	// Different key is unaffected.
	allowed, _, err = l.Allow(t.Context(), "sub:ip:b", 2, 10*time.Minute)
	if err != nil || !allowed {
		t.Fatalf("other key blocked: allowed=%v err=%v", allowed, err)
	}

	// Advance past window.
	now = now.Add(10*time.Minute + time.Second)
	allowed, retryAfter, err = l.Allow(t.Context(), "sub:ip:a", 2, 10*time.Minute)
	if err != nil || !allowed || retryAfter != 0 {
		t.Fatalf("after window: got allowed=%v retry=%v err=%v", allowed, retryAfter, err)
	}
}

func TestSQLiteLimiterPersistenceAndCleanup(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	l1 := NewSQLiteLimiter(app)
	l1.now = func() time.Time { return now }

	ctx := context.Background()
	key := HashKey("sub:ip:", "198.51.100.10")

	for i := 0; i < 3; i++ {
		allowed, _, err := l1.Allow(ctx, key, 3, 10*time.Minute)
		if err != nil || !allowed {
			t.Fatalf("hit %d failed: allowed=%v err=%v", i+1, allowed, err)
		}
	}

	// A brand new limiter instance sharing the DB still enforces the limit (survives restarts).
	l2 := NewSQLiteLimiter(app)
	l2.now = func() time.Time { return now.Add(time.Minute) }
	allowed, retryAfter, err := l2.Allow(ctx, key, 3, 10*time.Minute)
	if err != nil || allowed {
		t.Fatalf("restarted limiter allowed 4th hit: allowed=%v err=%v", allowed, err)
	}
	if retryAfter != 9*time.Minute {
		t.Fatalf("retryAfter = %v, want 9m", retryAfter)
	}

	// Cleanup removes expired rows.
	deleted, err := Cleanup(app, now.Add(11*time.Minute))
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("Cleanup deleted = %d, want 1", deleted)
	}

	// After cleanup, requests are allowed again.
	allowed, _, err = l2.Allow(ctx, key, 3, 10*time.Minute)
	if err != nil || !allowed {
		t.Fatalf("after cleanup allowed=%v err=%v", allowed, err)
	}
}
