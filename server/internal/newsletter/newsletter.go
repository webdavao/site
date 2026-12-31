package newsletter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	stdmail "net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nedpals/pbssr/email"
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/mail"
	"github.com/webdavao/site/server/internal/ratelimit"
	"github.com/webdavao/site/server/internal/siteconfig"
)

const (
	defaultRateLimitMax    = 5
	defaultRateLimitWindow = 10 * time.Minute
)

// SenderFactory creates a mail.Sender for the given API key.
type SenderFactory func(apiKey string) mail.Sender

// Error carries an HTTP status code and user-facing message for domain/API failures.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// SubscribeRequest captures the payload for POST /api/subscribe.
type SubscribeRequest struct {
	Email   string `json:"email"`
	Website string `json:"website"`
}

// SubscribeResult is returned by Service.Subscribe.
type SubscribeResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// SubmitRequest captures the payload for POST /api/submit.
type SubmitRequest struct {
	Kind           string `json:"kind"`
	Title          string `json:"title"`
	URL            string `json:"url"`
	LocationLabel  string `json:"locationLabel"`
	WhenLabel      string `json:"whenLabel"`
	Description    string `json:"description"`
	SubmitterName  string `json:"submitterName"`
	SubmitterEmail string `json:"submitterEmail"`
	Website        string `json:"website"`
}

// SubmitResult is returned by Service.Submit.
type SubmitResult struct {
	OK      bool   `json:"ok"`
	ID      string `json:"id,omitempty"`
	Message string `json:"message"`
}

// TestEmailResult is returned by Service.SendTestIssue.
type TestEmailResult struct {
	OK      bool   `json:"ok"`
	EmailID string `json:"emailId"`
	To      string `json:"to"`
}

// BroadcastResult is returned by Service.BroadcastIssue.
type BroadcastResult struct {
	OK          bool   `json:"ok"`
	BroadcastID string `json:"broadcastId"`
	SentAt      string `json:"sentAt"`
}

// ValidateEmail normalizes and validates a plain email address.
func ValidateEmail(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 254 {
		return "", errors.New("invalid email")
	}
	addr, err := stdmail.ParseAddress(trimmed)
	if err != nil || addr.Name != "" || !strings.EqualFold(addr.Address, trimmed) {
		return "", errors.New("invalid email")
	}
	normalized := strings.ToLower(addr.Address)
	local, domain, ok := strings.Cut(normalized, "@")
	if !ok || local == "" || domain == "" || strings.Contains(domain, "..") {
		return "", errors.New("invalid email")
	}
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", errors.New("invalid email")
	}
	return normalized, nil
}

// ValidateHTTPURL validates that raw is an absolute http or https URL of at most 500 bytes.
func ValidateHTTPURL(raw string) error {
	if raw == "" || len(raw) > 500 {
		return fmt.Errorf("invalid url length")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported url scheme")
	}
	if parsed.Host == "" {
		return fmt.Errorf("missing host")
	}
	return nil
}

// Service owns newsletter subscriptions, community submissions, previews, test sends, and broadcasts.
type Service struct {
	renderer  mail.Renderer
	newSender SenderFactory
	limiter   ratelimit.Limiter
}

// NewService constructs a newsletter Service with injected mail ports.
// Passing nil for senderFactory defaults to mail.NewResendClient.
// Call SetLimiter to supply a persistent SQLite limiter in production.
func NewService(renderer mail.Renderer, senderFactory SenderFactory) *Service {
	if senderFactory == nil {
		senderFactory = func(apiKey string) mail.Sender {
			return mail.NewResendClient(apiKey)
		}
	}
	return &Service{
		renderer:  renderer,
		newSender: senderFactory,
		limiter:   ratelimit.NewMemoryLimiter(),
	}
}

// SetLimiter overrides the rate limiter used for subscribe and submit requests.
func (s *Service) SetLimiter(limiter ratelimit.Limiter) {
	if s == nil || limiter == nil {
		return
	}
	s.limiter = limiter
}

func (s *Service) allow(ctx context.Context, prefix, clientIP string) (bool, error) {
	if s == nil || s.limiter == nil {
		return true, nil
	}
	allowed, _, err := s.limiter.Allow(ctx, ratelimit.HashKey(prefix, clientIP), defaultRateLimitMax, defaultRateLimitWindow)
	return allowed, err
}

// Renderer exposes the configured email renderer for startup validation and shutdown.
func (s *Service) Renderer() mail.Renderer {
	if s == nil {
		return nil
	}
	return s.renderer
}

// Subscribe handles a newsletter signup with honeypot, IP rate limiting, Resend sync, and welcome email.
func (s *Service) Subscribe(ctx context.Context, app core.App, clientIP string, req SubscribeRequest) (SubscribeResult, error) {
	// Honeypot: silently succeed without touching the database or Resend.
	if strings.TrimSpace(req.Website) != "" {
		return SubscribeResult{OK: true, Message: "You’re on the list."}, nil
	}

	allowed, err := s.allow(ctx, "sub:ip:", clientIP)
	if err != nil {
		return SubscribeResult{}, err
	}
	if !allowed {
		return SubscribeResult{}, &Error{
			Status:  http.StatusTooManyRequests,
			Message: "Too many attempts. Please wait a few minutes and try again.",
		}
	}

	addr, err := ValidateEmail(req.Email)
	if err != nil {
		return SubscribeResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: "Please enter a valid email address.",
		}
	}

	existing, err := app.FindFirstRecordByFilter("subscribers", "email = {:email}", dbx.Params{"email": addr})
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return SubscribeResult{}, err
		}
		existing = nil
	}

	alreadyActive := existing != nil && existing.GetString("status") == "active"

	record := existing
	if record == nil {
		col, err := app.FindCollectionByNameOrId("subscribers")
		if err != nil {
			return SubscribeResult{}, err
		}
		record = core.NewRecord(col)
		record.Set("email", addr)
		record.Set("source", "web")
		record.Set("status", "pending_sync")
	} else if record.GetString("source") == "" {
		record.Set("source", "web")
	}

	cfg := siteconfig.Load(app)
	if cfg.ResendAPIKey != "" && cfg.ResendAudienceID != "" {
		client := s.newSender(cfg.ResendAPIKey)
		contactID, syncErr := client.AddAudienceContact(ctx, cfg.ResendAudienceID, addr)
		if syncErr != nil {
			app.Logger().Warn("failed to sync subscriber to Resend audience", "email", addr, "error", syncErr)
			if !alreadyActive {
				record.Set("status", "pending_sync")
			}
		} else {
			record.Set("resend_contact_id", contactID)
			record.Set("status", "active")
		}
	} else if !alreadyActive {
		record.Set("status", "pending_sync")
	}

	if err := app.Save(record); err != nil {
		return SubscribeResult{}, err
	}

	if cfg.ResendAPIKey != "" && !alreadyActive && s.renderer != nil {
		s.SendWelcomeBestEffort(ctx, app, cfg, addr)
	}

	return SubscribeResult{OK: true, Message: "You’re on the list."}, nil
}

// Submit handles a community project, event, or idea submission with validation and admin alert email.
func (s *Service) Submit(ctx context.Context, app core.App, clientIP string, req SubmitRequest) (SubmitResult, error) {
	// Honeypot: silently succeed without saving or notifying.
	if strings.TrimSpace(req.Website) != "" {
		return SubmitResult{OK: true, Message: "Thanks for sharing it with us."}, nil
	}

	allowed, err := s.allow(ctx, "submit:ip:", clientIP)
	if err != nil {
		return SubmitResult{}, err
	}
	if !allowed {
		return SubmitResult{}, &Error{
			Status:  http.StatusTooManyRequests,
			Message: "Too many submissions. Please try again in a few minutes.",
		}
	}

	kind := strings.TrimSpace(strings.ToLower(req.Kind))
	if kind != "project" && kind != "event" && kind != "idea" {
		return SubmitResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: "Choose a web project, a tech event, or a workshop or talk idea.",
		}
	}

	title := strings.TrimSpace(req.Title)
	if titleLen := utf8.RuneCountInString(title); titleLen < 3 || titleLen > 160 {
		return SubmitResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: "Use 3 to 160 characters for the name or title.",
		}
	}

	rawURL := strings.TrimSpace(req.URL)
	if kind != "idea" || rawURL != "" {
		if err := ValidateHTTPURL(rawURL); err != nil {
			return SubmitResult{}, &Error{
				Status:  http.StatusBadRequest,
				Message: "Enter a link that starts with https:// or http://.",
			}
		}
	}

	description := strings.TrimSpace(req.Description)
	if descLen := utf8.RuneCountInString(description); descLen < 10 || descLen > 2000 {
		return SubmitResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: "Description must be between 10 and 2000 characters.",
		}
	}

	locationLabel := strings.TrimSpace(req.LocationLabel)
	if utf8.RuneCountInString(locationLabel) > 120 {
		return SubmitResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: "Location must be 120 characters or fewer.",
		}
	}

	whenLabel := strings.TrimSpace(req.WhenLabel)
	if utf8.RuneCountInString(whenLabel) > 120 {
		return SubmitResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: "Use 120 characters or fewer for the date and time.",
		}
	}

	submitterName := strings.TrimSpace(req.SubmitterName)
	if utf8.RuneCountInString(submitterName) > 120 {
		return SubmitResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: "Name must be 120 characters or fewer.",
		}
	}

	submitterEmail := strings.TrimSpace(req.SubmitterEmail)
	if submitterEmail != "" {
		normalized, err := ValidateEmail(submitterEmail)
		if err != nil {
			return SubmitResult{}, &Error{
				Status:  http.StatusBadRequest,
				Message: "Please enter a valid email address.",
			}
		}
		submitterEmail = normalized
	}

	col, err := app.FindCollectionByNameOrId("submissions")
	if err != nil {
		return SubmitResult{}, err
	}

	record := core.NewRecord(col)
	record.Set("kind", kind)
	record.Set("title", title)
	record.Set("url", rawURL)
	record.Set("location_label", locationLabel)
	record.Set("when_label", whenLabel)
	record.Set("description", description)
	record.Set("submitter_name", submitterName)
	record.Set("submitter_email", submitterEmail)
	record.Set("status", "new")
	record.Set("notified", false)

	if err := app.Save(record); err != nil {
		return SubmitResult{}, err
	}

	cfg := siteconfig.Load(app)
	if cfg.ResendAPIKey != "" && cfg.AdminNotifyEmail != "" && s.renderer != nil {
		s.SendSubmissionAlertBestEffort(ctx, app, cfg, record, mail.SubmissionAlertEmailProps{
			Origin:         cfg.Origin,
			Kind:           kind,
			Title:          title,
			URL:            rawURL,
			LocationLabel:  locationLabel,
			WhenLabel:      whenLabel,
			Description:    description,
			SubmitterName:  submitterName,
			SubmitterEmail: submitterEmail,
			AdminURL:       siteconfig.AbsoluteURL(cfg.Origin, "/_/"),
		})
	}

	return SubmitResult{
		OK:      true,
		ID:      record.Id,
		Message: "Thanks for sharing it with us.",
	}, nil
}

// PreviewIssue renders a draft or published newsletter issue without sending it.
func (s *Service) PreviewIssue(ctx context.Context, app core.App, slug string) (email.Message, error) {
	issue, _, err := catalog.LoadIssueBySlug(app, slug, true)
	if err != nil {
		return email.Message{}, &Error{
			Status:  http.StatusNotFound,
			Message: "Newsletter issue not found.",
		}
	}
	if s.renderer == nil {
		return email.Message{}, &Error{
			Status:  http.StatusServiceUnavailable,
			Message: "Email renderer is not configured.",
		}
	}

	cfg := siteconfig.Load(app)
	props := mail.IssueToEmailProps(cfg, issue, siteconfig.AbsoluteURL(cfg.Origin, "/newsletter"))
	rendered, err := s.renderer.RenderIssue(ctx, props)
	if err != nil {
		return email.Message{}, &Error{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("Failed to render issue email: %v", err),
		}
	}
	return rendered, nil
}

// SendTestIssue renders and sends a single test email without marking the issue as sent.
func (s *Service) SendTestIssue(ctx context.Context, app core.App, slug, rawTo string) (TestEmailResult, error) {
	toEmail, err := ValidateEmail(rawTo)
	if err != nil {
		return TestEmailResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: "Please enter a valid recipient email address.",
		}
	}

	issue, _, err := catalog.LoadIssueBySlug(app, slug, true)
	if err != nil {
		return TestEmailResult{}, &Error{
			Status:  http.StatusNotFound,
			Message: "Newsletter issue not found.",
		}
	}

	cfg := siteconfig.Load(app)
	if cfg.ResendAPIKey == "" {
		return TestEmailResult{}, &Error{
			Status:  http.StatusServiceUnavailable,
			Message: "RESEND_API_KEY is not configured.",
		}
	}
	if s.renderer == nil {
		return TestEmailResult{}, &Error{
			Status:  http.StatusServiceUnavailable,
			Message: "Email renderer is not configured.",
		}
	}

	props := mail.IssueToEmailProps(cfg, issue, siteconfig.AbsoluteURL(cfg.Origin, "/newsletter"))
	rendered, err := s.renderer.RenderIssue(ctx, props)
	if err != nil {
		return TestEmailResult{}, &Error{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("Failed to render issue email: %v", err),
		}
	}

	client := s.newSender(cfg.ResendAPIKey)
	emailID, err := client.SendEmail(ctx, mail.EmailRequest{
		From:    cfg.ResendFrom,
		To:      toEmail,
		ReplyTo: cfg.ReplyToEmail,
		Subject: rendered.Subject,
		HTML:    rendered.HTML,
		Text:    rendered.Text,
	})
	if err != nil {
		return TestEmailResult{}, &Error{
			Status:  http.StatusBadGateway,
			Message: fmt.Sprintf("Failed to send test email: %v", err),
		}
	}

	return TestEmailResult{
		OK:      true,
		EmailID: emailID,
		To:      toEmail,
	}, nil
}

// BroadcastIssue broadcasts a published, unsent issue to the configured Resend audience
// with a double-send guard persisted before calling SendBroadcast.
func (s *Service) BroadcastIssue(ctx context.Context, app core.App, slug string) (BroadcastResult, error) {
	issue, record, err := loadPublishedIssueForSend(app, slug)
	if err != nil {
		return BroadcastResult{}, err
	}

	cfg := siteconfig.Load(app)
	if cfg.ResendAPIKey == "" || cfg.ResendAudienceID == "" {
		return BroadcastResult{}, &Error{
			Status:  http.StatusServiceUnavailable,
			Message: "RESEND_API_KEY and RESEND_AUDIENCE_ID must be configured before sending a broadcast.",
		}
	}
	if s.renderer == nil {
		return BroadcastResult{}, &Error{
			Status:  http.StatusServiceUnavailable,
			Message: "Email renderer is not configured.",
		}
	}

	props := mail.IssueToEmailProps(cfg, issue, "{{{RESEND_UNSUBSCRIBE_URL}}}")
	rendered, err := s.renderer.RenderIssue(ctx, props)
	if err != nil {
		return BroadcastResult{}, &Error{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("Failed to render issue email: %v", err),
		}
	}

	client := s.newSender(cfg.ResendAPIKey)
	broadcastName := fmt.Sprintf("webdavao-issue-%s", issue.Slug)
	broadcastID, err := client.CreateBroadcast(ctx, mail.BroadcastRequest{
		AudienceID:     cfg.ResendAudienceID,
		From:           cfg.ResendFrom,
		ReplyTo:        cfg.ReplyToEmail,
		Subject:        rendered.Subject,
		HTML:           rendered.HTML,
		Text:           rendered.Text,
		Name:           broadcastName,
		IdempotencyKey: fmt.Sprintf("broadcast-create-%s", issue.Slug),
	})
	if err != nil {
		return BroadcastResult{}, &Error{
			Status:  http.StatusBadGateway,
			Message: fmt.Sprintf("create broadcast: %v", err),
		}
	}

	// Persist resend_broadcast_id immediately so partial errors cannot cause duplicate broadcasts.
	record.Set("resend_broadcast_id", broadcastID)
	if err := app.Save(record); err != nil {
		return BroadcastResult{}, &Error{
			Status:  http.StatusBadGateway,
			Message: fmt.Sprintf("persist broadcast id: %v", err),
		}
	}

	if err := client.SendBroadcast(ctx, broadcastID, fmt.Sprintf("broadcast-send-%s", broadcastID)); err != nil {
		return BroadcastResult{}, &Error{
			Status:  http.StatusBadGateway,
			Message: fmt.Sprintf("send broadcast: %v", err),
		}
	}

	sentAt := time.Now().UTC().Format(time.RFC3339)
	record.Set("sent_at", sentAt)
	if err := app.Save(record); err != nil {
		return BroadcastResult{}, &Error{
			Status:  http.StatusBadGateway,
			Message: fmt.Sprintf("persist sent_at: %v", err),
		}
	}

	return BroadcastResult{
		OK:          true,
		BroadcastID: broadcastID,
		SentAt:      sentAt,
	}, nil
}

// SendWelcomeBestEffort renders and sends a welcome email, logging warnings on failure.
func (s *Service) SendWelcomeBestEffort(ctx context.Context, app core.App, cfg siteconfig.Config, recipientEmail string) {
	if s == nil || s.renderer == nil {
		return
	}
	props := mail.WelcomeEmailProps{
		SiteName:         siteconfig.NewsletterName,
		Origin:           cfg.Origin,
		ContactEmail:     cfg.ContactEmail,
		Email:            recipientEmail,
		CadenceAdjective: cfg.CadenceAdjective,
		ScheduleSentence: cfg.ScheduleSentence,
		SenderLocation:   cfg.SenderLocation,
	}

	var latest []*core.Record
	if err := app.RecordQuery("newsletter_issues").
		AndWhere(dbx.HashExp{"status": "published", "is_sample": false}).
		OrderBy("issue_number DESC", "published_at DESC").
		Limit(1).
		All(&latest); err == nil && len(latest) > 0 {
		slug := latest[0].GetString("slug")
		if slug != "" {
			props.LatestIssue = &mail.WelcomeLatestIssue{
				IssueNumber: latest[0].GetInt("issue_number"),
				Title:       latest[0].GetString("title"),
				URL:         siteconfig.AbsoluteURL(cfg.Origin, "/newsletter/"+url.PathEscape(slug)),
			}
		}
	}

	rendered, err := s.renderer.RenderWelcome(ctx, props)
	if err != nil {
		app.Logger().Warn("failed to render welcome email", "email", recipientEmail, "error", err)
		return
	}

	client := s.newSender(cfg.ResendAPIKey)
	if _, err := client.SendEmail(ctx, mail.EmailRequest{
		From:    cfg.ResendFrom,
		To:      recipientEmail,
		ReplyTo: cfg.ReplyToEmail,
		Subject: rendered.Subject,
		HTML:    rendered.HTML,
		Text:    rendered.Text,
	}); err != nil {
		app.Logger().Warn("failed to send welcome email", "email", recipientEmail, "error", err)
	}
}

// SendSubmissionAlertBestEffort renders and sends an admin submission alert, marking record notified on success.
func (s *Service) SendSubmissionAlertBestEffort(
	ctx context.Context,
	app core.App,
	cfg siteconfig.Config,
	record *core.Record,
	props mail.SubmissionAlertEmailProps,
) {
	if s == nil || s.renderer == nil {
		return
	}
	rendered, err := s.renderer.RenderSubmissionAlert(ctx, props)
	if err != nil {
		app.Logger().Warn("failed to render submission alert email", "submission_id", record.Id, "error", err)
		return
	}
	client := s.newSender(cfg.ResendAPIKey)
	if _, err := client.SendEmail(ctx, mail.EmailRequest{
		From:    cfg.ResendFrom,
		To:      cfg.AdminNotifyEmail,
		ReplyTo: cfg.ReplyToEmail,
		Subject: rendered.Subject,
		HTML:    rendered.HTML,
		Text:    rendered.Text,
	}); err != nil {
		app.Logger().Warn("failed to send submission alert email", "submission_id", record.Id, "error", err)
		return
	}
	record.Set("notified", true)
	if saveErr := app.Save(record); saveErr != nil {
		app.Logger().Warn("failed to mark submission as notified", "submission_id", record.Id, "error", saveErr)
	}
}

func loadPublishedIssueForSend(app core.App, slug string) (*catalog.IssueDetail, *core.Record, error) {
	issue, record, err := catalog.LoadIssueBySlug(app, slug, false)
	if err != nil {
		if _, _, draftErr := catalog.LoadIssueBySlug(app, slug, true); draftErr == nil {
			return nil, nil, &Error{
				Status:  http.StatusBadRequest,
				Message: "Issue must be published before sending.",
			}
		}
		return nil, nil, &Error{
			Status:  http.StatusNotFound,
			Message: "Newsletter issue not found.",
		}
	}

	if record.GetString("sent_at") != "" || record.GetString("resend_broadcast_id") != "" {
		return nil, nil, &Error{
			Status:  http.StatusConflict,
			Message: "This issue has already been sent.",
		}
	}

	return issue, record, nil
}
