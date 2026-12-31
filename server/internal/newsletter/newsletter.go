package newsletter

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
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
	"github.com/webdavao/site/server/internal/timeutil"
)

const (
	defaultRateLimitMax          = 5
	defaultRateLimitWindow       = 10 * time.Minute
	confirmRateLimitMax          = 20
	confirmRateLimitWindow       = 10 * time.Minute
	confirmTokenBytes            = 32
	confirmTokenTTL              = 48 * time.Hour
	confirmResendThrottleWindow  = 10 * time.Minute
	maxSyncAttempts              = 5
	maxSyncErrorLen              = 1000
	defaultSyncRetryBatchSize    = 50
	SyncRetryCronJobID           = "newsletter_sync_retries"
	GenericSubscribeMessage      = "Check your email to confirm your subscription."
	InvalidConfirmTokenMessage   = "This confirmation link is invalid or has expired."
)

var syncBackoffSchedule = []time.Duration{
	5 * time.Minute,
	15 * time.Minute,
	1 * time.Hour,
	4 * time.Hour,
	12 * time.Hour,
}

var allowedConsentSources = map[string]struct{}{
	"web":            {},
	"web:home":       {},
	"web:newsletter": {},
	"web:issue":      {},
	"web:confirm":    {},
}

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
	Email         string `json:"email"`
	Website       string `json:"website"`
	Source        string `json:"source"`
	ConsentSource string `json:"consentSource"`
}

// SubscribeResult is returned by Service.RequestSubscription.
type SubscribeResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// ConfirmRequest captures the payload for POST /api/subscribe/confirm.
type ConfirmRequest struct {
	Token string `json:"token"`
}

// ConfirmLatestIssue summarizes the latest non-sample published issue for confirmation UX.
type ConfirmLatestIssue struct {
	IssueNumber int    `json:"issueNumber,omitempty"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	URL         string `json:"url"`
}

// ConfirmResult is returned by Service.ConfirmSubscription.
type ConfirmResult struct {
	OK          bool                `json:"ok"`
	Status      string              `json:"status"`
	LatestIssue *ConfirmLatestIssue `json:"latestIssue"`
}

// RetrySyncResult summarizes a single RetryPendingSyncs pass.
type RetrySyncResult struct {
	Processed   int `json:"processed"`
	Succeeded   int `json:"succeeded"`
	Rescheduled int `json:"rescheduled"`
	Failed      int `json:"failed"`
	Alerted     int `json:"alerted"`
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
	now       func() time.Time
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
		now:       time.Now,
	}
}

// SetClock overrides the clock used for token expiry, resend throttling, and sync backoff.
func (s *Service) SetClock(now func() time.Time) {
	if s == nil || now == nil {
		return
	}
	s.now = now
}

func (s *Service) currentTime() time.Time {
	if s == nil || s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

// SetLimiter overrides the rate limiter used for subscribe, confirm, and submit requests.
func (s *Service) SetLimiter(limiter ratelimit.Limiter) {
	if s == nil || limiter == nil {
		return
	}
	s.limiter = limiter
}

func (s *Service) allowWith(ctx context.Context, prefix, clientIP string, limit int, window time.Duration) (bool, error) {
	if s == nil || s.limiter == nil {
		return true, nil
	}
	allowed, _, err := s.limiter.Allow(ctx, ratelimit.HashKey(prefix, clientIP), limit, window)
	return allowed, err
}

func (s *Service) allow(ctx context.Context, prefix, clientIP string) (bool, error) {
	return s.allowWith(ctx, prefix, clientIP, defaultRateLimitMax, defaultRateLimitWindow)
}

func normalizeConsentSource(req SubscribeRequest) string {
	raw := strings.TrimSpace(req.ConsentSource)
	if raw == "" {
		raw = strings.TrimSpace(req.Source)
	}
	raw = strings.ToLower(raw)
	if _, ok := allowedConsentSources[raw]; ok {
		return raw
	}
	return "web"
}

func generateConfirmToken() (raw string, hash string, err error) {
	buf := make([]byte, confirmTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, hashConfirmToken(raw), nil
}

func hashConfirmToken(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

func truncateString(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	return s[:maxBytes]
}

// Renderer exposes the configured email renderer for startup validation and shutdown.
func (s *Service) Renderer() mail.Renderer {
	if s == nil {
		return nil
	}
	return s.renderer
}

// Subscribe delegates to RequestSubscription.
func (s *Service) Subscribe(ctx context.Context, app core.App, clientIP string, req SubscribeRequest) (SubscribeResult, error) {
	return s.RequestSubscription(ctx, app, clientIP, req)
}

// RequestSubscription handles a double opt-in signup request with honeypot,
// persistent IP rate limiting, per-email resend throttling, hashed expiring tokens,
// and enumeration-safe generic responses.
func (s *Service) RequestSubscription(ctx context.Context, app core.App, clientIP string, req SubscribeRequest) (SubscribeResult, error) {
	// Honeypot: silently succeed without touching the database or Resend.
	if strings.TrimSpace(req.Website) != "" {
		return SubscribeResult{OK: true, Message: GenericSubscribeMessage}, nil
	}

	allowed, err := s.allowWith(ctx, "sub:ip:", clientIP, defaultRateLimitMax, defaultRateLimitWindow)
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

	consentSource := normalizeConsentSource(req)
	cfg := siteconfig.Load(app)
	now := s.currentTime()

	existing, err := app.FindFirstRecordByFilter("subscribers", "email = {:email}", dbx.Params{"email": addr})
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return SubscribeResult{}, err
		}
		existing = nil
	}

	if existing != nil {
		status := existing.GetString("status")
		// Never downgrade or enumerate already-active or confirmed subscribers.
		if status == "active" || status == "pending_sync" || status == "sync_failed" {
			return SubscribeResult{OK: true, Message: GenericSubscribeMessage}, nil
		}
		// Per-email resend throttle: skip silently if a confirmation link was sent recently.
		if sentRaw := existing.GetString("confirm_sent_at"); sentRaw != "" {
			if sentAt, ok := timeutil.ParseIssueTimestamp(sentRaw, "UTC"); ok && now.Sub(sentAt) < confirmResendThrottleWindow {
				return SubscribeResult{OK: true, Message: GenericSubscribeMessage}, nil
			}
		}
	}

	rawToken, tokenHash, err := generateConfirmToken()
	if err != nil {
		return SubscribeResult{}, err
	}
	nowRFC := now.Format(time.RFC3339)
	expiresRFC := now.Add(confirmTokenTTL).Format(time.RFC3339)

	record := existing
	if record == nil {
		col, err := app.FindCollectionByNameOrId("subscribers")
		if err != nil {
			return SubscribeResult{}, err
		}
		record = core.NewRecord(col)
		record.Set("email", addr)
		record.Set("source", consentSource)
	} else if record.GetString("source") == "" {
		record.Set("source", consentSource)
	}

	record.Set("status", "pending_confirm")
	record.Set("confirm_token_hash", tokenHash)
	record.Set("confirm_expires_at", expiresRFC)
	record.Set("confirm_sent_at", nowRFC)
	record.Set("consent_source", consentSource)
	record.Set("consent_version", cfg.NoticeVersion)

	if err := app.Save(record); err != nil {
		return SubscribeResult{}, err
	}

	if cfg.ResendAPIKey == "" {
		app.Logger().Warn("RESEND_API_KEY not configured; saved pending_confirm subscriber without sending confirmation email", "email", addr)
		return SubscribeResult{OK: true, Message: GenericSubscribeMessage}, nil
	}

	if s.renderer != nil {
		confirmURL := siteconfig.AbsoluteURL(cfg.Origin, "/subscribe/confirm?token="+url.QueryEscape(rawToken))
		s.sendConfirmEmailBestEffort(ctx, app, cfg, addr, confirmURL, tokenHash[:16])
	}

	return SubscribeResult{OK: true, Message: GenericSubscribeMessage}, nil
}

// ConfirmSubscription validates and atomically consumes a confirmation token on explicit POST,
// attempts inline Resend audience sync (falling back to pending_sync with backoff on failure),
// and sends the welcome email best-effort.
func (s *Service) ConfirmSubscription(ctx context.Context, app core.App, clientIP, rawToken string) (ConfirmResult, error) {
	allowed, err := s.allowWith(ctx, "confirm:ip:", clientIP, confirmRateLimitMax, confirmRateLimitWindow)
	if err != nil {
		return ConfirmResult{}, err
	}
	if !allowed {
		return ConfirmResult{}, &Error{
			Status:  http.StatusTooManyRequests,
			Message: "Too many confirmation attempts. Please wait a few minutes and try again.",
		}
	}

	trimmed := strings.TrimSpace(rawToken)
	if trimmed == "" {
		return ConfirmResult{}, &Error{
			Status:  http.StatusBadRequest,
			Message: InvalidConfirmTokenMessage,
		}
	}

	tokenHash := hashConfirmToken(trimmed)
	now := s.currentTime()
	nowRFC := now.Format(time.RFC3339)

	var (
		record         *core.Record
		addr           string
		wasUnconfirmed bool
	)

	err = app.RunInTransaction(func(txApp core.App) error {
		rec, findErr := txApp.FindFirstRecordByFilter(
			"subscribers",
			"confirm_token_hash = {:hash}",
			dbx.Params{"hash": tokenHash},
		)
		if findErr != nil {
			if errors.Is(findErr, sql.ErrNoRows) {
				return &Error{
					Status:  http.StatusBadRequest,
					Message: InvalidConfirmTokenMessage,
				}
			}
			return findErr
		}

		expiresRaw := rec.GetString("confirm_expires_at")
		expiresAt, ok := timeutil.ParseIssueTimestamp(expiresRaw, "UTC")
		if !ok || !now.Before(expiresAt) {
			return &Error{
				Status:  http.StatusBadRequest,
				Message: InvalidConfirmTokenMessage,
			}
		}

		prevStatus := rec.GetString("status")
		wasUnconfirmed = rec.GetString("confirmed_at") == "" || prevStatus == "pending_confirm" || prevStatus == "unsubscribed"
		addr = rec.GetString("email")

		// Consume token atomically before any external HTTP call.
		rec.Set("confirm_token_hash", "")
		rec.Set("confirm_expires_at", "")
		rec.Set("confirmed_at", nowRFC)
		rec.Set("status", "pending_sync")
		rec.Set("next_sync_at", nowRFC)
		if saveErr := txApp.Save(rec); saveErr != nil {
			return saveErr
		}
		record = rec
		return nil
	})
	if err != nil {
		return ConfirmResult{}, err
	}

	cfg := siteconfig.Load(app)
	finalStatus := "pending_sync"

	if cfg.ResendAPIKey != "" && cfg.ResendAudienceID != "" {
		client := s.newSender(cfg.ResendAPIKey)
		idempotencyKey := fmt.Sprintf("sub-sync-%s-%d", record.Id, now.Unix())
		contactID, syncErr := client.AddAudienceContact(ctx, cfg.ResendAudienceID, addr, idempotencyKey)
		if syncErr != nil {
			app.Logger().Warn("failed to sync confirmed subscriber to Resend audience", "email", addr, "error", syncErr)
			record.Set("status", "pending_sync")
			record.Set("sync_attempts", 1)
			record.Set("next_sync_at", now.Add(syncBackoffSchedule[0]).Format(time.RFC3339))
			record.Set("last_sync_error", truncateString(syncErr.Error(), maxSyncErrorLen))
		} else {
			finalStatus = "active"
			record.Set("resend_contact_id", contactID)
			record.Set("status", "active")
			record.Set("sync_attempts", 0)
			record.Set("next_sync_at", "")
			record.Set("last_sync_error", "")
			record.Set("sync_alerted_at", "")
		}
	} else {
		record.Set("status", "pending_sync")
		record.Set("next_sync_at", now.Add(syncBackoffSchedule[0]).Format(time.RFC3339))
	}

	if err := app.Save(record); err != nil {
		return ConfirmResult{}, err
	}

	if cfg.ResendAPIKey != "" && wasUnconfirmed && s.renderer != nil {
		s.SendWelcomeBestEffort(ctx, app, cfg, addr)
	}

	return ConfirmResult{
		OK:          true,
		Status:      finalStatus,
		LatestIssue: loadLatestNonSampleIssue(app, cfg),
	}, nil
}

// RetryPendingSyncs retries Resend audience syncing for confirmed subscribers in pending_sync
// using exponential backoff (5m, 15m, 1h, 4h, 12h). After maxSyncAttempts failed attempts,
// rows transition to sync_failed and trigger a single admin alert email.
func (s *Service) RetryPendingSyncs(ctx context.Context, app core.App, limit int) (RetrySyncResult, error) {
	if limit <= 0 {
		limit = defaultSyncRetryBatchSize
	}

	cfg := siteconfig.Load(app)
	if cfg.ResendAPIKey == "" || cfg.ResendAudienceID == "" {
		return RetrySyncResult{}, nil
	}

	now := s.currentTime()
	nowRFC := now.Format(time.RFC3339)

	records, err := app.FindRecordsByFilter(
		"subscribers",
		"status = 'pending_sync' && confirmed_at != '' && (next_sync_at = '' || next_sync_at <= {:now})",
		"next_sync_at",
		limit,
		0,
		dbx.Params{"now": nowRFC},
	)
	if err != nil {
		return RetrySyncResult{}, err
	}

	var result RetrySyncResult
	client := s.newSender(cfg.ResendAPIKey)

	for _, record := range records {
		result.Processed++
		addr := record.GetString("email")
		attempts := record.GetInt("sync_attempts") + 1
		idempotencyKey := fmt.Sprintf("sub-sync-%s-try-%d", record.Id, attempts)

		contactID, syncErr := client.AddAudienceContact(ctx, cfg.ResendAudienceID, addr, idempotencyKey)
		if syncErr == nil {
			record.Set("resend_contact_id", contactID)
			record.Set("status", "active")
			record.Set("sync_attempts", 0)
			record.Set("next_sync_at", "")
			record.Set("last_sync_error", "")
			record.Set("sync_alerted_at", "")
			if saveErr := app.Save(record); saveErr != nil {
				return result, saveErr
			}
			result.Succeeded++
			continue
		}

		truncatedErr := truncateString(syncErr.Error(), maxSyncErrorLen)
		record.Set("sync_attempts", attempts)
		record.Set("last_sync_error", truncatedErr)

		if attempts >= maxSyncAttempts {
			record.Set("status", "sync_failed")
			record.Set("next_sync_at", "")
			result.Failed++

			if record.GetString("sync_alerted_at") == "" && cfg.AdminNotifyEmail != "" {
				if alertErr := s.sendSyncFailedAlert(ctx, cfg, client, record, attempts, truncatedErr); alertErr != nil {
					app.Logger().Warn("failed to send sync failure admin alert", "subscriber_id", record.Id, "error", alertErr)
				} else {
					record.Set("sync_alerted_at", nowRFC)
					result.Alerted++
				}
			}
		} else {
			idx := attempts - 1
			if idx < 0 {
				idx = 0
			}
			if idx >= len(syncBackoffSchedule) {
				idx = len(syncBackoffSchedule) - 1
			}
			record.Set("next_sync_at", now.Add(syncBackoffSchedule[idx]).Format(time.RFC3339))
			result.Rescheduled++
		}

		if saveErr := app.Save(record); saveErr != nil {
			return result, saveErr
		}
	}

	return result, nil
}

// RegisterSyncRetryCron schedules periodic Resend sync retries every 5 minutes.
func RegisterSyncRetryCron(app core.App, svc *Service) {
	if app == nil || app.Cron() == nil || svc == nil {
		return
	}
	app.Cron().MustAdd(SyncRetryCronJobID, "*/5 * * * *", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		res, err := svc.RetryPendingSyncs(ctx, app, defaultSyncRetryBatchSize)
		if err != nil {
			app.Logger().Warn("newsletter sync retry job failed", "error", err)
			return
		}
		if res.Processed > 0 {
			app.Logger().Info(
				"newsletter sync retry job completed",
				"processed", res.Processed,
				"succeeded", res.Succeeded,
				"rescheduled", res.Rescheduled,
				"failed", res.Failed,
				"alerted", res.Alerted,
			)
		}
	})
}

func (s *Service) sendConfirmEmailBestEffort(
	ctx context.Context,
	app core.App,
	cfg siteconfig.Config,
	recipientEmail, confirmURL, keySuffix string,
) {
	rendered, err := s.renderer.RenderConfirmSubscription(ctx, mail.ConfirmSubscriptionEmailProps{
		SiteName:         siteconfig.NewsletterName,
		Origin:           cfg.Origin,
		ContactEmail:     cfg.ContactEmail,
		Email:            recipientEmail,
		ConfirmURL:       confirmURL,
		ScheduleSentence: cfg.ScheduleSentence,
		SenderLocation:   cfg.SenderLocation,
		ExpiresInHours:   int(confirmTokenTTL / time.Hour),
	})
	if err != nil {
		app.Logger().Warn("failed to render confirmation email", "email", recipientEmail, "error", err)
		return
	}

	client := s.newSender(cfg.ResendAPIKey)
	if _, err := client.SendEmail(ctx, mail.EmailRequest{
		From:           cfg.ResendFrom,
		To:             recipientEmail,
		ReplyTo:        cfg.ReplyToEmail,
		Subject:        rendered.Subject,
		HTML:           rendered.HTML,
		Text:           rendered.Text,
		IdempotencyKey: "sub-confirm-" + keySuffix,
	}); err != nil {
		app.Logger().Warn("failed to send confirmation email", "email", recipientEmail, "error", err)
	}
}

func (s *Service) sendSyncFailedAlert(
	ctx context.Context,
	cfg siteconfig.Config,
	client mail.Sender,
	record *core.Record,
	attempts int,
	lastErr string,
) error {
	addr := record.GetString("email")
	adminURL := siteconfig.AbsoluteURL(cfg.Origin, "/_/")
	subject := fmt.Sprintf("[webDavao] Subscriber sync failed after %d attempts: %s", attempts, addr)
	text := fmt.Sprintf(
		"A confirmed webDavao Newsletter subscriber could not be synced to Resend after %d attempts.\n\nEmail: %s\nSubscriber ID: %s\nConfirmed at: %s\nLast error: %s\n\nReview in admin: %s\n",
		attempts,
		addr,
		record.Id,
		record.GetString("confirmed_at"),
		lastErr,
		adminURL,
	)
	htmlBody := fmt.Sprintf(
		"<html><body><p>A confirmed webDavao Newsletter subscriber could not be synced to Resend after <strong>%d</strong> attempts.</p><ul><li><strong>Email:</strong> %s</li><li><strong>Subscriber ID:</strong> %s</li><li><strong>Confirmed at:</strong> %s</li><li><strong>Last error:</strong> %s</li></ul><p><a href=\"%s\">Review in admin</a></p></body></html>",
		attempts,
		html.EscapeString(addr),
		html.EscapeString(record.Id),
		html.EscapeString(record.GetString("confirmed_at")),
		html.EscapeString(lastErr),
		html.EscapeString(adminURL),
	)
	_, err := client.SendEmail(ctx, mail.EmailRequest{
		From:           cfg.ResendFrom,
		To:             cfg.AdminNotifyEmail,
		ReplyTo:        cfg.ReplyToEmail,
		Subject:        subject,
		HTML:           htmlBody,
		Text:           text,
		IdempotencyKey: "sync-alert-" + record.Id,
	})
	return err
}

func loadLatestNonSampleIssue(app core.App, cfg siteconfig.Config) *ConfirmLatestIssue {
	var latest []*core.Record
	if err := app.RecordQuery("newsletter_issues").
		AndWhere(dbx.HashExp{"status": "published", "is_sample": false}).
		OrderBy("issue_number DESC", "published_at DESC").
		Limit(1).
		All(&latest); err != nil || len(latest) == 0 {
		return nil
	}
	slug := latest[0].GetString("slug")
	if slug == "" {
		return nil
	}
	return &ConfirmLatestIssue{
		IssueNumber: latest[0].GetInt("issue_number"),
		Slug:        slug,
		Title:       latest[0].GetString("title"),
		URL:         siteconfig.AbsoluteURL(cfg.Origin, "/newsletter/"+url.PathEscape(slug)),
	}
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

	if latest := loadLatestNonSampleIssue(app, cfg); latest != nil {
		props.LatestIssue = &mail.WelcomeLatestIssue{
			IssueNumber: latest.IssueNumber,
			Title:       latest.Title,
			URL:         latest.URL,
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
