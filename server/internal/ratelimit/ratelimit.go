package ratelimit

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

const (
	// CollectionName is the PocketBase collection used by SQLiteLimiter.
	CollectionName = "rate_limits"
	// CleanupCronJobID is the cron job identifier registered by RegisterCleanupCron.
	CleanupCronJobID = "rate_limits_cleanup"

	defaultLazyPruneInterval = 5 * time.Minute
	memoryPruneThreshold     = 1000
)

// Limiter checks and records sliding-window request counts per key.
type Limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, retryAfter time.Duration, err error)
}

// HashKey returns a deterministic, privacy-safe bucket key with prefix.
func HashKey(prefix, raw string) string {
	normalized := strings.TrimSpace(strings.ToLower(raw))
	if normalized == "" {
		normalized = "unknown"
	}
	sum := sha256.Sum256([]byte(normalized))
	return prefix + hex.EncodeToString(sum[:16])
}

// MemoryLimiter is an in-memory sliding-window Limiter for tests and fallback use.
type MemoryLimiter struct {
	mu   sync.Mutex
	hits map[string][]int64
	now  func() time.Time
}

var _ Limiter = (*MemoryLimiter)(nil)

// NewMemoryLimiter constructs an in-memory Limiter.
func NewMemoryLimiter() *MemoryLimiter {
	return &MemoryLimiter{
		hits: make(map[string][]int64),
		now:  time.Now,
	}
}

func (l *MemoryLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	if l == nil || limit <= 0 || window <= 0 {
		return true, 0, nil
	}
	bucket := normalizeKey(key)
	now := l.now()
	nowNano := now.UnixNano()
	cutoff := now.Add(-window).UnixNano()

	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.hits) > memoryPruneThreshold {
		for k, times := range l.hits {
			if len(times) == 0 || times[len(times)-1] < cutoff {
				delete(l.hits, k)
			}
		}
	}

	valid := filterValidHits(l.hits[bucket], cutoff)
	if len(valid) >= limit {
		l.hits[bucket] = valid
		return false, computeRetryAfter(valid[0], nowNano, window), nil
	}

	valid = append(valid, nowNano)
	l.hits[bucket] = valid
	return true, 0, nil
}

// SQLiteLimiter persists sliding-window hits in PocketBase's rate_limits collection.
type SQLiteLimiter struct {
	app         core.App
	now         func() time.Time
	mu          sync.Mutex
	lastPruned  time.Time
	pruneWindow time.Duration
}

var _ Limiter = (*SQLiteLimiter)(nil)

// NewSQLiteLimiter constructs a persistent SQLite-backed Limiter using app.
func NewSQLiteLimiter(app core.App) *SQLiteLimiter {
	return &SQLiteLimiter{
		app:         app,
		now:         time.Now,
		pruneWindow: defaultLazyPruneInterval,
	}
}

func (l *SQLiteLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	if l == nil || l.app == nil || limit <= 0 || window <= 0 {
		return true, 0, nil
	}
	bucket := normalizeKey(key)
	now := l.now()
	nowNano := now.UnixNano()
	cutoff := now.Add(-window).UnixNano()

	var (
		allowed    bool
		retryAfter time.Duration
		shouldPrune bool
	)

	l.mu.Lock()
	if l.lastPruned.IsZero() || now.Sub(l.lastPruned) >= l.pruneWindow {
		l.lastPruned = now
		shouldPrune = true
	}
	err := l.app.RunInTransaction(func(txApp core.App) error {
		col, err := txApp.FindCollectionByNameOrId(CollectionName)
		if err != nil {
			return err
		}

		record, err := txApp.FindFirstRecordByFilter(
			CollectionName,
			"key = {:key}",
			dbx.Params{"key": bucket},
		)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		var existing []int64
		if record != nil {
			raw := strings.TrimSpace(record.GetString("hits"))
			if raw != "" {
				_ = json.Unmarshal([]byte(raw), &existing)
			}
		} else {
			record = core.NewRecord(col)
			record.Set("key", bucket)
		}

		valid := filterValidHits(existing, cutoff)
		if len(valid) >= limit {
			allowed = false
			retryAfter = computeRetryAfter(valid[0], nowNano, window)
		} else {
			allowed = true
			valid = append(valid, nowNano)
		}

		expiresAt := now.Add(window).Unix()
		if len(valid) > 0 {
			expiresAt = time.Unix(0, valid[len(valid)-1]).Add(window).Unix()
		}

		encoded, err := json.Marshal(valid)
		if err != nil {
			return err
		}
		record.Set("hits", types.JSONRaw(encoded))
		record.Set("expires_at", expiresAt)

		return txApp.Save(record)
	})
	l.mu.Unlock()

	if err != nil {
		return false, 0, err
	}

	if shouldPrune {
		_, _ = Cleanup(l.app, now)
	}

	return allowed, retryAfter, nil
}

// Cleanup deletes expired rows from the rate_limits collection.
func Cleanup(app core.App, now time.Time) (int64, error) {
	if app == nil || app.DB() == nil {
		return 0, nil
	}
	res, err := app.DB().NewQuery(
		"DELETE FROM " + CollectionName + " WHERE expires_at <= {:now}",
	).Bind(dbx.Params{
		"now": now.Unix(),
	}).Execute()
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// RegisterCleanupCron schedules hourly pruning of expired rate_limits rows.
func RegisterCleanupCron(app core.App) {
	if app == nil || app.Cron() == nil {
		return
	}
	app.Cron().MustAdd(CleanupCronJobID, "0 * * * *", func() {
		deleted, err := Cleanup(app, time.Now())
		if err != nil {
			app.Logger().Warn("failed to clean up expired rate limits", "error", err)
			return
		}
		if deleted > 0 {
			app.Logger().Debug("cleaned up expired rate limits", "deleted", deleted)
		}
	})
}

func normalizeKey(key string) string {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return "unknown"
	}
	if len(trimmed) > 255 {
		return HashKey("k:", trimmed)
	}
	return trimmed
}

func filterValidHits(hits []int64, cutoff int64) []int64 {
	valid := make([]int64, 0, len(hits)+1)
	for _, ts := range hits {
		if ts >= cutoff {
			valid = append(valid, ts)
		}
	}
	return valid
}

func computeRetryAfter(oldestHitNano, nowNano int64, window time.Duration) time.Duration {
	expiresAt := oldestHitNano + window.Nanoseconds()
	if expiresAt <= nowNano {
		return time.Second
	}
	return time.Duration(expiresAt - nowNano)
}
