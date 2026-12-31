package catalog

import (
	"database/sql"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/issuedoc"
	"github.com/webdavao/site/server/internal/media"
	"github.com/webdavao/site/server/internal/openajang"
	"github.com/webdavao/site/server/internal/siteconfig"
)

type SiteInfo = siteconfig.SiteInfo

type EventSummary struct {
	Slug              string   `json:"slug"`
	OpenAjangID       string   `json:"openajangId"`
	Title             string   `json:"title"`
	Summary           string   `json:"summary"`
	Status            string   `json:"status"`
	StatusNote        string   `json:"statusNote"`
	StartsAt          string   `json:"startsAt"`
	EndsAt            string   `json:"endsAt"`
	TimeZone          string   `json:"timeZone"`
	PreviousStartsAt  string   `json:"previousStartsAt"`
	LocationType      string   `json:"locationType"`
	VenueName         string   `json:"venueName"`
	VenueAddress      string   `json:"venueAddress"`
	VenueLocality     string   `json:"venueLocality"`
	VenueRegion       string   `json:"venueRegion"`
	VenueCountry      string   `json:"venueCountry"`
	VenueStatus       string   `json:"venueStatus"`
	OnlinePlatform    string   `json:"onlinePlatform"`
	RegistrationURL   string   `json:"registrationUrl"`
	RegistrationLabel string   `json:"registrationLabel"`
	OrganizerName     string   `json:"organizerName"`
	OrganizerURL      string   `json:"organizerUrl"`
	CoverImageURL     string   `json:"coverImageUrl"`
	Tags              []string `json:"tags"`
	IsSample          bool     `json:"isSample"`
	OpenAjangJsonURL  string   `json:"openajangJsonUrl"`
	IcsURL            string   `json:"icsUrl"`
	PageURL           string   `json:"pageUrl"`
}

type EventDetail struct {
	EventSummary
	Description              string `json:"description"`
	VenueURL                 string `json:"venueUrl"`
	VenueInstructions        string `json:"venueInstructions"`
	OnlineURL                string `json:"onlineUrl"`
	OnlineInstructions       string `json:"onlineInstructions"`
	RegistrationInstructions string `json:"registrationInstructions"`
	SourceURL                string `json:"sourceUrl,omitempty"`
	SourcePublishedAt        string `json:"sourcePublishedAt,omitempty"`
	UpdatedAt                string `json:"updatedAt"`
}

type IssueNav struct {
	Slug        string `json:"slug"`
	IssueNumber int    `json:"issueNumber"`
	Title       string `json:"title"`
}

type IssueSummary struct {
	Slug          string `json:"slug"`
	IssueNumber   int    `json:"issueNumber"`
	Title         string `json:"title"`
	Summary       string `json:"summary"`
	PublishedAt   string `json:"publishedAt"`
	IsSample      bool   `json:"isSample"`
	PicksCount    int    `json:"picksCount"`
	EventsCount   int    `json:"eventsCount"`
	ProjectsCount int    `json:"projectsCount"`
}

type IssuePick struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Note    string `json:"note"`
	Content string `json:"content"`
	Sort    int    `json:"sort"`
}

type IssueEvent struct {
	ID                     string `json:"id"`
	Title                  string `json:"title"`
	URL                    string `json:"url"`
	WhenLabel              string `json:"whenLabel"`
	LocationLabel          string `json:"locationLabel"`
	Scope                  string `json:"scope"`
	Organizer              string `json:"organizer"`
	Note                   string `json:"note"`
	LocalEventSlug         string `json:"localEventSlug"`
	PosterURL              string `json:"posterUrl,omitempty"`
	OpenAjangURL           string `json:"openajangUrl,omitempty"`
	IcsURL                 string `json:"icsUrl,omitempty"`
	LocalEventOpenAjangURL string `json:"localEventOpenAjangUrl,omitempty"`
	LocalEventIcsURL       string `json:"localEventIcsUrl,omitempty"`
	Sort                   int    `json:"sort"`
}

type FeaturedProject struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	URL           string `json:"url"`
	RepoURL       string `json:"repoUrl"`
	Builder       string `json:"builder"`
	Summary       string `json:"summary"`
	ScreenshotURL string `json:"screenshotUrl"`
	IsSample      bool   `json:"isSample"`
	Sort          int    `json:"sort"`
}

type IssueDetail struct {
	IssueSummary
	Intro            string            `json:"intro"`
	Document         issuedoc.Document `json:"document"`
	MediaURLs        map[string]string `json:"mediaUrls,omitempty"`
	EmailSubject     string            `json:"emailSubject,omitempty"`
	ScheduledFor     string            `json:"scheduledFor,omitempty"`
	SendState        string            `json:"sendState,omitempty"`
	Picks            []IssuePick       `json:"picks"`
	Events           []IssueEvent      `json:"events"`
	FeaturedProjects []FeaturedProject `json:"featuredProjects"`
}

type HomeResponse struct {
	Site        SiteInfo      `json:"site"`
	NextEvent   *EventSummary `json:"nextEvent"`
	LatestIssue *IssueSummary `json:"latestIssue"`
}

// BuildSiteInfo projects the public site configuration fields for API consumers.
func BuildSiteInfo(app core.App) SiteInfo {
	cfg := siteconfig.Load(app)
	return SiteInfo{
		Origin:           cfg.Origin,
		ContactEmail:     cfg.ContactEmail,
		FacebookURL:      cfg.FacebookURL,
		StateOfWebURL:    cfg.StateOfWebURL,
		PWAPilipinasURL:  cfg.PWAPilipinasURL,
		CadenceAdjective: cfg.CadenceAdjective,
		ScheduleSentence: cfg.ScheduleSentence,
		SenderLocation:   cfg.SenderLocation,
		NoticeVersion:    cfg.NoticeVersion,
	}
}

// RegisterHooks registers PocketBase hooks for event defaults and openajang_id immutability.
func RegisterHooks(app core.App) {
	app.OnRecordCreate("events").BindFunc(func(e *core.RecordEvent) error {
		origin := siteconfig.CanonicalOrigin(e.App)
		slug := strings.TrimSpace(e.Record.GetString("slug"))
		if strings.TrimSpace(e.Record.GetString("openajang_id")) == "" {
			if slug != "" {
				e.Record.Set("openajang_id", siteconfig.AbsoluteURL(origin, "/events/"+url.PathEscape(slug)+"/"))
			} else {
				e.Record.Set("openajang_id", siteconfig.AbsoluteURL(origin, "/events/"+e.Record.Id+"/"))
			}
		}
		if strings.TrimSpace(e.Record.GetString("time_zone")) == "" {
			e.Record.Set("time_zone", "Asia/Manila")
		}
		if strings.TrimSpace(e.Record.GetString("organizer_name")) == "" {
			e.Record.Set("organizer_name", siteconfig.BrandName)
		}
		if strings.TrimSpace(e.Record.GetString("organizer_url")) == "" {
			e.Record.Set("organizer_url", origin)
		}
		return e.Next()
	})

	app.OnRecordUpdate("events").BindFunc(func(e *core.RecordEvent) error {
		orig := e.Record.Original()
		if orig != nil && orig.GetBool("published") {
			if strings.TrimSpace(e.Record.GetString("openajang_id")) != strings.TrimSpace(orig.GetString("openajang_id")) {
				return fmt.Errorf("openajang_id cannot be changed after an event is published")
			}
		}
		return e.Next()
	})
}

// RecordFileURL returns the PocketBase API file path for a record attachment field.
func RecordFileURL(collectionName string, record *core.Record, field string) string {
	filename := strings.TrimSpace(record.GetString(field))
	if filename == "" {
		return ""
	}
	return fmt.Sprintf("/api/files/%s/%s/%s", collectionName, record.Id, url.PathEscape(filename))
}

func parseTags(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	return out
}

func formatRecordUpdated(record *core.Record) string {
	updated := record.GetDateTime("updated").Time()
	if updated.IsZero() {
		updated = time.Now().UTC()
	}
	return updated.UTC().Format(time.RFC3339)
}

func eventDetailFromRecord(app core.App, r *core.Record) EventDetail {
	origin := siteconfig.CanonicalOrigin(app)
	slug := strings.TrimSpace(r.GetString("slug"))
	tz := strings.TrimSpace(r.GetString("time_zone"))
	if tz == "" {
		tz = "Asia/Manila"
	}
	orgName := strings.TrimSpace(r.GetString("organizer_name"))
	if orgName == "" {
		orgName = siteconfig.BrandName
	}
	orgURL := strings.TrimSpace(r.GetString("organizer_url"))
	if orgURL == "" {
		orgURL = origin
	}
	openajangID := strings.TrimSpace(r.GetString("openajang_id"))
	if openajangID == "" && slug != "" {
		openajangID = siteconfig.AbsoluteURL(origin, "/events/"+url.PathEscape(slug)+"/")
	}

	pagePath := "/events/" + url.PathEscape(slug) + "/"
	jsonPath := pagePath + "event.openajang.json"
	icsPath := ""
	if openajang.SupportsICSTimes(r.GetString("status"), r.GetString("starts_at"), r.GetString("ends_at")) {
		icsPath = pagePath + "event.ics"
	}

	sourcePublishedAt := ""
	if published := r.GetDateTime("source_published_at").Time(); !published.IsZero() {
		sourcePublishedAt = published.UTC().Format(time.RFC3339)
	}

	return EventDetail{
		EventSummary: EventSummary{
			Slug:              slug,
			OpenAjangID:       openajangID,
			Title:             r.GetString("title"),
			Summary:           r.GetString("summary"),
			Status:            r.GetString("status"),
			StatusNote:        r.GetString("status_note"),
			StartsAt:          r.GetString("starts_at"),
			EndsAt:            r.GetString("ends_at"),
			TimeZone:          tz,
			PreviousStartsAt:  r.GetString("previous_starts_at"),
			LocationType:      r.GetString("location_type"),
			VenueName:         r.GetString("venue_name"),
			VenueAddress:      r.GetString("venue_address"),
			VenueLocality:     r.GetString("venue_locality"),
			VenueRegion:       r.GetString("venue_region"),
			VenueCountry:      r.GetString("venue_country"),
			VenueStatus:       r.GetString("venue_status"),
			OnlinePlatform:    r.GetString("online_platform"),
			RegistrationURL:   r.GetString("registration_url"),
			RegistrationLabel: r.GetString("registration_label"),
			OrganizerName:     orgName,
			OrganizerURL:      orgURL,
			CoverImageURL:     RecordFileURL("events", r, "cover_image"),
			Tags:              parseTags(r.GetString("tags")),
			IsSample:          r.GetBool("is_sample"),
			OpenAjangJsonURL:  jsonPath,
			IcsURL:            icsPath,
			PageURL:           pagePath,
		},
		Description:              r.GetString("description"),
		VenueURL:                 r.GetString("venue_url"),
		VenueInstructions:        r.GetString("venue_instructions"),
		OnlineURL:                r.GetString("online_url"),
		OnlineInstructions:       r.GetString("online_instructions"),
		RegistrationInstructions: r.GetString("registration_instructions"),
		SourceURL:                r.GetString("source_url"),
		SourcePublishedAt:        sourcePublishedAt,
		UpdatedAt:                formatRecordUpdated(r),
	}
}

func parseEventTimestamp(raw, tzName string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, true
	}
	if len(raw) == 10 {
		loc := time.UTC
		if tzName != "" {
			if loaded, err := time.LoadLocation(tzName); err == nil {
				loc = loaded
			}
		}
		if t, err := time.ParseInLocation("2006-01-02", raw, loc); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func eventEffectiveEnd(ev EventDetail) (time.Time, bool) {
	if end, ok := parseEventTimestamp(ev.EndsAt, ev.TimeZone); ok {
		if len(strings.TrimSpace(ev.EndsAt)) == 10 {
			return end.Add(24 * time.Hour), true
		}
		return end, true
	}
	if start, ok := parseEventTimestamp(ev.StartsAt, ev.TimeZone); ok {
		if len(strings.TrimSpace(ev.StartsAt)) == 10 {
			return start.Add(24 * time.Hour), true
		}
		return start.Add(2 * time.Hour), true
	}
	return time.Time{}, false
}

// LoadHome assembles the homepage payload using now to choose the next event.
func LoadHome(app core.App, now time.Time) (HomeResponse, error) {
	events, err := LoadPublishedEvents(app)
	if err != nil {
		return HomeResponse{}, fmt.Errorf("failed to load events: %w", err)
	}
	issues, err := LoadPublishedIssues(app)
	if err != nil {
		return HomeResponse{}, fmt.Errorf("failed to load issues: %w", err)
	}
	var latestIssue *IssueSummary
	if len(issues) > 0 {
		latest := issues[0]
		latestIssue = &latest
	}
	return HomeResponse{
		Site:        BuildSiteInfo(app),
		NextEvent:   PickNextEvent(events, now),
		LatestIssue: latestIssue,
	}, nil
}

// LoadPublishedEvents returns all published events ordered newest first.
func LoadPublishedEvents(app core.App) ([]EventDetail, error) {
	records, err := app.FindRecordsByFilter(
		"events",
		"published = true",
		"-starts_at,slug",
		0,
		0,
	)
	if err != nil {
		return nil, err
	}
	items := make([]EventDetail, 0, len(records))
	for _, r := range records {
		items = append(items, eventDetailFromRecord(app, r))
	}
	return items, nil
}

// LoadPublishedEventBySlug loads a single published event by slug.
func LoadPublishedEventBySlug(app core.App, slug string) (*EventDetail, *core.Record, error) {
	records, err := app.FindRecordsByFilter(
		"events",
		"slug = {:slug} && published = true",
		"",
		1,
		0,
		dbx.Params{"slug": slug},
	)
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		return nil, nil, sql.ErrNoRows
	}
	d := eventDetailFromRecord(app, records[0])
	return &d, records[0], nil
}

// PickNextEvent chooses the soonest upcoming active event relative to now,
// falling back to the most recent event when no upcoming event remains.
func PickNextEvent(events []EventDetail, now time.Time) *EventSummary {
	if len(events) == 0 {
		return nil
	}
	var upcoming []EventDetail
	for _, ev := range events {
		if ev.Status == "cancelled" || ev.Status == "completed" {
			continue
		}
		end, ok := eventEffectiveEnd(ev)
		if !ok || !end.Before(now) {
			upcoming = append(upcoming, ev)
		}
	}
	if len(upcoming) > 0 {
		sort.Slice(upcoming, func(i, j int) bool {
			ti, oki := parseEventTimestamp(upcoming[i].StartsAt, upcoming[i].TimeZone)
			tj, okj := parseEventTimestamp(upcoming[j].StartsAt, upcoming[j].TimeZone)
			if oki && okj && !ti.Equal(tj) {
				return ti.Before(tj)
			}
			return upcoming[i].StartsAt < upcoming[j].StartsAt
		})
		s := upcoming[0].EventSummary
		return &s
	}

	sorted := append([]EventDetail(nil), events...)
	sort.Slice(sorted, func(i, j int) bool {
		ti, oki := parseEventTimestamp(sorted[i].StartsAt, sorted[i].TimeZone)
		tj, okj := parseEventTimestamp(sorted[j].StartsAt, sorted[j].TimeZone)
		if oki && okj && !ti.Equal(tj) {
			return ti.After(tj)
		}
		return sorted[i].StartsAt > sorted[j].StartsAt
	})
	s := sorted[0].EventSummary
	return &s
}

func formatIssueWhenLabel(ev *core.Record) string {
	startsAt := strings.TrimSpace(ev.GetString("starts_at"))
	if startsAt == "" {
		return ""
	}
	tzName := strings.TrimSpace(ev.GetString("time_zone"))
	if tzName == "" {
		tzName = "Asia/Manila"
	}
	t, ok := parseEventTimestamp(startsAt, tzName)
	if !ok {
		return startsAt
	}
	if len(startsAt) == 10 {
		return t.Format("Mon, Jan 2, 2006")
	}
	if loc, err := time.LoadLocation(tzName); err == nil {
		t = t.In(loc)
	}
	return t.Format("Mon, Jan 2, 2006 · 3:04 PM")
}

func buildIssueDetail(app core.App, issue *core.Record) (*IssueDetail, error) {
	pickRecords, err := app.FindRecordsByFilter(
		"issue_picks",
		"issue = {:issue}",
		"sort,created",
		0,
		0,
		dbx.Params{"issue": issue.Id},
	)
	if err != nil {
		return nil, err
	}
	picks := make([]IssuePick, 0, len(pickRecords))
	for _, r := range pickRecords {
		picks = append(picks, IssuePick{
			ID:      r.Id,
			Kind:    r.GetString("kind"),
			Title:   r.GetString("title"),
			URL:     r.GetString("url"),
			Note:    r.GetString("note"),
			Content: r.GetString("content"),
			Sort:    r.GetInt("sort"),
		})
	}

	eventRecords, err := app.FindRecordsByFilter(
		"issue_events",
		"issue = {:issue}",
		"sort,created",
		0,
		0,
		dbx.Params{"issue": issue.Id},
	)
	if err != nil {
		return nil, err
	}
	issueEvents := make([]IssueEvent, 0, len(eventRecords))
	for _, r := range eventRecords {
		ie := IssueEvent{
			ID:            r.Id,
			Title:         strings.TrimSpace(r.GetString("title")),
			URL:           strings.TrimSpace(r.GetString("url")),
			WhenLabel:     strings.TrimSpace(r.GetString("when_label")),
			LocationLabel: strings.TrimSpace(r.GetString("location_label")),
			Scope:         r.GetString("scope"),
			Organizer:     strings.TrimSpace(r.GetString("organizer")),
			Note:          r.GetString("note"),
			OpenAjangURL:  strings.TrimSpace(r.GetString("openajang_url")),
			IcsURL:        strings.TrimSpace(r.GetString("ics_url")),
			Sort:          r.GetInt("sort"),
		}
		if linkedID := strings.TrimSpace(r.GetString("event")); linkedID != "" {
			if linked, err := app.FindRecordById("events", linkedID); err == nil && linked != nil {
				linkedSlug := strings.TrimSpace(linked.GetString("slug"))
				if linked.GetBool("published") && linkedSlug != "" {
					ie.LocalEventSlug = linkedSlug
					eventPagePath := "/events/" + url.PathEscape(linkedSlug) + "/"
					ie.LocalEventOpenAjangURL = eventPagePath + "event.openajang.json"
					if openajang.SupportsICSTimes(linked.GetString("status"), linked.GetString("starts_at"), linked.GetString("ends_at")) {
						ie.LocalEventIcsURL = eventPagePath + "event.ics"
					}
					coverImage := linked.GetString("cover_image")
					if media.IsEmailSafeExt(coverImage) || media.IsWebP(coverImage) {
						ie.PosterURL = RecordFileURL("events", linked, "cover_image")
					}
					if ie.URL == "" {
						ie.URL = eventPagePath
					}
				}
				if ie.Title == "" {
					ie.Title = linked.GetString("title")
				}
				if ie.Organizer == "" {
					ie.Organizer = strings.TrimSpace(linked.GetString("organizer_name"))
					if ie.Organizer == "" {
						ie.Organizer = siteconfig.BrandName
					}
				}
				if ie.LocationLabel == "" {
					if locType := linked.GetString("location_type"); locType == "virtual" {
						ie.LocationLabel = "Online"
					} else if locality := strings.TrimSpace(linked.GetString("venue_locality")); locality != "" {
						ie.LocationLabel = locality
					} else if venue := strings.TrimSpace(linked.GetString("venue_name")); venue != "" {
						ie.LocationLabel = venue
					}
				}
				if ie.WhenLabel == "" {
					ie.WhenLabel = formatIssueWhenLabel(linked)
				}
			}
		}
		issueEvents = append(issueEvents, ie)
	}

	projectIDs := issue.GetStringSlice("featured_projects")
	projects := make([]FeaturedProject, 0, len(projectIDs))
	if len(projectIDs) > 0 {
		for _, pid := range projectIDs {
			p, err := app.FindRecordById("featured_projects", pid)
			if err != nil || p == nil {
				continue
			}
			projects = append(projects, FeaturedProject{
				ID:            p.Id,
				Name:          p.GetString("name"),
				URL:           p.GetString("url"),
				RepoURL:       p.GetString("repo_url"),
				Builder:       p.GetString("builder"),
				Summary:       p.GetString("summary"),
				ScreenshotURL: RecordFileURL("featured_projects", p, "screenshot"),
				IsSample:      p.GetBool("is_sample"),
				Sort:          p.GetInt("sort"),
			})
		}
		sort.SliceStable(projects, func(i, j int) bool {
			return projects[i].Sort < projects[j].Sort
		})
	}

	legacyPicks := make([]issuedoc.LegacyPick, 0, len(picks))
	for _, p := range picks {
		legacyPicks = append(legacyPicks, issuedoc.LegacyPick{
			ID:      p.ID,
			Kind:    p.Kind,
			Title:   p.Title,
			URL:     p.URL,
			Note:    p.Note,
			Content: p.Content,
		})
	}
	doc := issuedoc.NormalizeIssue(issue.Get("blocks"), issue.GetString("intro"), legacyPicks)

	mediaFiles := issue.GetStringSlice("media")
	var mediaURLs map[string]string
	if len(mediaFiles) > 0 {
		mediaURLs = make(map[string]string, len(mediaFiles))
		for _, filename := range mediaFiles {
			trimmed := strings.TrimSpace(filename)
			if trimmed == "" {
				continue
			}
			mediaURLs[trimmed] = fmt.Sprintf("/api/files/newsletter_issues/%s/%s", issue.Id, url.PathEscape(trimmed))
		}
	}

	sendState := strings.TrimSpace(issue.GetString("send_state"))
	if sendState == "" {
		sendState = "unsent"
	}

	return &IssueDetail{
		IssueSummary: IssueSummary{
			Slug:          issue.GetString("slug"),
			IssueNumber:   issue.GetInt("issue_number"),
			Title:         issue.GetString("title"),
			Summary:       issue.GetString("summary"),
			PublishedAt:   issue.GetString("published_at"),
			IsSample:      issue.GetBool("is_sample"),
			PicksCount:    len(picks),
			EventsCount:   len(issueEvents),
			ProjectsCount: len(projects),
		},
		Intro:            issue.GetString("intro"),
		Document:         doc,
		MediaURLs:        mediaURLs,
		EmailSubject:     strings.TrimSpace(issue.GetString("email_subject")),
		ScheduledFor:     strings.TrimSpace(issue.GetString("scheduled_for")),
		SendState:        sendState,
		Picks:            picks,
		Events:           issueEvents,
		FeaturedProjects: projects,
	}, nil
}

// BuildIssueDetail loads an issue record's related picks, events, featured projects, normalized blocks, and media URLs.
func BuildIssueDetail(app core.App, issue *core.Record) (*IssueDetail, error) {
	return buildIssueDetail(app, issue)
}

// LoadIssueByID loads a newsletter issue (draft or published) by PocketBase record ID.
func LoadIssueByID(app core.App, id string) (*IssueDetail, *core.Record, error) {
	record, err := app.FindRecordById("newsletter_issues", id)
	if err != nil {
		return nil, nil, err
	}
	detail, err := buildIssueDetail(app, record)
	if err != nil {
		return nil, nil, err
	}
	return detail, record, nil
}

// LoadIssueBySlug loads a newsletter issue with its picks, events, and featured projects.
func LoadIssueBySlug(app core.App, slug string, allowDraft bool) (*IssueDetail, *core.Record, error) {
	filter := "slug = {:slug}"
	if !allowDraft {
		filter += " && status = 'published'"
	}
	records, err := app.FindRecordsByFilter(
		"newsletter_issues",
		filter,
		"",
		1,
		0,
		dbx.Params{"slug": slug},
	)
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		return nil, nil, sql.ErrNoRows
	}
	detail, err := buildIssueDetail(app, records[0])
	if err != nil {
		return nil, nil, err
	}
	return detail, records[0], nil
}

// LoadPublishedIssues returns summaries of all published newsletter issues sorted newest first.
// Item counts are fetched in bulk to avoid per-issue N+1 queries.
func LoadPublishedIssues(app core.App) ([]IssueSummary, error) {
	records, err := app.FindRecordsByFilter(
		"newsletter_issues",
		"status = 'published'",
		"-issue_number,-published_at",
		0,
		0,
	)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return []IssueSummary{}, nil
	}

	issueIDs := make([]any, len(records))
	for i, r := range records {
		issueIDs[i] = r.Id
	}

	pickCounts, err := countByIssue(app, "issue_picks", issueIDs)
	if err != nil {
		return nil, err
	}
	eventCounts, err := countByIssue(app, "issue_events", issueIDs)
	if err != nil {
		return nil, err
	}

	items := make([]IssueSummary, 0, len(records))
	for _, r := range records {
		items = append(items, IssueSummary{
			Slug:          r.GetString("slug"),
			IssueNumber:   r.GetInt("issue_number"),
			Title:         r.GetString("title"),
			Summary:       r.GetString("summary"),
			PublishedAt:   r.GetString("published_at"),
			IsSample:      r.GetBool("is_sample"),
			PicksCount:    pickCounts[r.Id],
			EventsCount:   eventCounts[r.Id],
			ProjectsCount: len(r.GetStringSlice("featured_projects")),
		})
	}
	return items, nil
}

func countByIssue(app core.App, table string, issueIDs []any) (map[string]int, error) {
	if len(issueIDs) == 0 {
		return map[string]int{}, nil
	}
	type row struct {
		Issue string `db:"issue"`
		Total int    `db:"total"`
	}
	var rows []row
	err := app.DB().
		Select("issue", "COUNT(*) AS total").
		From(table).
		Where(dbx.In("issue", issueIDs...)).
		GroupBy("issue").
		All(&rows)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(rows))
	for _, r := range rows {
		counts[r.Issue] = r.Total
	}
	return counts, nil
}
