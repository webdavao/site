// Package openajang produces, discovers, parses, and resolves OpenAjang 0.1 event
// documents, RFC 5545 calendars, and Atom 1.0 event feeds using only the Go
// standard library and golang.org/x/net/html.
package openajang

import (
	"strings"
	"time"
)

const (
	Version               = "0.1"
	SchemaURL             = "https://openajang.nedpals.xyz/schema/0.1/event.json"
	MediaType             = "application/vnd.openajang+json"
	AtomMediaType         = "application/atom+xml; charset=utf-8"
	ICalMediaType         = "text/calendar; charset=utf-8"
	DefaultMaxFeedEntries = 500
)

// Event represents an OpenAjang 0.1 event ready for JSON, iCalendar, or Atom rendering.
// URL fields should already be resolved to absolute URLs by the caller.
type Event struct {
	ID                       string
	Slug                     string
	PageURL                  string
	JSONURL                  string
	ICSURL                   string
	Title                    string
	Summary                  string
	Description              string
	Status                   string
	StatusNote               string
	StartsAt                 string
	EndsAt                   string
	TimeZone                 string
	PreviousStartsAt         []string
	AttendanceMode           string
	VenueStatus              string
	VenueName                string
	VenueAddress             string
	VenueCity                string
	VenueRegion              string
	VenueCountry             string
	VenueURL                 string
	VenueInstructions        string
	VirtualURL               string
	VirtualPlatform          string
	VirtualInstructions      string
	RegistrationURL          string
	RegistrationInstructions string
	SourceURL                string
	CoverImageURL            string
	OrganizerName            string
	OrganizerURL             string
	Tags                     []string
	UpdatedAt                string
}

// FeedConfig configures an OpenAjang Events Atom feed.
type FeedConfig struct {
	ID           string
	Title        string
	Subtitle     string
	Language     string
	SelfURL      string
	AlternateURL string
	AuthorName   string
	AuthorURI    string
	MaxEntries   int
}

// CalendarConfig configures an RFC 5545 iCalendar document.
type CalendarConfig struct {
	Name   string
	ProdID string
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func normalizeISOCountry(raw string) string {
	c := strings.ToUpper(strings.TrimSpace(raw))
	if len(c) != 2 {
		return ""
	}
	if c[0] < 'A' || c[0] > 'Z' || c[1] < 'A' || c[1] > 'Z' {
		return ""
	}
	return c
}

func normalizeVenueStatus(raw string) string {
	switch strings.TrimSpace(raw) {
	case "confirmed", "tentative", "to_be_announced":
		return strings.TrimSpace(raw)
	default:
		return ""
	}
}

func dedupeTags(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}
	out := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, raw := range tags {
		t := oneLine(raw)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cleanPreviousStartsAt(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, raw := range values {
		if p := strings.TrimSpace(raw); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func isDateOnly(v string) bool {
	if len(v) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}
