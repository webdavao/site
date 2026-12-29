package openajang

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const defaultICSProdID = "-//OpenAjang//Event Feed//EN"

// SupportsICSTimes reports whether an event's status and timestamps support RFC 5545 export.
func SupportsICSTimes(status, startsAt, endsAt string) bool {
	if strings.EqualFold(strings.TrimSpace(status), "postponed") {
		return false
	}
	startsAt = strings.TrimSpace(startsAt)
	endsAt = strings.TrimSpace(endsAt)
	if startsAt == "" || endsAt == "" {
		return false
	}
	if isDateOnly(startsAt) || isDateOnly(endsAt) {
		return false
	}
	if _, err := time.Parse(time.RFC3339, startsAt); err != nil {
		return false
	}
	if _, err := time.Parse(time.RFC3339, endsAt); err != nil {
		return false
	}
	return true
}

// SupportsICS reports whether ev can be exported as an RFC 5545 VEVENT.
func SupportsICS(ev Event) bool {
	return SupportsICSTimes(ev.Status, ev.StartsAt, ev.EndsAt)
}

// RFC 5545 §3.1: fold lines at 75 octets without splitting a UTF-8 rune.
func foldICSLine(line string) string {
	var parts []string
	var cur strings.Builder
	size := 0
	maxBytes := 75
	for _, r := range line {
		n := utf8.RuneLen(r)
		if n < 0 {
			n = 1
		}
		if size+n > maxBytes && cur.Len() > 0 {
			parts = append(parts, cur.String())
			cur.Reset()
			size = 0
			maxBytes = 74 // account for leading space on continuation lines
		}
		cur.WriteRune(r)
		size += n
	}
	parts = append(parts, cur.String())
	return strings.Join(parts, "\r\n ")
}

func escapeICSText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 0 && r <= 0x08) || (r >= 0x0B && r <= 0x1F) || r == 0x7F {
			continue
		}
		switch r {
		case '\\', ';', ',':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\r':
			// skip CR, handle LF
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func formatICSLocation(ev Event) string {
	var parts []string
	if ev.AttendanceMode == "physical" || ev.AttendanceMode == "hybrid" {
		var phys []string
		for _, p := range []string{ev.VenueName, ev.VenueAddress, ev.VenueCity, ev.VenueRegion, ev.VenueCountry} {
			if t := strings.TrimSpace(p); t != "" {
				phys = append(phys, t)
			}
		}
		if len(phys) > 0 {
			parts = append(parts, strings.Join(phys, ", "))
		}
	}
	if ev.AttendanceMode == "virtual" || ev.AttendanceMode == "hybrid" {
		if u := strings.TrimSpace(ev.VirtualURL); u != "" {
			parts = append(parts, u)
		} else if ev.AttendanceMode == "virtual" {
			parts = append(parts, "Online")
		}
	}
	return strings.Join(parts, " · ")
}

func buildVEventLines(ev Event) ([]string, bool) {
	if !SupportsICS(ev) {
		return nil, false
	}
	start, err := time.Parse(time.RFC3339, strings.TrimSpace(ev.StartsAt))
	if err != nil {
		return nil, false
	}
	end, err := time.Parse(time.RFC3339, strings.TrimSpace(ev.EndsAt))
	if err != nil {
		return nil, false
	}
	updated, err := time.Parse(time.RFC3339, strings.TrimSpace(ev.UpdatedAt))
	if err != nil {
		updated = time.Now().UTC()
	}

	status := "CONFIRMED"
	if strings.EqualFold(strings.TrimSpace(ev.Status), "cancelled") {
		status = "CANCELLED"
	}

	desc := strings.TrimSpace(ev.Description)
	if desc == "" {
		desc = strings.TrimSpace(ev.Summary)
	}

	lines := []string{
		"BEGIN:VEVENT",
		"UID:" + escapeICSText(ev.ID),
		"DTSTAMP:" + updated.UTC().Format("20060102T150405Z"),
		"DTSTART:" + start.UTC().Format("20060102T150405Z"),
		"DTEND:" + end.UTC().Format("20060102T150405Z"),
		"SUMMARY:" + escapeICSText(ev.Title),
	}
	if desc != "" {
		lines = append(lines, "DESCRIPTION:"+escapeICSText(desc))
	}
	if loc := formatICSLocation(ev); loc != "" {
		lines = append(lines, "LOCATION:"+escapeICSText(loc))
	}
	lines = append(lines,
		"URL:"+strings.TrimSpace(ev.PageURL),
		"STATUS:"+status,
		"END:VEVENT",
	)
	return lines, true
}

func renderICS(cfg CalendarConfig, veventBlocks [][]string) string {
	prodID := strings.TrimSpace(cfg.ProdID)
	if prodID == "" {
		prodID = defaultICSProdID
	}
	lines := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:" + prodID,
		"CALSCALE:GREGORIAN",
		"X-WR-CALNAME:" + escapeICSText(cfg.Name),
	}
	for _, block := range veventBlocks {
		lines = append(lines, block...)
	}
	lines = append(lines, "END:VCALENDAR")

	folded := make([]string, 0, len(lines))
	for _, l := range lines {
		folded = append(folded, foldICSLine(l))
	}
	return strings.Join(folded, "\r\n") + "\r\n"
}

// RenderEventICS renders a single event as an RFC 5545 calendar document.
func RenderEventICS(ev Event, cfg CalendarConfig) (string, bool) {
	block, ok := buildVEventLines(ev)
	if !ok {
		return "", false
	}
	if cfg.Name == "" {
		cfg.Name = ev.Title
	}
	return renderICS(cfg, [][]string{block}), true
}

// RenderCalendarICS renders all ICS-eligible events into one RFC 5545 calendar.
func RenderCalendarICS(events []Event, cfg CalendarConfig) string {
	sorted := append([]Event(nil), events...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ID < sorted[j].ID
	})
	var blocks [][]string
	for _, ev := range sorted {
		if block, ok := buildVEventLines(ev); ok {
			blocks = append(blocks, block)
		}
	}
	if cfg.Name == "" {
		cfg.Name = "Events"
	}
	return renderICS(cfg, blocks)
}
