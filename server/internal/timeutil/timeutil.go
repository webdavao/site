package timeutil

import (
	"strings"
	"time"
)

const (
	// AtomFallbackTimestamp is returned when an issue timestamp cannot be parsed.
	AtomFallbackTimestamp = "1970-01-01T00:00:00Z"

	pocketBaseMillisLayout = "2006-01-02 15:04:05.000Z"
	pocketBaseSecLayout    = "2006-01-02 15:04:05"
	dateOnlyLayout         = "2006-01-02"
)

// ParseIssueTimestamp parses issue timestamps across RFC3339Nano, RFC3339,
// PocketBase datetime strings, and YYYY-MM-DD dates.
// For layouts without an explicit timezone, tz is used when valid (defaulting to UTC).
func ParseIssueTimestamp(raw, tz string) (time.Time, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, false
	}

	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		pocketBaseMillisLayout,
	} {
		if t, err := time.Parse(layout, trimmed); err == nil {
			return t, true
		}
	}

	loc := time.UTC
	if tzName := strings.TrimSpace(tz); tzName != "" {
		if loaded, err := time.LoadLocation(tzName); err == nil {
			loc = loaded
		}
	}

	for _, layout := range []string{
		pocketBaseSecLayout,
		dateOnlyLayout,
	} {
		if t, err := time.ParseInLocation(layout, trimmed, loc); err == nil {
			return t, true
		}
	}

	return time.Time{}, false
}

// FormatAtomTimestamp formats a raw issue timestamp as a UTC Atom timestamp,
// falling back to AtomFallbackTimestamp when unparseable.
func FormatAtomTimestamp(raw string) string {
	t, ok := ParseIssueTimestamp(raw, "UTC")
	if !ok {
		return AtomFallbackTimestamp
	}
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// FormatPublishedDateLabel formats a raw issue timestamp for human display in emails.
// Returns an empty string for blank input and the trimmed input if unparseable.
func FormatPublishedDateLabel(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	t, ok := ParseIssueTimestamp(trimmed, "UTC")
	if !ok {
		return trimmed
	}
	return t.UTC().Format("January 2, 2006")
}

// FormatEventWhenLabel formats an event starts_at timestamp for human display
// in tzName (defaulting to Asia/Manila), appending "PHT" for Asia/Manila times.
func FormatEventWhenLabel(startsAt, tzName string) string {
	trimmed := strings.TrimSpace(startsAt)
	if trimmed == "" {
		return ""
	}
	tz := strings.TrimSpace(tzName)
	if tz == "" {
		tz = "Asia/Manila"
	}
	t, ok := ParseIssueTimestamp(trimmed, tz)
	if !ok {
		return trimmed
	}
	if len(trimmed) == 10 {
		return t.Format("Mon, Jan 2, 2006")
	}
	if loc, err := time.LoadLocation(tz); err == nil {
		t = t.In(loc)
	}
	if tz == "Asia/Manila" {
		return t.Format("Mon, Jan 2, 2006 · 3:04 PM") + " PHT"
	}
	return t.Format("Mon, Jan 2, 2006 · 3:04 PM MST")
}
