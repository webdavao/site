package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/openajang"
	"github.com/webdavao/site/server/internal/siteconfig"
)

func toOpenAjangEvent(origin string, ev catalog.EventDetail) openajang.Event {
	var prev []string
	if p := strings.TrimSpace(ev.PreviousStartsAt); p != "" {
		prev = []string{p}
	}
	coverURL := ""
	if c := strings.TrimSpace(ev.CoverImageURL); c != "" {
		coverURL = siteconfig.AbsoluteURL(origin, c)
	}
	icsURL := ""
	if u := strings.TrimSpace(ev.IcsURL); u != "" {
		icsURL = siteconfig.AbsoluteURL(origin, u)
	}
	jsonURL := ""
	if u := strings.TrimSpace(ev.OpenAjangJsonURL); u != "" {
		jsonURL = siteconfig.AbsoluteURL(origin, u)
	}
	return openajang.Event{
		ID:                       ev.OpenAjangID,
		Slug:                     ev.Slug,
		PageURL:                  siteconfig.AbsoluteURL(origin, strings.TrimSpace(ev.PageURL)),
		JSONURL:                  jsonURL,
		ICSURL:                   icsURL,
		Title:                    ev.Title,
		Summary:                  ev.Summary,
		Description:              ev.Description,
		Status:                   ev.Status,
		StatusNote:               ev.StatusNote,
		StartsAt:                 ev.StartsAt,
		EndsAt:                   ev.EndsAt,
		TimeZone:                 ev.TimeZone,
		PreviousStartsAt:         prev,
		AttendanceMode:           ev.LocationType,
		VenueStatus:              ev.VenueStatus,
		VenueName:                ev.VenueName,
		VenueAddress:             ev.VenueAddress,
		VenueCity:                ev.VenueLocality,
		VenueRegion:              ev.VenueRegion,
		VenueCountry:             ev.VenueCountry,
		VenueURL:                 ev.VenueURL,
		VenueInstructions:        ev.VenueInstructions,
		VirtualURL:               ev.OnlineURL,
		VirtualPlatform:          ev.OnlinePlatform,
		VirtualInstructions:      ev.OnlineInstructions,
		RegistrationURL:          ev.RegistrationURL,
		RegistrationInstructions: ev.RegistrationInstructions,
		SourceURL:                ev.SourceURL,
		CoverImageURL:            coverURL,
		OrganizerName:            ev.OrganizerName,
		OrganizerURL:             ev.OrganizerURL,
		Tags:                     ev.Tags,
		UpdatedAt:                ev.UpdatedAt,
	}
}

func toOpenAjangEvents(origin string, events []catalog.EventDetail) []openajang.Event {
	out := make([]openajang.Event, len(events))
	for i, ev := range events {
		out[i] = toOpenAjangEvent(origin, ev)
	}
	return out
}

func openAjangFeedConfig(cfg siteconfig.Config) openajang.FeedConfig {
	return openajang.FeedConfig{
		ID:           siteconfig.AbsoluteURL(cfg.Origin, "/events.atom"),
		Title:        siteconfig.BrandName + " Events",
		Subtitle:     "Community events hosted by " + siteconfig.BrandName + ".",
		Language:     "en",
		SelfURL:      siteconfig.AbsoluteURL(cfg.Origin, "/events.atom"),
		AlternateURL: siteconfig.AbsoluteURL(cfg.Origin, "/events"),
		AuthorName:   siteconfig.BrandName,
		AuthorURI:    cfg.Origin,
		MaxEntries:   openajang.DefaultMaxFeedEntries,
	}
}

func openAjangCalendarConfig(name string) openajang.CalendarConfig {
	return openajang.CalendarConfig{
		Name:   name,
		ProdID: siteconfig.ICSProdID,
	}
}

func writeCORSBlob(e *core.RequestEvent, status int, contentType string, body []byte) error {
	e.Response.Header().Set("Content-Type", contentType)
	e.Response.Header().Set("Access-Control-Allow-Origin", "*")
	e.Response.WriteHeader(status)
	_, err := e.Response.Write(body)
	return err
}

func registerOpenAjang(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/events/{slug}/event.openajang.json", func(e *core.RequestEvent) error {
			slug := strings.TrimSpace(e.Request.PathValue("slug"))
			ev, _, err := catalog.LoadPublishedEventBySlug(e.App, slug)
			if errors.Is(err, sql.ErrNoRows) {
				return e.NotFoundError("event not found", err)
			}
			if err != nil {
				return e.InternalServerError("failed to load event", err)
			}
			cfg := siteconfig.Load(e.App)
			payload, err := openajang.RenderEventJSON(toOpenAjangEvent(cfg.Origin, *ev))
			if err != nil {
				return e.InternalServerError("failed to marshal openajang event", err)
			}
			return writeCORSBlob(e, http.StatusOK, openajang.MediaType+"; charset=utf-8", payload)
		})

		se.Router.GET("/events/{slug}/event.ics", func(e *core.RequestEvent) error {
			slug := strings.TrimSpace(e.Request.PathValue("slug"))
			ev, _, err := catalog.LoadPublishedEventBySlug(e.App, slug)
			if errors.Is(err, sql.ErrNoRows) {
				return e.NotFoundError("event not found", err)
			}
			if err != nil {
				return e.InternalServerError("failed to load event", err)
			}
			cfg := siteconfig.Load(e.App)
			ics, ok := openajang.RenderEventICS(toOpenAjangEvent(cfg.Origin, *ev), openAjangCalendarConfig(ev.Title))
			if !ok {
				return e.NotFoundError("event cannot be exported to iCalendar", nil)
			}
			return writeCORSBlob(e, http.StatusOK, openajang.ICalMediaType, []byte(ics))
		})

		se.Router.GET("/events.atom", func(e *core.RequestEvent) error {
			events, err := catalog.LoadPublishedEvents(e.App)
			if err != nil {
				return e.InternalServerError("failed to load events", err)
			}
			cfg := siteconfig.Load(e.App)
			atom := openajang.RenderEventsAtom(toOpenAjangEvents(cfg.Origin, events), openAjangFeedConfig(cfg))
			return writeCORSBlob(e, http.StatusOK, openajang.AtomMediaType, []byte(atom))
		})

		se.Router.GET("/events.ics", func(e *core.RequestEvent) error {
			events, err := catalog.LoadPublishedEvents(e.App)
			if err != nil {
				return e.InternalServerError("failed to load events", err)
			}
			cfg := siteconfig.Load(e.App)
			ics := openajang.RenderCalendarICS(toOpenAjangEvents(cfg.Origin, events), openAjangCalendarConfig(siteconfig.BrandName+" Events"))
			return writeCORSBlob(e, http.StatusOK, openajang.ICalMediaType, []byte(ics))
		})

		se.Router.GET("/newsletter.atom", func(e *core.RequestEvent) error {
			issues, err := catalog.LoadPublishedIssues(e.App)
			if err != nil {
				return e.InternalServerError("failed to load newsletter issues", err)
			}
			atom := renderNewsletterAtom(siteconfig.CanonicalOrigin(e.App), issues)
			return writeCORSBlob(e, http.StatusOK, openajang.AtomMediaType, []byte(atom))
		})

		return se.Next()
	})
}
