package openajang

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestOpenAjangSchemaEdgeCases(t *testing.T) {
	const origin = "https://events.example.org"

	t.Run("physical empty venue becomes to_be_announced and drops blank address", func(t *testing.T) {
		raw, err := RenderEventJSON(Event{
			ID:             origin + "/events/tba-phys/",
			PageURL:        origin + "/events/tba-phys/",
			Title:          "  TBA Physical  ",
			Status:         "scheduled",
			StartsAt:       "2027-03-01",
			AttendanceMode: "physical",
			VenueName:      "   ",
			VenueAddress:   "  ",
			VenueCountry:   "invalid",
			OrganizerName:  "Example Community",
			SourceURL:      "https://source.example.org/private",
			Tags:           []string{" web ", "", "web", "example  dev", "   "},
			UpdatedAt:      "2027-01-01T00:00:00+08:00",
		})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "source.example.org") {
			t.Fatalf("SourceURL must not be serialized into OpenAjang JSON:\n%s", raw)
		}
		var doc eventDocument
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		if doc.Schema != SchemaURL || doc.OpenAjang != Version {
			t.Fatalf("schema/version = %q / %q", doc.Schema, doc.OpenAjang)
		}
		if doc.Title != "TBA Physical" {
			t.Fatalf("title = %q, want trimmed", doc.Title)
		}
		if doc.Location.Physical == nil || doc.Location.Physical.Status != "to_be_announced" {
			t.Fatalf("physical = %#v, want status=to_be_announced", doc.Location.Physical)
		}
		if doc.Location.Physical.Address != nil {
			t.Fatalf("address = %#v, want nil for whitespace-only fields", doc.Location.Physical.Address)
		}
		if strings.Join(doc.Tags, "|") != "web|example dev" {
			t.Fatalf("tags = %#v, want [web, example dev]", doc.Tags)
		}
		if doc.UpdatedAt != "2026-12-31T16:00:00Z" {
			t.Fatalf("updated_at = %q, want UTC RFC3339", doc.UpdatedAt)
		}
	})

	t.Run("virtual without URL uses instructions without forcing TBA", func(t *testing.T) {
		raw, err := RenderEventJSON(Event{
			ID:                  origin + "/events/virt-inst/",
			PageURL:             origin + "/events/virt-inst/",
			Title:               "Online Workshop",
			Status:              "scheduled",
			StartsAt:            "2027-03-02T10:00:00+08:00",
			AttendanceMode:      "virtual",
			VirtualInstructions: "Link emailed after RSVP",
			OrganizerName:       "Example Community",
			UpdatedAt:           "2027-01-02T00:00:00Z",
		})
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		virt := m["location"].(map[string]any)["virtual"].(map[string]any)
		if _, hasURL := virt["url"]; hasURL {
			t.Fatalf("expected virtual.url to be omitted, got %#v", virt)
		}
		if _, hasStatus := virt["status"]; hasStatus {
			t.Fatalf("expected virtual.status to be omitted when instructions present, got %#v", virt)
		}
		if virt["instructions"] != "Link emailed after RSVP" {
			t.Fatalf("instructions = %#v", virt["instructions"])
		}
	})

	t.Run("hybrid with empty venue and empty online emits both TBA", func(t *testing.T) {
		raw, err := RenderEventJSON(Event{
			ID:               origin + "/events/hybrid-tba/",
			PageURL:          origin + "/events/hybrid-tba/",
			Title:            "Hybrid TBA",
			Status:           "rescheduled",
			PreviousStartsAt: []string{"  ", "2027-02-20T10:00:00+08:00"},
			StartsAt:         "2027-03-03T10:00:00+08:00",
			AttendanceMode:   "hybrid",
			VenueCountry:     "ph",
			RegistrationURL:  origin + "/rsvp",
			CoverImageURL:    origin + "/cover.png",
			OrganizerName:    "Example Community",
			UpdatedAt:        "2027-01-03T00:00:00Z",
		})
		if err != nil {
			t.Fatal(err)
		}
		var doc eventDocument
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		if doc.Location.Physical == nil || doc.Location.Physical.Status != "to_be_announced" {
			t.Fatalf("physical = %#v, want to_be_announced", doc.Location.Physical)
		}
		if doc.Location.Physical.Address == nil || doc.Location.Physical.Address.Country != "PH" {
			t.Fatalf("country = %#v, want PH", doc.Location.Physical.Address)
		}
		if doc.Location.Virtual == nil || doc.Location.Virtual.Status != "to_be_announced" {
			t.Fatalf("virtual = %#v, want to_be_announced", doc.Location.Virtual)
		}
		if len(doc.PreviousStartsAt) != 1 || doc.PreviousStartsAt[0] != "2027-02-20T10:00:00+08:00" {
			t.Fatalf("previous_starts_at = %#v", doc.PreviousStartsAt)
		}
		if doc.Registration == nil || !doc.Registration.Required || doc.Registration.Status != "open" {
			t.Fatalf("registration = %#v, want required+open", doc.Registration)
		}
		if doc.Image == nil || doc.Image.URL != origin+"/cover.png" {
			t.Fatalf("image = %#v, want %s/cover.png", doc.Image, origin)
		}
	})

	t.Run("cancelled registration closes and blank previous_starts_at is omitted", func(t *testing.T) {
		raw, err := RenderEventJSON(Event{
			ID:               origin + "/events/closed/",
			PageURL:          origin + "/events/closed/",
			Title:            "Closed Meetup",
			Status:           "cancelled",
			PreviousStartsAt: []string{"", "   "},
			StartsAt:         "2027-03-04T10:00:00Z",
			AttendanceMode:   "virtual",
			RegistrationURL:  origin + "/register",
			OrganizerName:    "Example Community",
			UpdatedAt:        "2027-01-04T00:00:00Z",
		})
		if err != nil {
			t.Fatal(err)
		}
		var doc eventDocument
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		if doc.Registration == nil || doc.Registration.Status != "closed" {
			t.Fatalf("registration = %#v, want status=closed", doc.Registration)
		}
		if doc.PreviousStartsAt != nil {
			t.Fatalf("previous_starts_at = %#v, want nil", doc.PreviousStartsAt)
		}
	})
}

func TestICSRulesAndProdID(t *testing.T) {
	const origin = "https://events.example.org"
	const prodID = "-//Example Community//events.example.org//EN"
	valid := Event{
		ID:             origin + "/events/long-desc/",
		PageURL:        origin + "/events/long-desc/",
		Title:          "Meetup, with; escaping\\and\nline",
		Description:    strings.Repeat("a", 120),
		Status:         "scheduled",
		StartsAt:       "2027-05-01T06:00:00Z",
		EndsAt:         "2027-05-01T08:00:00Z",
		AttendanceMode: "virtual",
		UpdatedAt:      "2027-04-01T00:00:00Z",
	}

	ics, ok := RenderEventICS(valid, CalendarConfig{ProdID: prodID})
	if !ok {
		t.Fatal("expected valid event to render ICS")
	}
	if !strings.Contains(ics, "PRODID:"+prodID+"\r\n") {
		t.Fatalf("missing expected PRODID %q:\n%s", prodID, ics)
	}
	if !strings.Contains(ics, `SUMMARY:Meetup\, with\; escaping\\and\nline`) {
		t.Fatalf("expected RFC 5545 text escaping:\n%s", ics)
	}
	for _, line := range strings.Split(ics, "\r\n") {
		if len(line) > 75 {
			t.Fatalf("line exceeds 75 octets (%d): %q", len(line), line)
		}
	}

	postponed := valid
	postponed.Status = "postponed"
	if SupportsICS(postponed) {
		t.Fatal("expected postponed event to fail SupportsICS")
	}
	if _, ok := RenderEventICS(postponed, CalendarConfig{ProdID: prodID}); ok {
		t.Fatal("expected postponed event to be ineligible for ICS")
	}
	dateOnly := valid
	dateOnly.StartsAt = "2027-05-01"
	dateOnly.EndsAt = "2027-05-02"
	if _, ok := RenderEventICS(dateOnly, CalendarConfig{ProdID: prodID}); ok {
		t.Fatal("expected date-only event to be ineligible for ICS")
	}
	cal := RenderCalendarICS([]Event{postponed, valid}, CalendarConfig{
		Name:   "Example Community Events",
		ProdID: prodID,
	})
	if strings.Count(cal, "BEGIN:VEVENT") != 1 {
		t.Fatalf("expected only 1 VEVENT in calendar:\n%s", cal)
	}
	if !strings.Contains(cal, "X-WR-CALNAME:Example Community Events\r\n") {
		t.Fatalf("missing calendar name:\n%s", cal)
	}

	defaultCal := RenderCalendarICS([]Event{valid}, CalendarConfig{})
	if !strings.Contains(defaultCal, "PRODID:"+defaultICSProdID+"\r\n") {
		t.Fatalf("missing default PRODID:\n%s", defaultCal)
	}
	if !strings.Contains(defaultCal, "X-WR-CALNAME:Events\r\n") {
		t.Fatalf("missing default calendar name:\n%s", defaultCal)
	}
}

func TestEventsAtomKeepsMostRecentlyUpdatedEntries(t *testing.T) {
	const origin = "https://events.example.org"
	events := make([]Event, 501)
	for i := range events {
		page := fmt.Sprintf("%s/events/archive-%03d/", origin, i)
		events[i] = Event{
			ID:             page,
			PageURL:        page,
			JSONURL:        page + "event.openajang.json",
			Title:          fmt.Sprintf("Archive event %d", i),
			Status:         "completed",
			StartsAt:       "2022-01-01",
			AttendanceMode: "physical",
			UpdatedAt:      "2022-01-02T00:00:00Z",
		}
	}
	events[500].UpdatedAt = "2022-01-03T00:00:00Z"

	atom := RenderEventsAtom(events, FeedConfig{
		ID:           origin + "/events.atom",
		Title:        "Example Community Events",
		Subtitle:     "Community events hosted by Example Community.",
		SelfURL:      origin + "/events.atom",
		AlternateURL: origin + "/events",
		AuthorName:   "Example Community",
		AuthorURI:    origin,
	})
	if count := strings.Count(atom, "<entry>"); count != 500 {
		t.Fatalf("feed contains %d entries, want 500", count)
	}
	if first := strings.Index(atom, "<entry>"); !strings.HasPrefix(atom[first:], "<entry>\n    <id>"+origin+"/events/archive-500/</id>") {
		t.Fatal("the most recently updated entry did not sort first")
	}
	if strings.Contains(atom, origin+"/events/archive-499/") || !strings.Contains(atom, origin+"/events/archive-498/") {
		t.Fatal("expected the entry with the highest ID among tied updates to be omitted")
	}
}

func TestEventsAtomConformance(t *testing.T) {
	const origin = "https://events.example.org"
	events := []Event{
		{
			ID:             origin + "/events/cancelled-already/",
			PageURL:        origin + "/events/cancelled-already/",
			JSONURL:        origin + "/events/cancelled-already/event.openajang.json",
			Title:          "Cancelled: Rainout Meetup",
			Summary:        "Rescheduling soon.",
			Status:         "cancelled",
			StatusNote:     "Storm signal raised.",
			StartsAt:       "2027-04-01T18:00:00+08:00",
			TimeZone:       "Asia/Manila",
			AttendanceMode: "physical",
			VenueName:      "City Hall",
			VenueCity:      "Example City",
			VenueStatus:    "tentative",
			Tags:           []string{" local ", "local", "meetup"},
			UpdatedAt:      "2027-03-10T10:00:00+02:00",
		},
		{
			ID:               origin + "/events/hybrid-live/",
			PageURL:          origin + "/events/hybrid-live/",
			JSONURL:          origin + "/events/hybrid-live/event.openajang.json",
			Title:            "Hybrid Live",
			Status:           "rescheduled",
			PreviousStartsAt: []string{"2027-04-05T14:00:00+08:00"},
			StartsAt:         "2027-04-12",
			EndsAt:           "2027-04-13",
			TimeZone:         "Asia/Manila",
			AttendanceMode:   "hybrid",
			VenueName:        "Hub",
			VenueCity:        "Example City",
			VirtualPlatform:  "Zoom",
			RegistrationURL:  origin + "/register",
			Tags:             []string{"hybrid"},
			UpdatedAt:        "2027-03-10T09:00:00Z",
		},
		{
			ID:              origin + "/events/postponed-one/",
			PageURL:         origin + "/events/postponed-one/",
			JSONURL:         origin + "/events/postponed-one/event.openajang.json",
			Title:           "Postponed Talk",
			Status:          "postponed",
			StartsAt:        "2027-04-20T18:00:00+08:00",
			AttendanceMode:  "virtual",
			VirtualPlatform: "Google Meet",
			UpdatedAt:       "2027-03-10T08:00:00Z",
		},
	}

	atom := RenderEventsAtom(events, FeedConfig{
		ID:           origin + "/events.atom",
		Title:        "Example Community Events",
		SelfURL:      origin + "/events.atom",
		AlternateURL: origin + "/events",
		AuthorName:   "Example Community",
		AuthorURI:    origin,
	})
	if strings.Contains(atom, "Cancelled: Cancelled:") {
		t.Fatalf("cancelled title double-prefixed:\n%s", atom)
	}
	if !strings.Contains(atom, "<title>Cancelled: Rainout Meetup</title>") {
		t.Fatalf("missing cancelled title:\n%s", atom)
	}
	if !strings.Contains(atom, "CANCELLED. Storm signal raised. When: 2027-04-01T18:00:00+08:00 (Asia/Manila). Where: City Hall (tentative), Example City. Rescheduling soon.") {
		t.Fatalf("missing structured cancelled summary:\n%s", atom)
	}
	if !strings.Contains(atom, "RESCHEDULED from 2027-04-05T14:00:00+08:00. When: 2027-04-12 to 2027-04-13 (Asia/Manila) (date only; time not published). Where: Hybrid: Hub, Example City and Online (Zoom, link to be announced). Registration open.") {
		t.Fatalf("missing structured hybrid summary:\n%s", atom)
	}
	if !strings.Contains(atom, "POSTPONED, replacement date not confirmed. Last scheduled: 2027-04-20T18:00:00+08:00. Where: Online (Google Meet, link to be announced).") {
		t.Fatalf("missing structured postponed summary:\n%s", atom)
	}
	if strings.Count(atom, `<category term="local"/>`) != 1 {
		t.Fatalf("expected deduplicated local category:\n%s", atom)
	}
	if strings.Contains(atom, "<subtitle>") {
		t.Fatalf("expected empty subtitle to be omitted:\n%s", atom)
	}

	idxHybrid := strings.Index(atom, "hybrid-live")
	idxCancelled := strings.Index(atom, "cancelled-already")
	idxPostponed := strings.Index(atom, "postponed-one")
	if !(idxHybrid < idxCancelled && idxCancelled < idxPostponed) {
		t.Fatalf("unexpected entry order: hybrid=%d cancelled=%d postponed=%d\n%s", idxHybrid, idxCancelled, idxPostponed, atom)
	}
}
