package timeutil

import (
	"testing"
	"time"
)

func TestParseIssueTimestamp(t *testing.T) {
	cases := []struct {
		name   string
		raw    string
		tz     string
		wantOK bool
		want   string
	}{
		{"rfc3339 nano", "2026-12-09T10:15:30.123456789+08:00", "", true, "2026-12-09T02:15:30Z"},
		{"rfc3339", "2027-01-10T08:00:00+08:00", "", true, "2027-01-10T00:00:00Z"},
		{"pocketbase millis", "2026-12-09 10:00:00.000Z", "", true, "2026-12-09T10:00:00Z"},
		{"pocketbase seconds utc", "2026-12-09 10:00:00", "", true, "2026-12-09T10:00:00Z"},
		{"pocketbase seconds tz", "2026-12-09 10:00:00", "Asia/Manila", true, "2026-12-09T02:00:00Z"},
		{"date only utc", "2027-02-01", "", true, "2027-02-01T00:00:00Z"},
		{"date only tz", "2027-02-01", "Asia/Manila", true, "2027-01-31T16:00:00Z"},
		{"blank", "   ", "", false, ""},
		{"invalid", "not-a-date", "", false, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ParseIssueTimestamp(tc.raw, tc.tz)
			if ok != tc.wantOK {
				t.Fatalf("ParseIssueTimestamp(%q, %q) ok = %v, want %v", tc.raw, tc.tz, ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if gotUTC := got.UTC().Format(time.RFC3339); gotUTC != tc.want {
				t.Fatalf("ParseIssueTimestamp(%q, %q) = %s, want %s", tc.raw, tc.tz, gotUTC, tc.want)
			}
		})
	}
}

func TestFormatAtomTimestamp(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"2026-12-09T10:15:30.500Z", "2026-12-09T10:15:30Z"},
		{"2027-01-10T08:00:00+08:00", "2027-01-10T00:00:00Z"},
		{"2026-12-09 10:00:00.000Z", "2026-12-09T10:00:00Z"},
		{"2026-12-09 10:00:00", "2026-12-09T10:00:00Z"},
		{"2027-02-01", "2027-02-01T00:00:00Z"},
		{"", AtomFallbackTimestamp},
		{"garbage", AtomFallbackTimestamp},
	}

	for _, tc := range cases {
		if got := FormatAtomTimestamp(tc.raw); got != tc.want {
			t.Errorf("FormatAtomTimestamp(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestFormatPublishedDateLabel(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"2026-12-09T10:15:30.500Z", "December 9, 2026"},
		{"2027-01-10T08:00:00+08:00", "January 10, 2027"},
		{"2026-12-09 10:00:00.000Z", "December 9, 2026"},
		{"2026-12-09 10:00:00", "December 9, 2026"},
		{"2027-02-01", "February 1, 2027"},
		{"   ", ""},
		{" Early Dec 2026 ", "Early Dec 2026"},
	}

	for _, tc := range cases {
		if got := FormatPublishedDateLabel(tc.raw); got != tc.want {
			t.Errorf("FormatPublishedDateLabel(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestFormatEventWhenLabel(t *testing.T) {
	cases := []struct {
		startsAt string
		tz       string
		want     string
	}{
		{"2027-02-04T10:00:00Z", "", "Thu, Feb 4, 2027 · 6:00 PM PHT"},
		{"2027-02-04T18:00:00+08:00", "Asia/Manila", "Thu, Feb 4, 2027 · 6:00 PM PHT"},
		{"2027-02-04", "Asia/Manila", "Thu, Feb 4, 2027"},
		{"2027-02-04 10:00:00.000Z", "Asia/Manila", "Thu, Feb 4, 2027 · 6:00 PM PHT"},
		{"   ", "Asia/Manila", ""},
		{"TBA", "Asia/Manila", "TBA"},
	}

	for _, tc := range cases {
		if got := FormatEventWhenLabel(tc.startsAt, tc.tz); got != tc.want {
			t.Errorf("FormatEventWhenLabel(%q, %q) = %q, want %q", tc.startsAt, tc.tz, got, tc.want)
		}
	}
}
