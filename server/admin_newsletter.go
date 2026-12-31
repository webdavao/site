package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/filesystem"

	"github.com/webdavao/site/server/internal/adminauth"
	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/issuedoc"
	"github.com/webdavao/site/server/internal/newsletter"
	"github.com/webdavao/site/server/internal/openajang"
	"github.com/webdavao/site/server/internal/ratelimit"
	"github.com/webdavao/site/server/internal/siteconfig"
	"github.com/webdavao/site/server/internal/timeutil"
)

const (
	adminLoginRateLimitMax    = 10
	adminLoginRateLimitWindow = 15 * time.Minute
	maxMediaUploadBytes       = 5 * 1024 * 1024
)

var (
	adminSlugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	allowedUploadContentTypes = map[string]string{
		"image/png":  ".png",
		"image/jpeg": ".jpg",
		"image/gif":  ".gif",
		"image/webp": ".webp",
	}
)

type adminIssueListItem struct {
	ID                string `json:"id"`
	Slug              string `json:"slug"`
	IssueNumber       int    `json:"issueNumber"`
	Title             string `json:"title"`
	Summary           string `json:"summary"`
	Status            string `json:"status"`
	SendState         string `json:"sendState"`
	PublishedAt       string `json:"publishedAt"`
	ScheduledFor      string `json:"scheduledFor,omitempty"`
	SentAt            string `json:"sentAt,omitempty"`
	ResendBroadcastID string `json:"resendBroadcastId,omitempty"`
	IsSample          bool   `json:"isSample"`
	PicksCount        int    `json:"picksCount"`
	EventsCount       int    `json:"eventsCount"`
	ProjectsCount     int    `json:"projectsCount"`
	BlocksCount       int    `json:"blocksCount"`
	MediaCount        int    `json:"mediaCount"`
	UpdatedAt         string `json:"updatedAt"`
}

type adminMediaItem struct {
	Filename string `json:"filename"`
	URL      string `json:"url"`
	EmailURL string `json:"emailUrl"`
	InUse    bool   `json:"inUse"`
}

type adminIssueEventInput struct {
	ID            string `json:"id,omitempty"`
	EventID       string `json:"eventId,omitempty"`
	Title         string `json:"title"`
	URL           string `json:"url"`
	WhenLabel     string `json:"whenLabel"`
	LocationLabel string `json:"locationLabel"`
	Scope         string `json:"scope"`
	Organizer     string `json:"organizer"`
	Note          string `json:"note"`
	OpenAjangURL  string `json:"openajangUrl,omitempty"`
	IcsURL        string `json:"icsUrl,omitempty"`
}

type adminIssueEventItem struct {
	adminIssueEventInput
	LocalEventSlug         string `json:"localEventSlug,omitempty"`
	PosterURL              string `json:"posterUrl,omitempty"`
	LocalEventOpenAjangURL string `json:"localEventOpenAjangUrl,omitempty"`
	LocalEventIcsURL       string `json:"localEventIcsUrl,omitempty"`
	Sort                   int    `json:"sort"`
}

type adminEventOption struct {
	ID            string `json:"id"`
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	WhenLabel     string `json:"whenLabel"`
	LocationLabel string `json:"locationLabel"`
	Organizer     string `json:"organizer"`
	Published     bool   `json:"published"`
}

type adminProjectOption struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	RepoURL  string `json:"repoUrl"`
	Builder  string `json:"builder"`
	Summary  string `json:"summary"`
	Featured bool   `json:"featured"`
	IsSample bool   `json:"isSample"`
}

type adminIssuePayload struct {
	ID                string               `json:"id"`
	Slug              string               `json:"slug"`
	IssueNumber       int                  `json:"issueNumber"`
	Title             string               `json:"title"`
	Summary           string               `json:"summary"`
	Intro             string               `json:"intro"`
	EmailSubject      string               `json:"emailSubject"`
	Status            string               `json:"status"`
	SendState         string               `json:"sendState"`
	PublishedAt       string               `json:"publishedAt"`
	ScheduledFor      string               `json:"scheduledFor"`
	SentAt            string               `json:"sentAt"`
	ResendBroadcastID string               `json:"resendBroadcastId"`
	IsSample          bool                 `json:"isSample"`
	Document          issuedoc.Document    `json:"document"`
	Media             []adminMediaItem     `json:"media"`
	MediaURLs         map[string]string    `json:"mediaUrls"`
	Events            []adminIssueEventItem `json:"events"`
	FeaturedProjectIDs []string            `json:"featuredProjectIds"`
	FeaturedProjects  []catalog.FeaturedProject `json:"featuredProjects"`
	AvailableEvents   []adminEventOption   `json:"availableEvents"`
	AvailableProjects []adminProjectOption `json:"availableProjects"`
	UpdatedAt         string               `json:"updatedAt"`
}

type adminIssuePatchRequest struct {
	Title              *string                 `json:"title"`
	IssueNumber        *int                    `json:"issueNumber"`
	Slug               *string                 `json:"slug"`
	Summary            *string                 `json:"summary"`
	Intro              *string                 `json:"intro"`
	EmailSubject       *string                 `json:"emailSubject"`
	Status             *string                 `json:"status"`
	PublishedAt        *string                 `json:"publishedAt"`
	IsSample           *bool                   `json:"isSample"`
	Document           *issuedoc.Document      `json:"document"`
	Events             *[]adminIssueEventInput `json:"events"`
	FeaturedProjectIDs *[]string               `json:"featuredProjectIds"`
}

type adminSettingsPayload struct {
	CadenceAdjective string `json:"cadenceAdjective"`
	ScheduleSentence string `json:"scheduleSentence"`
	SenderLocation   string `json:"senderLocation"`
	ReplyToEmail     string `json:"replyToEmail"`
	NoticeVersion    string `json:"noticeVersion"`
}

func registerAdminNewsletter(app core.App, svc *newsletter.Service, resolver *openajang.Resolver) {
	if resolver == nil {
		resolver = openajang.NewResolver()
	}
	loginLimiter := ratelimit.NewSQLiteLimiter(app)

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		// Auth endpoints
		se.Router.POST("/api/admin/auth/login", func(re *core.RequestEvent) error {
			allowed, _, rlErr := loginLimiter.Allow(
				re.Request.Context(),
				ratelimit.HashKey("admin:login:", re.RealIP()),
				adminLoginRateLimitMax,
				adminLoginRateLimitWindow,
			)
			if rlErr != nil {
				return rlErr
			}
			if !allowed {
				return re.JSON(http.StatusTooManyRequests, map[string]string{
					"error": "Too many sign-in attempts. Please wait 15 minutes and try again.",
				})
			}

			var body struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Invalid request body.",
				})
			}

			origin := siteconfig.CanonicalOrigin(re.App)
			secureCookie := adminauth.SecureCookieForOrigin(origin)
			cookie, info, err := adminauth.Login(re.App, body.Email, body.Password, secureCookie)
			if err != nil {
				return re.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Invalid email or password.",
				})
			}

			http.SetCookie(re.Response, &cookie)
			cfg := siteconfig.Load(re.App)
			return re.JSON(http.StatusOK, map[string]any{
				"ok":                 true,
				"user":               info,
				"resendConfigured":   cfg.ResendAPIKey != "",
				"audienceConfigured": cfg.ResendAudienceID != "",
				"replyTo":            cfg.ReplyToEmail,
			})
		})

		se.Router.POST("/api/admin/auth/logout", func(re *core.RequestEvent) error {
			origin := siteconfig.CanonicalOrigin(re.App)
			cookie := adminauth.Logout(adminauth.SecureCookieForOrigin(origin))
			http.SetCookie(re.Response, &cookie)
			return re.JSON(http.StatusOK, map[string]bool{"ok": true})
		})

		se.Router.GET("/api/admin/auth/me", func(re *core.RequestEvent) error {
			record, _, err := adminauth.AuthenticateRequest(re)
			if err != nil {
				return re.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Authentication required.",
				})
			}
			cfg := siteconfig.Load(re.App)
			return re.JSON(http.StatusOK, map[string]any{
				"ok": true,
				"user": adminauth.SuperuserInfo{
					ID:    record.Id,
					Email: record.Email(),
				},
				"resendConfigured":   cfg.ResendAPIKey != "",
				"audienceConfigured": cfg.ResendAudienceID != "",
				"replyTo":            cfg.ReplyToEmail,
				"origin":             cfg.Origin,
			})
		})

		// Protected admin newsletter workspace API
		g := se.Router.Group("/api/admin/newsletter")
		g.Bind(adminauth.RequireSuperuser())

		g.GET("/issues", func(re *core.RequestEvent) error {
			items, err := loadAdminIssueList(re.App)
			if err != nil {
				return re.InternalServerError("failed to load issues", err)
			}
			counts := map[string]int{
				"total":                len(items),
				"draft":                0,
				"published":            0,
				"scheduled":            0,
				"sent":                 0,
				"needs_reconciliation": 0,
			}
			for _, item := range items {
				if item.Status == "published" {
					counts["published"]++
				} else {
					counts["draft"]++
				}
				switch item.SendState {
				case "scheduled":
					counts["scheduled"]++
				case "sent":
					counts["sent"]++
				case "needs_reconciliation":
					counts["needs_reconciliation"]++
				}
			}
			return re.JSON(http.StatusOK, map[string]any{
				"items":  items,
				"counts": counts,
			})
		})

		g.POST("/issues", func(re *core.RequestEvent) error {
			var body struct {
				Title       string `json:"title"`
				IssueNumber int    `json:"issueNumber"`
				Slug        string `json:"slug"`
				Summary     string `json:"summary"`
				IsSample    bool   `json:"isSample"`
			}
			if re.Request.Body != nil && re.Request.ContentLength != 0 {
				if err := re.BindBody(&body); err != nil && !errors.Is(err, io.EOF) {
					return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
				}
			}

			col, err := re.App.FindCollectionByNameOrId("newsletter_issues")
			if err != nil {
				return err
			}

			issueNum := body.IssueNumber
			if issueNum <= 0 {
				issueNum = nextIssueNumber(re.App)
			}
			slug := strings.TrimSpace(strings.ToLower(body.Slug))
			if slug == "" {
				slug = suggestUniqueIssueSlug(re.App, issueNum)
			} else if !adminSlugRe.MatchString(slug) {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Slug must contain lowercase letters, numbers, and single hyphens only.",
				})
			}

			title := strings.TrimSpace(body.Title)
			if title == "" {
				title = fmt.Sprintf("webDavao Issue #%02d", issueNum)
			}

			emptyDoc := issuedoc.Document{
				Version: issuedoc.SchemaVersion,
				Blocks:  []issuedoc.Block{},
			}
			encodedDoc, _ := json.Marshal(emptyDoc)

			rec := core.NewRecord(col)
			rec.Set("issue_number", issueNum)
			rec.Set("slug", slug)
			rec.Set("title", title)
			rec.Set("summary", strings.TrimSpace(body.Summary))
			rec.Set("intro", "")
			rec.Set("status", "draft")
			rec.Set("send_state", "unsent")
			rec.Set("is_sample", body.IsSample)
			rec.Set("blocks", string(encodedDoc))

			if err := re.App.Save(rec); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": fmt.Sprintf("Could not create draft: %v", err),
				})
			}

			payload, err := buildAdminIssuePayload(re.App, rec)
			if err != nil {
				return err
			}
			return re.JSON(http.StatusCreated, payload)
		})

		// Unified two-segment dispatcher avoids Go ServeMux conflicts between:
		// - GET  /issues/{id}, /subscribers/sync-health, /{slug}/preview-email
		// - POST /subscribers/retry-sync, /{slug}/test-email, /{slug}/send
		g.GET("/{seg1}/{seg2}", func(re *core.RequestEvent) error {
			seg1 := strings.TrimSpace(re.Request.PathValue("seg1"))
			seg2 := strings.TrimSpace(re.Request.PathValue("seg2"))

			if seg1 == "issues" {
				rec, err := findIssueByIDOrSlug(re.App, seg2)
				if err != nil {
					return re.JSON(http.StatusNotFound, map[string]string{"error": "Newsletter issue not found."})
				}
				payload, err := buildAdminIssuePayload(re.App, rec)
				if err != nil {
					return re.InternalServerError("failed to load issue", err)
				}
				return re.JSON(http.StatusOK, payload)
			}

			if seg1 == "subscribers" && seg2 == "sync-health" {
				records, err := re.App.FindAllRecords("subscribers")
				if err != nil {
					return re.InternalServerError("failed to load subscribers", err)
				}
				counts := map[string]int{
					"active":          0,
					"pending_confirm": 0,
					"pending_sync":    0,
					"sync_failed":     0,
					"unsubscribed":    0,
					"total":           len(records),
				}
				attention := make([]map[string]any, 0)
				for _, r := range records {
					st := r.GetString("status")
					if _, ok := counts[st]; ok {
						counts[st]++
					}
					if st == "pending_sync" || st == "sync_failed" {
						attention = append(attention, map[string]any{
							"id":            r.Id,
							"email":         r.GetString("email"),
							"status":        st,
							"syncAttempts":  r.GetInt("sync_attempts"),
							"nextSyncAt":    r.GetString("next_sync_at"),
							"lastSyncError": r.GetString("last_sync_error"),
							"confirmedAt":   r.GetString("confirmed_at"),
						})
					}
				}
				return re.JSON(http.StatusOK, map[string]any{
					"counts": counts,
					"rows":   attention,
				})
			}

			if seg2 == "preview-email" {
				rendered, err := svc.PreviewIssue(re.Request.Context(), re.App, seg1)
				if err != nil {
					return writeNewsletterError(re, err)
				}
				if re.Request.URL.Query().Get("format") == "json" {
					return re.JSON(http.StatusOK, rendered)
				}
				return re.HTML(http.StatusOK, rendered.HTML)
			}

			return re.JSON(http.StatusNotFound, map[string]string{"error": "Not found."})
		})

		g.POST("/{seg1}/{seg2}", func(re *core.RequestEvent) error {
			seg1 := strings.TrimSpace(re.Request.PathValue("seg1"))
			seg2 := strings.TrimSpace(re.Request.PathValue("seg2"))

			if seg1 == "subscribers" && seg2 == "retry-sync" {
				var body struct {
					Force bool   `json:"force"`
					ID    string `json:"id"`
				}
				if re.Request.Body != nil && re.Request.ContentLength != 0 {
					if err := re.BindBody(&body); err != nil && !errors.Is(err, io.EOF) {
						return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
					}
				}
				if strings.TrimSpace(body.ID) != "" {
					res, err := svc.RetrySubscriberSync(re.Request.Context(), re.App, body.ID)
					if err != nil {
						return writeNewsletterError(re, err)
					}
					return re.JSON(http.StatusOK, res)
				}
				res, err := svc.RetryPendingSyncsWithOptions(re.Request.Context(), re.App, 100, newsletter.RetrySyncOptions{
					Force: body.Force,
				})
				if err != nil {
					return re.InternalServerError("failed to retry pending syncs", err)
				}
				return re.JSON(http.StatusOK, res)
			}

			if seg2 == "test-email" {
				var body struct {
					To string `json:"to"`
				}
				if err := re.BindBody(&body); err != nil {
					return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
				}
				res, err := svc.SendTestIssue(re.Request.Context(), re.App, seg1, body.To)
				if err != nil {
					return writeNewsletterError(re, err)
				}
				return re.JSON(http.StatusOK, res)
			}

			if seg2 == "send" {
				res, err := svc.BroadcastIssue(re.Request.Context(), re.App, seg1)
				if err != nil {
					return writeNewsletterError(re, err)
				}
				return re.JSON(http.StatusOK, res)
			}

			return re.JSON(http.StatusNotFound, map[string]string{"error": "Not found."})
		})

		g.PATCH("/issues/{id}", func(re *core.RequestEvent) error {
			rec, err := findIssueByIDOrSlug(re.App, re.Request.PathValue("id"))
			if err != nil {
				return re.JSON(http.StatusNotFound, map[string]string{"error": "Newsletter issue not found."})
			}

			var body adminIssuePatchRequest
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
			}

			var saveErr error
			txErr := re.App.RunInTransaction(func(txApp core.App) error {
				txRec, err := txApp.FindRecordById("newsletter_issues", rec.Id)
				if err != nil {
					return err
				}

				if body.Title != nil {
					t := strings.TrimSpace(*body.Title)
					if t == "" || len(t) > 255 {
						saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: "Title must be between 1 and 255 characters."}
						return saveErr
					}
					txRec.Set("title", t)
				}
				if body.IssueNumber != nil {
					if *body.IssueNumber < 1 {
						saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: "Issue number must be 1 or greater."}
						return saveErr
					}
					txRec.Set("issue_number", *body.IssueNumber)
				}
				if body.Slug != nil {
					slug := strings.TrimSpace(strings.ToLower(*body.Slug))
					if !adminSlugRe.MatchString(slug) || len(slug) > 120 {
						saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: "Slug must use lowercase letters, numbers, and hyphens only."}
						return saveErr
					}
					txRec.Set("slug", slug)
				}
				if body.Summary != nil {
					txRec.Set("summary", strings.TrimSpace(*body.Summary))
				}
				if body.Intro != nil {
					txRec.Set("intro", *body.Intro)
				}
				if body.EmailSubject != nil {
					subj := strings.TrimSpace(*body.EmailSubject)
					if len(subj) > 160 {
						saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: "Email subject must be 160 characters or fewer."}
						return saveErr
					}
					txRec.Set("email_subject", subj)
				}
				if body.Status != nil {
					st := strings.TrimSpace(*body.Status)
					if st != "draft" && st != "published" {
						saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: "Status must be draft or published."}
						return saveErr
					}
					txRec.Set("status", st)
					if st == "published" && strings.TrimSpace(txRec.GetString("published_at")) == "" && (body.PublishedAt == nil || strings.TrimSpace(*body.PublishedAt) == "") {
						txRec.Set("published_at", time.Now().UTC().Format(time.RFC3339))
					}
				}
				if body.PublishedAt != nil {
					rawPub := strings.TrimSpace(*body.PublishedAt)
					if rawPub != "" {
						if t, parseErr := time.Parse(time.RFC3339, rawPub); parseErr == nil {
							rawPub = t.UTC().Format(time.RFC3339)
						} else if t, parseErr := time.Parse("2006-01-02", rawPub); parseErr == nil {
							rawPub = t.UTC().Format(time.RFC3339)
						} else {
							saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: "publishedAt must be RFC3339 or YYYY-MM-DD."}
							return saveErr
						}
					}
					txRec.Set("published_at", rawPub)
				}
				if body.IsSample != nil {
					txRec.Set("is_sample", *body.IsSample)
				}

				if body.Document != nil {
					allowedMedia := make(map[string]bool)
					for _, mf := range txRec.GetStringSlice("media") {
						allowedMedia[mf] = true
					}
					if err := issuedoc.ValidateBlocks(*body.Document, allowedMedia); err != nil {
						saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: err.Error()}
						return saveErr
					}
					encoded, err := json.Marshal(*body.Document)
					if err != nil {
						return err
					}
					txRec.Set("blocks", string(encoded))
				}

				if body.FeaturedProjectIDs != nil {
					cleanIDs := make([]string, 0, len(*body.FeaturedProjectIDs))
					seen := make(map[string]bool)
					for _, rawID := range *body.FeaturedProjectIDs {
						id := strings.TrimSpace(rawID)
						if id == "" || seen[id] {
							continue
						}
						if _, err := txApp.FindRecordById("featured_projects", id); err != nil {
							saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: fmt.Sprintf("Featured project %q not found.", id)}
							return saveErr
						}
						seen[id] = true
						cleanIDs = append(cleanIDs, id)
					}
					txRec.Set("featured_projects", cleanIDs)
					// Persist sort order to match the issue editor ordering.
					for idx, pid := range cleanIDs {
						if pRec, err := txApp.FindRecordById("featured_projects", pid); err == nil {
							if pRec.GetInt("sort") != idx {
								pRec.Set("sort", idx)
								if err := txApp.Save(pRec); err != nil {
									return err
								}
							}
						}
					}
				}

				if err := txApp.Save(txRec); err != nil {
					saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: err.Error()}
					return saveErr
				}

				if body.Events != nil {
					if err := syncIssueEvents(txApp, txRec.Id, *body.Events); err != nil {
						saveErr = &newsletter.Error{Status: http.StatusBadRequest, Message: err.Error()}
						return saveErr
					}
				}
				return nil
			})
			if txErr != nil {
				return writeNewsletterError(re, txErr)
			}

			updated, err := re.App.FindRecordById("newsletter_issues", rec.Id)
			if err != nil {
				return err
			}
			payload, err := buildAdminIssuePayload(re.App, updated)
			if err != nil {
				return err
			}
			return re.JSON(http.StatusOK, payload)
		})

		g.POST("/issues/{id}/media", func(re *core.RequestEvent) error {
			rec, err := findIssueByIDOrSlug(re.App, re.Request.PathValue("id"))
			if err != nil {
				return re.JSON(http.StatusNotFound, map[string]string{"error": "Newsletter issue not found."})
			}

			if err := re.Request.ParseMultipartForm(maxMediaUploadBytes + (512 << 10)); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid multipart upload."})
			}
			file, header, err := re.Request.FormFile("file")
			if err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Upload must include a 'file' field."})
			}
			defer file.Close()

			data, err := io.ReadAll(io.LimitReader(file, maxMediaUploadBytes+1))
			if err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Failed to read uploaded file."})
			}
			if len(data) == 0 {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Uploaded file is empty."})
			}
			if len(data) > maxMediaUploadBytes {
				return re.JSON(http.StatusRequestEntityTooLarge, map[string]string{"error": "Image must be 5 MiB or smaller."})
			}

			detectedType := http.DetectContentType(data)
			ext, ok := allowedUploadContentTypes[detectedType]
			if !ok {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Only PNG, JPEG, GIF, and WebP images are allowed.",
				})
			}

			safeBase := sanitizeUploadName(header.Filename, ext)
			pbFile, err := filesystem.NewFileFromBytes(data, safeBase)
			if err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Failed to process image file."})
			}

			existingMedia := rec.GetStringSlice("media")
			if len(existingMedia) >= 20 {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Maximum of 20 media files per issue reached."})
			}

			rec.Set("media+", pbFile)
			if err := re.App.Save(rec); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			}

			afterMedia := rec.GetStringSlice("media")
			var uploadedName string
			for _, name := range afterMedia {
				if !slices.Contains(existingMedia, name) {
					uploadedName = name
					break
				}
			}
			if uploadedName == "" && len(afterMedia) > 0 {
				uploadedName = afterMedia[len(afterMedia)-1]
			}

			payload, err := buildAdminIssuePayload(re.App, rec)
			if err != nil {
				return err
			}
			return re.JSON(http.StatusCreated, map[string]any{
				"ok":       true,
				"filename": uploadedName,
				"url":      fmt.Sprintf("/api/files/newsletter_issues/%s/%s", rec.Id, url.PathEscape(uploadedName)),
				"emailUrl": fmt.Sprintf("/api/media/email/newsletter_issues/%s/%s", rec.Id, url.PathEscape(uploadedName)),
				"issue":    payload,
			})
		})

		g.DELETE("/issues/{id}/media/{filename}", func(re *core.RequestEvent) error {
			rec, err := findIssueByIDOrSlug(re.App, re.Request.PathValue("id"))
			if err != nil {
				return re.JSON(http.StatusNotFound, map[string]string{"error": "Newsletter issue not found."})
			}
			filename := strings.TrimSpace(re.Request.PathValue("filename"))
			if !isSafeMediaFilename(filename) {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid filename."})
			}

			var deleteErr error
			txErr := re.App.RunInTransaction(func(txApp core.App) error {
				txRec, err := txApp.FindRecordById("newsletter_issues", rec.Id)
				if err != nil {
					deleteErr = &newsletter.Error{Status: http.StatusNotFound, Message: "Newsletter issue not found."}
					return deleteErr
				}
				mediaFiles := txRec.GetStringSlice("media")
				if !slices.Contains(mediaFiles, filename) {
					deleteErr = &newsletter.Error{Status: http.StatusNotFound, Message: "Media file not found on this issue."}
					return deleteErr
				}
				detail, err := catalog.BuildIssueDetail(txApp, txRec)
				if err != nil {
					return err
				}
				for _, b := range detail.Document.Blocks {
					if b.Type == "image" && strings.TrimSpace(b.MediaFile) == filename {
						deleteErr = &newsletter.Error{Status: http.StatusConflict, Message: "This image is used by an image block. Remove or replace that block first."}
						return deleteErr
					}
				}
				txRec.Set("media-", filename)
				if err := txApp.Save(txRec); err != nil {
					deleteErr = &newsletter.Error{Status: http.StatusBadRequest, Message: err.Error()}
					return deleteErr
				}
				return nil
			})
			if txErr != nil {
				if deleteErr != nil {
					return writeNewsletterError(re, deleteErr)
				}
				return writeNewsletterError(re, txErr)
			}

			updated, err := re.App.FindRecordById("newsletter_issues", rec.Id)
			if err != nil {
				return err
			}
			payload, err := buildAdminIssuePayload(re.App, updated)
			if err != nil {
				return err
			}
			return re.JSON(http.StatusOK, map[string]any{
				"ok":    true,
				"issue": payload,
			})
		})

		g.POST("/issues/{id}/preview", func(re *core.RequestEvent) error {
			rec, err := findIssueByIDOrSlug(re.App, re.Request.PathValue("id"))
			if err != nil {
				return re.JSON(http.StatusNotFound, map[string]string{"error": "Newsletter issue not found."})
			}

			issue, err := catalog.BuildIssueDetail(re.App, rec)
			if err != nil {
				return err
			}

			var overrides adminIssuePatchRequest
			if re.Request.ContentLength > 0 {
				if err := re.BindBody(&overrides); err != nil {
					return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid preview body."})
				}
			}

			// Apply optional unsaved draft overrides without writing to SQLite.
			if overrides.Title != nil {
				issue.Title = strings.TrimSpace(*overrides.Title)
			}
			if overrides.IssueNumber != nil && *overrides.IssueNumber > 0 {
				issue.IssueNumber = *overrides.IssueNumber
			}
			if overrides.Slug != nil && strings.TrimSpace(*overrides.Slug) != "" {
				issue.Slug = strings.TrimSpace(strings.ToLower(*overrides.Slug))
			}
			if overrides.Summary != nil {
				issue.Summary = strings.TrimSpace(*overrides.Summary)
			}
			if overrides.Intro != nil {
				issue.Intro = *overrides.Intro
			}
			if overrides.EmailSubject != nil {
				issue.EmailSubject = strings.TrimSpace(*overrides.EmailSubject)
			}
			if overrides.PublishedAt != nil {
				issue.PublishedAt = strings.TrimSpace(*overrides.PublishedAt)
			}
			if overrides.IsSample != nil {
				issue.IsSample = *overrides.IsSample
			}
			if overrides.Document != nil {
				issue.Document = *overrides.Document
			}
			if overrides.Events != nil {
				previewEvents := make([]catalog.IssueEvent, 0, len(*overrides.Events))
				for idx, in := range *overrides.Events {
					ie := catalog.IssueEvent{
						ID:            in.ID,
						Title:         strings.TrimSpace(in.Title),
						URL:           strings.TrimSpace(in.URL),
						WhenLabel:     strings.TrimSpace(in.WhenLabel),
						LocationLabel: strings.TrimSpace(in.LocationLabel),
						Scope:         normalizeEventScope(in.Scope),
						Organizer:     strings.TrimSpace(in.Organizer),
						Note:          strings.TrimSpace(in.Note),
						OpenAjangURL:  strings.TrimSpace(in.OpenAjangURL),
						IcsURL:        strings.TrimSpace(in.IcsURL),
						Sort:          idx,
					}
					if strings.TrimSpace(in.EventID) != "" {
						if evRec, err := re.App.FindRecordById("events", strings.TrimSpace(in.EventID)); err == nil && evRec != nil {
							fillEventFromRecord(&ie, evRec)
						}
					}
					previewEvents = append(previewEvents, ie)
				}
				issue.Events = previewEvents
			}
			if overrides.FeaturedProjectIDs != nil {
				previewProjs := make([]catalog.FeaturedProject, 0, len(*overrides.FeaturedProjectIDs))
				for idx, pid := range *overrides.FeaturedProjectIDs {
					if pRec, err := re.App.FindRecordById("featured_projects", strings.TrimSpace(pid)); err == nil && pRec != nil {
						previewProjs = append(previewProjs, catalog.FeaturedProject{
							ID:            pRec.Id,
							Name:          pRec.GetString("name"),
							URL:           pRec.GetString("url"),
							RepoURL:       pRec.GetString("repo_url"),
							Builder:       pRec.GetString("builder"),
							Summary:       pRec.GetString("summary"),
							ScreenshotURL: catalog.RecordFileURL("featured_projects", pRec, "screenshot"),
							IsSample:      pRec.GetBool("is_sample"),
							Sort:          idx,
						})
					}
				}
				issue.FeaturedProjects = previewProjs
			}

			// Create a transient status view if caller overrode status.
			previewRecord := rec
			if overrides.Status != nil {
				col, _ := re.App.FindCollectionByNameOrId("newsletter_issues")
				if col != nil {
					clone := core.NewRecord(col)
					clone.Set("status", strings.TrimSpace(*overrides.Status))
					clone.Set("send_state", rec.GetString("send_state"))
					clone.Set("sent_at", rec.GetString("sent_at"))
					clone.Set("resend_broadcast_id", rec.GetString("resend_broadcast_id"))
					previewRecord = clone
				}
			}

			cfg := siteconfig.Load(re.App)
			rendered, err := svc.PreviewIssueDetail(re.Request.Context(), cfg, issue, previewRecord)
			if err != nil {
				return writeNewsletterError(re, err)
			}

			return re.JSON(http.StatusOK, map[string]any{
				"web": map[string]any{
					"issueNumber":      issue.IssueNumber,
					"slug":             issue.Slug,
					"title":            issue.Title,
					"summary":          issue.Summary,
					"publishedAt":      issue.PublishedAt,
					"isSample":         issue.IsSample,
					"document":         issue.Document,
					"mediaUrls":        issue.MediaURLs,
					"events":           issue.Events,
					"featuredProjects": issue.FeaturedProjects,
				},
				"subject":   rendered.Subject,
				"html":      rendered.HTML,
				"text":      rendered.Text,
				"htmlBytes": rendered.HTMLBytes,
				"preflight": rendered.Preflight,
			})
		})

		g.POST("/issues/{id}/test-email", func(re *core.RequestEvent) error {
			rec, err := findIssueByIDOrSlug(re.App, re.Request.PathValue("id"))
			if err != nil {
				return re.JSON(http.StatusNotFound, map[string]string{"error": "Newsletter issue not found."})
			}
			var body struct {
				To string `json:"to"`
			}
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
			}
			res, err := svc.SendTestIssue(re.Request.Context(), re.App, rec.GetString("slug"), body.To)
			if err != nil {
				return writeNewsletterError(re, err)
			}
			return re.JSON(http.StatusOK, res)
		})

		g.POST("/issues/{id}/send", func(re *core.RequestEvent) error {
			rec, err := findIssueByIDOrSlug(re.App, re.Request.PathValue("id"))
			if err != nil {
				return re.JSON(http.StatusNotFound, map[string]string{"error": "Newsletter issue not found."})
			}

			var body struct {
				ConfirmSlug string `json:"confirmSlug"`
				ConfirmText string `json:"confirmText"`
				ScheduledAt string `json:"scheduledAt"`
			}
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
			}

			slug := rec.GetString("slug")
			issueNum := rec.GetInt("issue_number")
			expectedText := fmt.Sprintf("SEND #%02d", issueNum)
			expectedTextShort := fmt.Sprintf("SEND #%d", issueNum)
			confirmSlug := strings.TrimSpace(body.ConfirmSlug)
			confirmText := strings.TrimSpace(body.ConfirmText)
			confirmed := (confirmSlug != "" && confirmSlug == slug) ||
				(confirmText != "" && (strings.EqualFold(confirmText, expectedText) || strings.EqualFold(confirmText, expectedTextShort) || confirmText == slug))
			if !confirmed {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": fmt.Sprintf("Confirmation required. Type %q or %q.", slug, expectedText),
				})
			}

			res, err := svc.BroadcastIssueWithOptions(re.Request.Context(), re.App, slug, newsletter.BroadcastOptions{
				ScheduledAt: body.ScheduledAt,
			})
			if err != nil {
				return writeNewsletterError(re, err)
			}
			return re.JSON(http.StatusOK, res)
		})

		g.POST("/issues/{id}/reconcile", func(re *core.RequestEvent) error {
			rec, err := findIssueByIDOrSlug(re.App, re.Request.PathValue("id"))
			if err != nil {
				return re.JSON(http.StatusNotFound, map[string]string{"error": "Newsletter issue not found."})
			}
			res, err := svc.ReconcileBroadcast(re.Request.Context(), re.App, rec)
			if err != nil {
				return writeNewsletterError(re, err)
			}
			return re.JSON(http.StatusOK, res)
		})

		// Submissions triage & editor-curated saved links
		g.GET("/submissions", func(re *core.RequestEvent) error {
			kindFilter := strings.TrimSpace(re.Request.URL.Query().Get("kind"))
			statusFilter := strings.TrimSpace(re.Request.URL.Query().Get("status"))
			sourceFilter := strings.TrimSpace(strings.ToLower(re.Request.URL.Query().Get("source")))

			var clauses []string
			params := dbx.Params{}
			if kindFilter != "" && kindFilter != "all" {
				clauses = append(clauses, "kind = {:kind}")
				params["kind"] = kindFilter
			}
			if statusFilter != "" && statusFilter != "all" {
				clauses = append(clauses, "status = {:status}")
				params["status"] = statusFilter
			}
			switch sourceFilter {
			case "", "all":
			case "community":
				clauses = append(clauses, "(source = 'community' || source = '')")
			case "editor":
				clauses = append(clauses, "source = 'editor'")
			default:
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid source filter."})
			}

			filter := "id != ''"
			if len(clauses) > 0 {
				filter = strings.Join(clauses, " && ")
			}

			records, err := re.App.FindRecordsByFilter("submissions", filter, "-created", 200, 0, params)
			if err != nil {
				return re.InternalServerError("failed to load submissions", err)
			}
			items := make([]map[string]any, 0, len(records))
			for _, r := range records {
				items = append(items, submissionToJSON(r))
			}
			return re.JSON(http.StatusOK, map[string]any{
				"items": items,
			})
		})

		g.POST("/submissions", func(re *core.RequestEvent) error {
			var body struct {
				Kind          string `json:"kind"`
				URL           string `json:"url"`
				Title         string `json:"title"`
				Description   string `json:"description"`
				WhenLabel     string `json:"whenLabel"`
				LocationLabel string `json:"locationLabel"`
			}
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
			}

			kind := strings.TrimSpace(strings.ToLower(body.Kind))
			if kind == "" {
				kind = "link"
			}
			if kind != "link" && kind != "project" && kind != "event" && kind != "idea" {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Kind must be link, project, event, or idea.",
				})
			}

			rawURL := strings.TrimSpace(body.URL)
			if kind != "idea" || rawURL != "" {
				if err := newsletter.ValidateHTTPURL(rawURL); err != nil {
					return re.JSON(http.StatusBadRequest, map[string]string{
						"error": "Enter a valid http:// or https:// URL.",
					})
				}
			}

			title := strings.TrimSpace(body.Title)
			if title == "" && rawURL != "" {
				if parsed, err := url.Parse(rawURL); err == nil && parsed.Host != "" {
					host := strings.TrimPrefix(parsed.Host, "www.")
					pathPart := strings.TrimSuffix(parsed.Path, "/")
					if pathPart != "" && pathPart != "/" && len(host+pathPart) <= 90 {
						title = host + pathPart
					} else {
						title = host
					}
				} else {
					title = rawURL
				}
			}
			if utf8.RuneCountInString(title) == 0 {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Provide a title or a URL.",
				})
			}
			if utf8.RuneCountInString(title) > 160 {
				runes := []rune(title)
				title = string(runes[:160])
			}

			desc := strings.TrimSpace(body.Description)
			if utf8.RuneCountInString(desc) > 2000 {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Note must be 2000 characters or fewer.",
				})
			}

			when := strings.TrimSpace(body.WhenLabel)
			if utf8.RuneCountInString(when) > 120 {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Date and time must be 120 characters or fewer.",
				})
			}

			loc := strings.TrimSpace(body.LocationLabel)
			if utf8.RuneCountInString(loc) > 120 {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Location must be 120 characters or fewer.",
				})
			}

			col, err := re.App.FindCollectionByNameOrId("submissions")
			if err != nil {
				return err
			}
			rec := core.NewRecord(col)
			rec.Set("kind", kind)
			rec.Set("source", "editor")
			rec.Set("title", title)
			rec.Set("url", rawURL)
			rec.Set("description", desc)
			rec.Set("when_label", when)
			rec.Set("location_label", loc)
			rec.Set("status", "new")
			rec.Set("notified", false)

			if err := re.App.Save(rec); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			}

			return re.JSON(http.StatusCreated, submissionToJSON(rec))
		})

		g.PATCH("/submissions/{id}", func(re *core.RequestEvent) error {
			sub, err := re.App.FindRecordById("submissions", strings.TrimSpace(re.Request.PathValue("id")))
			if err != nil {
				return re.JSON(http.StatusNotFound, map[string]string{"error": "Submission not found."})
			}

			var body struct {
				Status        *string `json:"status"`
				Title         *string `json:"title"`
				Description   *string `json:"description"`
				WhenLabel     *string `json:"whenLabel"`
				LocationLabel *string `json:"locationLabel"`
			}
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
			}

			isEditor := strings.TrimSpace(sub.GetString("source")) == "editor"

			if body.Status != nil {
				st := strings.TrimSpace(*body.Status)
				if st != "new" && st != "reviewed" && st != "featured" && st != "archived" {
					return re.JSON(http.StatusBadRequest, map[string]string{
						"error": "Status must be new, reviewed, featured, or archived.",
					})
				}
				sub.Set("status", st)
			}
			if body.Title != nil {
				title := strings.TrimSpace(*body.Title)
				minTitle := 3
				if isEditor {
					minTitle = 1
				}
				if n := utf8.RuneCountInString(title); n < minTitle || n > 160 {
					return re.JSON(http.StatusBadRequest, map[string]string{
						"error": fmt.Sprintf("Title must be between %d and 160 characters.", minTitle),
					})
				}
				sub.Set("title", title)
			}
			if body.Description != nil {
				desc := strings.TrimSpace(*body.Description)
				minDesc := 10
				if isEditor {
					minDesc = 0
				}
				if n := utf8.RuneCountInString(desc); n < minDesc || n > 2000 {
					return re.JSON(http.StatusBadRequest, map[string]string{
						"error": fmt.Sprintf("Description must be between %d and 2000 characters.", minDesc),
					})
				}
				sub.Set("description", desc)
			}
			if body.WhenLabel != nil {
				when := strings.TrimSpace(*body.WhenLabel)
				if utf8.RuneCountInString(when) > 120 {
					return re.JSON(http.StatusBadRequest, map[string]string{
						"error": "Date and time must be 120 characters or fewer.",
					})
				}
				sub.Set("when_label", when)
			}
			if body.LocationLabel != nil {
				loc := strings.TrimSpace(*body.LocationLabel)
				if utf8.RuneCountInString(loc) > 120 {
					return re.JSON(http.StatusBadRequest, map[string]string{
						"error": "Location must be 120 characters or fewer.",
					})
				}
				sub.Set("location_label", loc)
			}

			if err := re.App.Save(sub); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			}

			return re.JSON(http.StatusOK, submissionToJSON(sub))
		})

		g.GET("/subscribers", func(re *core.RequestEvent) error {
			statusFilter := strings.TrimSpace(strings.ToLower(re.Request.URL.Query().Get("status")))
			if statusFilter == "" {
				statusFilter = "all"
			}
			searchQuery := strings.TrimSpace(strings.ToLower(re.Request.URL.Query().Get("q")))

			records, err := re.App.FindRecordsByFilter("subscribers", "id != ''", "-updated,-created", 0, 0)
			if err != nil {
				return re.InternalServerError("failed to load subscribers", err)
			}

			counts := map[string]int{
				"active":          0,
				"pending_confirm": 0,
				"pending_sync":    0,
				"sync_failed":     0,
				"unsubscribed":    0,
				"total":           len(records),
			}
			matched := make([]map[string]any, 0)
			totalMatched := 0

			for _, r := range records {
				st := r.GetString("status")
				if _, ok := counts[st]; ok {
					counts[st]++
				}

				switch statusFilter {
				case "all":
				case "attention":
					if st != "pending_sync" && st != "sync_failed" {
						continue
					}
				case "active", "pending_confirm", "pending_sync", "sync_failed", "unsubscribed":
					if st != statusFilter {
						continue
					}
				default:
					return re.JSON(http.StatusBadRequest, map[string]string{
						"error": "Invalid status filter.",
					})
				}

				emailAddr := r.GetString("email")
				if searchQuery != "" && !strings.Contains(strings.ToLower(emailAddr), searchQuery) {
					continue
				}

				totalMatched++
				if len(matched) < 200 {
					matched = append(matched, map[string]any{
						"id":            r.Id,
						"email":         emailAddr,
						"status":        st,
						"source":        r.GetString("source"),
						"syncAttempts":  r.GetInt("sync_attempts"),
						"nextSyncAt":    r.GetString("next_sync_at"),
						"lastSyncError": r.GetString("last_sync_error"),
						"confirmedAt":   r.GetString("confirmed_at"),
						"createdAt":     r.GetDateTime("created").Time().UTC().Format(time.RFC3339),
					})
				}
			}

			return re.JSON(http.StatusOK, map[string]any{
				"items":  matched,
				"total":  totalMatched,
				"counts": counts,
			})
		})

		g.POST("/submissions/{id}/promote", func(re *core.RequestEvent) error {
			var body struct {
				Target           string `json:"target"`
				IssueID          string `json:"issueId"`
				IssueSlug        string `json:"issueSlug"`
				CreateDraftEvent bool   `json:"createDraftEvent"`
			}
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
			}
			issueRef := strings.TrimSpace(body.IssueID)
			if issueRef == "" {
				issueRef = strings.TrimSpace(body.IssueSlug)
			}
			if issueRef == "" {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Choose a target issue."})
			}
			res, err := svc.PromoteSubmission(re.App, re.Request.PathValue("id"), body.Target, issueRef, body.CreateDraftEvent)
			if err != nil {
				return writeNewsletterError(re, err)
			}
			return re.JSON(http.StatusOK, res)
		})

		// Subscriber sync health endpoints are dispatched via /{seg1}/{seg2} above.

		// Settings singleton
		g.GET("/settings", func(re *core.RequestEvent) error {
			cfg := siteconfig.Load(re.App)
			return re.JSON(http.StatusOK, adminSettingsPayload{
				CadenceAdjective: cfg.CadenceAdjective,
				ScheduleSentence: cfg.ScheduleSentence,
				SenderLocation:   cfg.SenderLocation,
				ReplyToEmail:     cfg.ReplyToEmail,
				NoticeVersion:    cfg.NoticeVersion,
			})
		})

		g.PATCH("/settings", func(re *core.RequestEvent) error {
			var body adminSettingsPayload
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
			}

			cadence := strings.TrimSpace(body.CadenceAdjective)
			schedule := strings.TrimSpace(body.ScheduleSentence)
			location := strings.TrimSpace(body.SenderLocation)
			replyTo := strings.TrimSpace(body.ReplyToEmail)
			notice := strings.TrimSpace(body.NoticeVersion)

			if cadence == "" || len(cadence) > 40 {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Cadence adjective must be 1 to 40 characters."})
			}
			if schedule == "" || len(schedule) > 180 {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Schedule sentence must be 1 to 180 characters."})
			}
			if len(location) > 120 {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Sender location must be 120 characters or fewer."})
			}
			if replyTo != "" {
				normalized, err := newsletter.ValidateEmail(replyTo)
				if err != nil {
					return re.JSON(http.StatusBadRequest, map[string]string{"error": "Reply-to email must be a valid email address."})
				}
				replyTo = normalized
			}
			if notice == "" || len(notice) > 32 {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Notice version must be 1 to 32 characters."})
			}

			var rec *core.Record
			records, err := re.App.FindRecordsByFilter("site_settings", "id != ''", "", 1, 0)
			if err != nil {
				return err
			}
			if len(records) > 0 {
				rec = records[0]
			} else {
				col, err := re.App.FindCollectionByNameOrId("site_settings")
				if err != nil {
					return err
				}
				rec = core.NewRecord(col)
			}

			rec.Set("cadence_adjective", cadence)
			rec.Set("schedule_sentence", schedule)
			rec.Set("sender_location", location)
			rec.Set("reply_to_email", replyTo)
			rec.Set("notice_version", notice)

			if err := re.App.Save(rec); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			}

			cfg := siteconfig.Load(re.App)
			return re.JSON(http.StatusOK, adminSettingsPayload{
				CadenceAdjective: cfg.CadenceAdjective,
				ScheduleSentence: cfg.ScheduleSentence,
				SenderLocation:   cfg.SenderLocation,
				ReplyToEmail:     cfg.ReplyToEmail,
				NoticeVersion:    cfg.NoticeVersion,
			})
		})

		// SSRF-guarded OpenAjang importer
		g.POST("/import-openajang", func(re *core.RequestEvent) error {
			var body struct {
				URL string `json:"url"`
			}
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body."})
			}

			result, err := resolver.Resolve(re.Request.Context(), body.URL)
			if err != nil {
				status, msg := safeOpenAjangError(err)
				return re.JSON(status, map[string]string{"error": msg})
			}
			return re.JSON(http.StatusOK, result)
		})

		return se.Next()
	})
}

func submissionToJSON(r *core.Record) map[string]any {
	source := strings.TrimSpace(r.GetString("source"))
	if source == "" {
		source = "community"
	}
	return map[string]any{
		"id":             r.Id,
		"kind":           r.GetString("kind"),
		"source":         source,
		"title":          r.GetString("title"),
		"url":            r.GetString("url"),
		"locationLabel":  r.GetString("location_label"),
		"whenLabel":      r.GetString("when_label"),
		"description":    r.GetString("description"),
		"submitterName":  r.GetString("submitter_name"),
		"submitterEmail": r.GetString("submitter_email"),
		"status":         r.GetString("status"),
		"promotedRef":    r.GetString("promoted_ref"),
		"createdAt":      r.GetDateTime("created").Time().UTC().Format(time.RFC3339),
	}
}

func safeOpenAjangError(err error) (int, string) {
	switch {
	case errors.Is(err, openajang.ErrBlockedAddress):
		return http.StatusBadRequest, "This address is blocked. Use a public https:// URL."
	case errors.Is(err, openajang.ErrInvalidURL):
		return http.StatusBadRequest, "Enter a valid public https:// event, JSON, or Atom feed URL without credentials."
	case errors.Is(err, openajang.ErrAmbiguousDiscovery):
		return http.StatusUnprocessableEntity, "This page advertises more than one OpenAjang event document. Paste a direct event.openajang.json URL instead."
	case errors.Is(err, openajang.ErrNoOpenAjangFound):
		return http.StatusUnprocessableEntity, "No OpenAjang event document or Atom feed link was found on that page."
	case errors.Is(err, openajang.ErrInvalidDocument):
		return http.StatusUnprocessableEntity, "The remote URL did not return a valid OpenAjang 0.1 event document or Atom 1.0 feed."
	default:
		return http.StatusBadGateway, "Could not fetch the remote URL."
	}
}

func findIssueByIDOrSlug(app core.App, idOrSlug string) (*core.Record, error) {
	trimmed := strings.TrimSpace(idOrSlug)
	if trimmed == "" {
		return nil, errors.New("missing issue identifier")
	}
	if rec, err := app.FindRecordById("newsletter_issues", trimmed); err == nil && rec != nil {
		return rec, nil
	}
	return app.FindFirstRecordByData("newsletter_issues", "slug", trimmed)
}

func nextIssueNumber(app core.App) int {
	records, err := app.FindRecordsByFilter("newsletter_issues", "id != ''", "-issue_number", 1, 0)
	if err != nil || len(records) == 0 {
		return 1
	}
	return records[0].GetInt("issue_number") + 1
}

func suggestUniqueIssueSlug(app core.App, issueNum int) string {
	base := fmt.Sprintf("issue-%02d", issueNum)
	candidate := base
	for suffix := 2; suffix < 100; suffix++ {
		if _, err := app.FindFirstRecordByData("newsletter_issues", "slug", candidate); err != nil {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", base, suffix)
	}
	return fmt.Sprintf("%s-%d", base, time.Now().Unix())
}

func loadAdminIssueList(app core.App) ([]adminIssueListItem, error) {
	records, err := app.FindRecordsByFilter("newsletter_issues", "id != ''", "-issue_number,-created", 0, 0)
	if err != nil {
		return nil, err
	}
	items := make([]adminIssueListItem, 0, len(records))
	for _, r := range records {
		sendState := strings.TrimSpace(r.GetString("send_state"))
		if sendState == "" {
			if r.GetString("sent_at") != "" {
				sendState = "sent"
			} else if r.GetString("resend_broadcast_id") != "" {
				sendState = "needs_reconciliation"
			} else {
				sendState = "unsent"
			}
		}

		picks, _ := app.FindRecordsByFilter("issue_picks", "issue = {:issue}", "", 0, 0, dbx.Params{"issue": r.Id})
		events, _ := app.FindRecordsByFilter("issue_events", "issue = {:issue}", "", 0, 0, dbx.Params{"issue": r.Id})

		blocksCount := 0
		if doc, ok := issuedoc.ParseDocument(r.Get("blocks")); ok {
			blocksCount = len(doc.Blocks)
		}

		items = append(items, adminIssueListItem{
			ID:                r.Id,
			Slug:              r.GetString("slug"),
			IssueNumber:       r.GetInt("issue_number"),
			Title:             r.GetString("title"),
			Summary:           r.GetString("summary"),
			Status:            r.GetString("status"),
			SendState:         sendState,
			PublishedAt:       r.GetString("published_at"),
			ScheduledFor:      r.GetString("scheduled_for"),
			SentAt:            r.GetString("sent_at"),
			ResendBroadcastID: r.GetString("resend_broadcast_id"),
			IsSample:          r.GetBool("is_sample"),
			PicksCount:        len(picks),
			EventsCount:       len(events),
			ProjectsCount:     len(r.GetStringSlice("featured_projects")),
			BlocksCount:       blocksCount,
			MediaCount:        len(r.GetStringSlice("media")),
			UpdatedAt:         r.GetDateTime("updated").Time().UTC().Format(time.RFC3339),
		})
	}
	return items, nil
}

func buildAdminIssuePayload(app core.App, rec *core.Record) (adminIssuePayload, error) {
	detail, err := catalog.BuildIssueDetail(app, rec)
	if err != nil {
		return adminIssuePayload{}, err
	}

	usedMedia := make(map[string]bool)
	for _, b := range detail.Document.Blocks {
		if b.Type == "image" && strings.TrimSpace(b.MediaFile) != "" {
			usedMedia[strings.TrimSpace(b.MediaFile)] = true
		}
	}

	mediaFiles := rec.GetStringSlice("media")
	mediaItems := make([]adminMediaItem, 0, len(mediaFiles))
	mediaURLs := make(map[string]string, len(mediaFiles))
	for _, mf := range mediaFiles {
		fileURL := fmt.Sprintf("/api/files/newsletter_issues/%s/%s", rec.Id, url.PathEscape(mf))
		emailURL := fmt.Sprintf("/api/media/email/newsletter_issues/%s/%s", rec.Id, url.PathEscape(mf))
		mediaItems = append(mediaItems, adminMediaItem{
			Filename: mf,
			URL:      fileURL,
			EmailURL: emailURL,
			InUse:    usedMedia[mf],
		})
		mediaURLs[mf] = fileURL
	}

	evRecords, err := app.FindRecordsByFilter("issue_events", "issue = {:issue}", "sort,created", 0, 0, dbx.Params{"issue": rec.Id})
	if err != nil {
		return adminIssuePayload{}, err
	}
	events := make([]adminIssueEventItem, 0, len(evRecords))
	for idx, r := range evRecords {
		item := adminIssueEventItem{
			adminIssueEventInput: adminIssueEventInput{
				ID:            r.Id,
				EventID:       strings.TrimSpace(r.GetString("event")),
				Title:         strings.TrimSpace(r.GetString("title")),
				URL:           strings.TrimSpace(r.GetString("url")),
				WhenLabel:     strings.TrimSpace(r.GetString("when_label")),
				LocationLabel: strings.TrimSpace(r.GetString("location_label")),
				Scope:         normalizeEventScope(r.GetString("scope")),
				Organizer:     strings.TrimSpace(r.GetString("organizer")),
				Note:          r.GetString("note"),
				OpenAjangURL:  strings.TrimSpace(r.GetString("openajang_url")),
				IcsURL:        strings.TrimSpace(r.GetString("ics_url")),
			},
			Sort: idx,
		}
		if idx < len(detail.Events) {
			de := detail.Events[idx]
			item.LocalEventSlug = de.LocalEventSlug
			item.PosterURL = de.PosterURL
			item.LocalEventOpenAjangURL = de.LocalEventOpenAjangURL
			item.LocalEventIcsURL = de.LocalEventIcsURL
		}
		events = append(events, item)
	}

	allEventRecs, _ := app.FindRecordsByFilter("events", "published = true", "-starts_at", 100, 0)
	eventOptions := make([]adminEventOption, 0, len(allEventRecs))
	for _, er := range allEventRecs {
		loc := er.GetString("venue_locality")
		if er.GetString("location_type") == "virtual" {
			loc = "Online"
		} else if loc == "" {
			loc = er.GetString("venue_name")
		}
		eventOptions = append(eventOptions, adminEventOption{
			ID:            er.Id,
			Slug:          er.GetString("slug"),
			Title:         er.GetString("title"),
			WhenLabel:     timeutil.FormatEventWhenLabel(er.GetString("starts_at"), er.GetString("time_zone")),
			LocationLabel: loc,
			Organizer:     er.GetString("organizer_name"),
			Published:     er.GetBool("published"),
		})
	}

	allProjRecs, _ := app.FindRecordsByFilter("featured_projects", "id != ''", "sort,-created", 200, 0)
	projOptions := make([]adminProjectOption, 0, len(allProjRecs))
	for _, pr := range allProjRecs {
		projOptions = append(projOptions, adminProjectOption{
			ID:       pr.Id,
			Name:     pr.GetString("name"),
			URL:      pr.GetString("url"),
			RepoURL:  pr.GetString("repo_url"),
			Builder:  pr.GetString("builder"),
			Summary:  pr.GetString("summary"),
			Featured: pr.GetBool("featured"),
			IsSample: pr.GetBool("is_sample"),
		})
	}

	sendState := strings.TrimSpace(rec.GetString("send_state"))
	if sendState == "" {
		if rec.GetString("sent_at") != "" {
			sendState = "sent"
		} else if rec.GetString("resend_broadcast_id") != "" {
			sendState = "needs_reconciliation"
		} else {
			sendState = "unsent"
		}
	}

	return adminIssuePayload{
		ID:                 rec.Id,
		Slug:               rec.GetString("slug"),
		IssueNumber:        rec.GetInt("issue_number"),
		Title:              rec.GetString("title"),
		Summary:            rec.GetString("summary"),
		Intro:              rec.GetString("intro"),
		EmailSubject:       rec.GetString("email_subject"),
		Status:             rec.GetString("status"),
		SendState:          sendState,
		PublishedAt:        rec.GetString("published_at"),
		ScheduledFor:       rec.GetString("scheduled_for"),
		SentAt:             rec.GetString("sent_at"),
		ResendBroadcastID:  rec.GetString("resend_broadcast_id"),
		IsSample:           rec.GetBool("is_sample"),
		Document:           detail.Document,
		Media:              mediaItems,
		MediaURLs:          mediaURLs,
		Events:             events,
		FeaturedProjectIDs: rec.GetStringSlice("featured_projects"),
		FeaturedProjects:   detail.FeaturedProjects,
		AvailableEvents:    eventOptions,
		AvailableProjects:  projOptions,
		UpdatedAt:          rec.GetDateTime("updated").Time().UTC().Format(time.RFC3339),
	}, nil
}

func normalizeEventScope(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "davao":
		return "davao"
	case "online":
		return "online"
	default:
		return "ph"
	}
}

func fillEventFromRecord(ie *catalog.IssueEvent, linked *core.Record) {
	linkedSlug := strings.TrimSpace(linked.GetString("slug"))
	if linked.GetBool("published") && linkedSlug != "" {
		ie.LocalEventSlug = linkedSlug
		eventPagePath := "/events/" + url.PathEscape(linkedSlug) + "/"
		ie.LocalEventOpenAjangURL = eventPagePath + "event.openajang.json"
		ie.LocalEventIcsURL = eventPagePath + "event.ics"
		if ie.URL == "" {
			ie.URL = eventPagePath
		}
		if linked.GetString("cover_image") != "" {
			ie.PosterURL = catalog.RecordFileURL("events", linked, "cover_image")
		}
	}
	if ie.Title == "" {
		ie.Title = linked.GetString("title")
	}
	if ie.Organizer == "" {
		ie.Organizer = strings.TrimSpace(linked.GetString("organizer_name"))
	}
	if ie.LocationLabel == "" {
		if linked.GetString("location_type") == "virtual" {
			ie.LocationLabel = "Online"
		} else if l := strings.TrimSpace(linked.GetString("venue_locality")); l != "" {
			ie.LocationLabel = l
		} else {
			ie.LocationLabel = strings.TrimSpace(linked.GetString("venue_name"))
		}
	}
	if ie.WhenLabel == "" {
		ie.WhenLabel = timeutil.FormatEventWhenLabel(linked.GetString("starts_at"), linked.GetString("time_zone"))
	}
}

func syncIssueEvents(txApp core.App, issueID string, inputs []adminIssueEventInput) error {
	existingRecs, err := txApp.FindRecordsByFilter("issue_events", "issue = {:issue}", "", 0, 0, dbx.Params{"issue": issueID})
	if err != nil {
		return err
	}
	existingByID := make(map[string]*core.Record, len(existingRecs))
	for _, r := range existingRecs {
		existingByID[r.Id] = r
	}

	col, err := txApp.FindCollectionByNameOrId("issue_events")
	if err != nil {
		return err
	}

	keptIDs := make(map[string]bool, len(inputs))
	for idx, in := range inputs {
		eventID := strings.TrimSpace(in.EventID)
		if eventID != "" {
			if _, err := txApp.FindRecordById("events", eventID); err != nil {
				return fmt.Errorf("linked event %q not found", eventID)
			}
		}
		if rawURL := strings.TrimSpace(in.URL); rawURL != "" && !strings.HasPrefix(rawURL, "/") && !issuedoc.IsSafeHTTPURL(rawURL) {
			return fmt.Errorf("event URL %q must be a valid http(s) URL", rawURL)
		}
		if oaURL := strings.TrimSpace(in.OpenAjangURL); oaURL != "" && !issuedoc.IsSafeHTTPURL(oaURL) {
			return fmt.Errorf("event openajangUrl %q must be a valid http(s) URL", oaURL)
		}
		if icsURL := strings.TrimSpace(in.IcsURL); icsURL != "" && !issuedoc.IsSafeHTTPURL(icsURL) {
			return fmt.Errorf("event icsUrl %q must be a valid http(s) URL", icsURL)
		}

		var rec *core.Record
		if id := strings.TrimSpace(in.ID); id != "" {
			if found, ok := existingByID[id]; ok {
				rec = found
				keptIDs[id] = true
			}
		}
		if rec == nil {
			rec = core.NewRecord(col)
			rec.Set("issue", issueID)
		}

		rec.Set("event", eventID)
		rec.Set("title", strings.TrimSpace(in.Title))
		rec.Set("url", strings.TrimSpace(in.URL))
		rec.Set("when_label", strings.TrimSpace(in.WhenLabel))
		rec.Set("location_label", strings.TrimSpace(in.LocationLabel))
		rec.Set("scope", normalizeEventScope(in.Scope))
		rec.Set("organizer", strings.TrimSpace(in.Organizer))
		rec.Set("note", strings.TrimSpace(in.Note))
		rec.Set("openajang_url", strings.TrimSpace(in.OpenAjangURL))
		rec.Set("ics_url", strings.TrimSpace(in.IcsURL))
		rec.Set("sort", idx)

		if err := txApp.Save(rec); err != nil {
			return err
		}
	}

	for id, r := range existingByID {
		if !keptIDs[id] {
			if err := txApp.Delete(r); err != nil {
				return err
			}
		}
	}
	return nil
}

var uploadNonSafeRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func sanitizeUploadName(original, fallbackExt string) string {
	base := path.Base(strings.ReplaceAll(original, `\`, "/"))
	ext := strings.ToLower(path.Ext(base))
	stem := strings.TrimSuffix(base, path.Ext(base))
	stem = strings.Trim(uploadNonSafeRe.ReplaceAllString(stem, "-"), "-")
	if stem == "" {
		stem = "image"
	}
	if len(stem) > 48 {
		stem = stem[:48]
	}
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".gif" && ext != ".webp" {
		ext = fallbackExt
	}
	return stem + ext
}
