package openajang

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

func escapeXML(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r != 0x09 && r != 0x0A && r != 0x0D && !(r >= 0x20 && r <= 0xD7FF) && !(r >= 0xE000 && r <= 0xFFFD) && !(r >= 0x10000 && r <= 0x10FFFF) {
			continue
		}
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&apos;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func formatAtomTimestamp(raw string) string {
	if t, err := time.Parse(time.RFC3339, strings.TrimSpace(raw)); err == nil {
		return t.UTC().Format("2006-01-02T15:04:05Z")
	}
	if len(strings.TrimSpace(raw)) == 10 {
		if t, err := time.Parse("2006-01-02", strings.TrimSpace(raw)); err == nil {
			return t.UTC().Format("2006-01-02T15:04:05Z")
		}
	}
	return "1970-01-01T00:00:00Z"
}

func formatAtomTitle(ev Event) string {
	title := strings.TrimSpace(ev.Title)
	if strings.TrimSpace(ev.Status) == "cancelled" && !strings.HasPrefix(strings.ToLower(title), "cancelled:") {
		return "Cancelled: " + title
	}
	return title
}

func formatAtomWhenSummary(ev Event) string {
	starts := strings.TrimSpace(ev.StartsAt)
	ends := strings.TrimSpace(ev.EndsAt)
	res := starts
	if ends != "" && ends != starts {
		res = starts + " to " + ends
	}
	if tz := oneLine(ev.TimeZone); tz != "" {
		res += " (" + tz + ")"
	}
	if isDateOnly(starts) {
		res += " (date only; time not published)"
	}
	return res
}

func formatAtomWhereSummary(ev Event) string {
	locType := strings.TrimSpace(ev.AttendanceMode)
	var onlineDetails []string
	if platform := oneLine(ev.VirtualPlatform); platform != "" {
		onlineDetails = append(onlineDetails, platform)
	}
	if strings.TrimSpace(ev.VirtualURL) == "" && strings.TrimSpace(ev.VirtualInstructions) == "" {
		onlineDetails = append(onlineDetails, "link to be announced")
	}
	online := "Online"
	if len(onlineDetails) > 0 {
		online = "Online (" + strings.Join(onlineDetails, ", ") + ")"
	}
	if locType == "virtual" {
		return online
	}

	venueName := oneLine(ev.VenueName)
	venueStatus := normalizeVenueStatus(ev.VenueStatus)
	if venueName == "" && venueStatus != "to_be_announced" {
		venueStatus = "to_be_announced"
	}
	var named string
	switch {
	case venueStatus == "to_be_announced":
		named = "venue to be announced"
	case venueName != "" && venueStatus == "tentative":
		named = venueName + " (tentative)"
	case venueName != "":
		named = venueName
	}

	var placeParts []string
	if named != "" {
		placeParts = append(placeParts, named)
	}
	if locality := oneLine(ev.VenueCity); locality != "" {
		placeParts = append(placeParts, locality)
	}
	place := strings.Join(placeParts, ", ")

	if locType == "hybrid" {
		if place == "" {
			place = "in person"
		}
		return "Hybrid: " + place + " and " + online
	}
	if place == "" {
		return "In person"
	}
	return place
}

func formatEventAtomSummary(ev Event) string {
	status := strings.TrimSpace(ev.Status)
	live := status == "scheduled" || status == "rescheduled"
	var parts []string

	switch status {
	case "cancelled":
		parts = append(parts, "CANCELLED.")
	case "postponed":
		parts = append(parts, "POSTPONED, replacement date not confirmed.")
	case "rescheduled":
		prev := cleanPreviousStartsAt(ev.PreviousStartsAt)
		if len(prev) > 0 {
			parts = append(parts, "RESCHEDULED from "+prev[0]+".")
		} else {
			parts = append(parts, "RESCHEDULED.")
		}
	case "completed":
		parts = append(parts, "COMPLETED.")
	}

	if note := oneLine(ev.StatusNote); note != "" {
		parts = append(parts, note)
	}

	whenLabel := "When"
	if status == "postponed" {
		whenLabel = "Last scheduled"
	}
	parts = append(parts, whenLabel+": "+formatAtomWhenSummary(ev)+".")
	parts = append(parts, "Where: "+formatAtomWhereSummary(ev)+".")

	if live {
		if strings.TrimSpace(ev.RegistrationURL) != "" {
			parts = append(parts, "Registration open.")
		} else {
			parts = append(parts, "Registration information not published.")
		}
	}

	if summary := oneLine(ev.Summary); summary != "" {
		parts = append(parts, summary)
	}
	return strings.Join(parts, " ")
}

// RenderEventsAtom renders an OpenAjang-compatible Atom feed for events.
func RenderEventsAtom(events []Event, cfg FeedConfig) string {
	maxEntries := cfg.MaxEntries
	if maxEntries <= 0 {
		maxEntries = DefaultMaxFeedEntries
	}
	lang := strings.TrimSpace(cfg.Language)
	if lang == "" {
		lang = "en"
	}

	sorted := append([]Event(nil), events...)
	sort.Slice(sorted, func(i, j int) bool {
		ui := formatAtomTimestamp(sorted[i].UpdatedAt)
		uj := formatAtomTimestamp(sorted[j].UpdatedAt)
		ti, erri := time.Parse(time.RFC3339, ui)
		tj, errj := time.Parse(time.RFC3339, uj)
		if erri == nil && errj == nil && !ti.Equal(tj) {
			return ti.After(tj)
		}
		if ui != uj {
			return ui > uj
		}
		return strings.TrimSpace(sorted[i].ID) < strings.TrimSpace(sorted[j].ID)
	})
	sorted = sorted[:min(len(sorted), maxEntries)]

	feedUpdated := "1970-01-01T00:00:00Z"
	if len(sorted) > 0 {
		feedUpdated = formatAtomTimestamp(sorted[0].UpdatedAt)
	}

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?>` + "\n")
	b.WriteString(fmt.Sprintf(`<feed xmlns="http://www.w3.org/2005/Atom" xml:lang="%s">`+"\n", escapeXML(lang)))
	b.WriteString(fmt.Sprintf("  <id>%s</id>\n", escapeXML(cfg.ID)))
	b.WriteString("  <title>" + escapeXML(cfg.Title) + "</title>\n")
	if subtitle := strings.TrimSpace(cfg.Subtitle); subtitle != "" {
		b.WriteString("  <subtitle>" + escapeXML(subtitle) + "</subtitle>\n")
	}
	b.WriteString(fmt.Sprintf("  <updated>%s</updated>\n", escapeXML(feedUpdated)))
	if authorName := strings.TrimSpace(cfg.AuthorName); authorName != "" || strings.TrimSpace(cfg.AuthorURI) != "" {
		b.WriteString("  <author>")
		if authorName != "" {
			b.WriteString("<name>" + escapeXML(authorName) + "</name>")
		}
		if authorURI := strings.TrimSpace(cfg.AuthorURI); authorURI != "" {
			b.WriteString("<uri>" + escapeXML(authorURI) + "</uri>")
		}
		b.WriteString("</author>\n")
	}
	if selfURL := strings.TrimSpace(cfg.SelfURL); selfURL != "" {
		b.WriteString(fmt.Sprintf(`  <link rel="self" type="application/atom+xml" href="%s"/>`+"\n", escapeXML(selfURL)))
	}
	if altURL := strings.TrimSpace(cfg.AlternateURL); altURL != "" {
		b.WriteString(fmt.Sprintf(`  <link rel="alternate" type="text/html" href="%s"/>`+"\n", escapeXML(altURL)))
	}

	for _, ev := range sorted {
		b.WriteString("  <entry>\n")
		b.WriteString(fmt.Sprintf("    <id>%s</id>\n", escapeXML(strings.TrimSpace(ev.ID))))
		b.WriteString(fmt.Sprintf("    <title>%s</title>\n", escapeXML(formatAtomTitle(ev))))
		b.WriteString(fmt.Sprintf("    <updated>%s</updated>\n", escapeXML(formatAtomTimestamp(ev.UpdatedAt))))
		if jsonURL := strings.TrimSpace(ev.JSONURL); jsonURL != "" {
			b.WriteString(fmt.Sprintf(`    <link rel="alternate" type="%s" href="%s"/>`+"\n", MediaType, escapeXML(jsonURL)))
		}
		if pageURL := strings.TrimSpace(ev.PageURL); pageURL != "" {
			b.WriteString(fmt.Sprintf(`    <link rel="alternate" type="text/html" href="%s"/>`+"\n", escapeXML(pageURL)))
		}
		b.WriteString(fmt.Sprintf(`    <summary type="text">%s</summary>`+"\n", escapeXML(formatEventAtomSummary(ev))))
		for _, tag := range dedupeTags(ev.Tags) {
			b.WriteString(fmt.Sprintf(`    <category term="%s"/>`+"\n", escapeXML(tag)))
		}
		b.WriteString("  </entry>\n")
	}

	b.WriteString("</feed>\n")
	return b.String()
}
