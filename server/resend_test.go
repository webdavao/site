package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nedpals/pbssr/email"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"github.com/webdavao/site/server/internal/mail"
	"github.com/webdavao/site/server/internal/newsletter"
)

type mockEmailRenderer struct {
	issueCalls   []mail.NewsletterIssueEmailProps
	welcomeCalls []mail.WelcomeEmailProps
	confirmCalls []mail.ConfirmSubscriptionEmailProps
	alertCalls   []mail.SubmissionAlertEmailProps
}

func (m *mockEmailRenderer) ValidateTemplates(context.Context) error {
	return nil
}

func (m *mockEmailRenderer) RenderIssue(_ context.Context, props mail.NewsletterIssueEmailProps) (email.Message, error) {
	m.issueCalls = append(m.issueCalls, props)
	return email.Message{
		Subject: "webDavao Newsletter #" + strconv.Itoa(props.IssueNumber) + ": " + props.Title,
		HTML:    "<html><body><h1>" + props.Title + "</h1><a href=\"" + props.UnsubscribeURL + "\">Unsubscribe</a></body></html>",
		Text:    props.Title + "\nUnsubscribe: " + props.UnsubscribeURL,
	}, nil
}

func (m *mockEmailRenderer) RenderWelcome(_ context.Context, props mail.WelcomeEmailProps) (email.Message, error) {
	m.welcomeCalls = append(m.welcomeCalls, props)
	return email.Message{
		Subject: "Welcome to webDavao Newsletter",
		HTML:    "<html><body>Welcome " + props.Email + "</body></html>",
		Text:    "Welcome " + props.Email,
	}, nil
}

func (m *mockEmailRenderer) RenderConfirmSubscription(_ context.Context, props mail.ConfirmSubscriptionEmailProps) (email.Message, error) {
	m.confirmCalls = append(m.confirmCalls, props)
	return email.Message{
		Subject: "Confirm your subscription to webDavao Newsletter",
		HTML:    "<html><body><a href=\"" + props.ConfirmURL + "\">Confirm my subscription</a></body></html>",
		Text:    "Confirm: " + props.ConfirmURL,
	}, nil
}

func (m *mockEmailRenderer) RenderSubmissionAlert(_ context.Context, props mail.SubmissionAlertEmailProps) (email.Message, error) {
	m.alertCalls = append(m.alertCalls, props)
	return email.Message{
		Subject: "[webDavao] New " + props.Kind + " submission: " + props.Title,
		HTML:    "<html><body>" + props.Title + "</body></html>",
		Text:    props.Title,
	}, nil
}

func (m *mockEmailRenderer) Close() error {
	return nil
}

func (m *mockEmailRenderer) Shutdown(context.Context) error {
	return nil
}

type recordedResendCall struct {
	Method         string
	Path           string
	IdempotencyKey string
	Body           map[string]any
}

type mockResendServer struct {
	server          *httptest.Server
	mu              sync.Mutex
	calls           []recordedResendCall
	contactsStatus  int
	contactsError   string
	broadcastStatus mail.BroadcastStatus
}

func newMockResendServer(t *testing.T) *mockResendServer {
	t.Helper()
	m := &mockResendServer{}
	m.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)

		m.mu.Lock()
		m.calls = append(m.calls, recordedResendCall{
			Method:         r.Method,
			Path:           r.URL.Path,
			IdempotencyKey: r.Header.Get("Idempotency-Key"),
			Body:           body,
		})
		contactsStatus := m.contactsStatus
		contactsError := m.contactsError
		broadcastStatus := m.broadcastStatus
		m.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/contacts"):
			if contactsStatus >= 400 {
				w.WriteHeader(contactsStatus)
				msg := contactsError
				if msg == "" {
					msg = "temporary outage"
				}
				_, _ = w.Write([]byte(`{"message":"` + msg + `"}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":"contact_123"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/emails":
			_, _ = w.Write([]byte(`{"id":"email_123"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/broadcasts":
			_, _ = w.Write([]byte(`{"id":"broadcast_123"}`))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/broadcasts/"):
			if broadcastStatus.ID == "" && broadcastStatus.Status == "" {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"not found"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(broadcastStatus)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/send"):
			_, _ = w.Write([]byte(`{"id":"broadcast_123"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	t.Cleanup(m.server.Close)
	return m
}

func (m *mockResendServer) SetContactsFailure(status int, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.contactsStatus = status
	m.contactsError = message
}

func (m *mockResendServer) SetGetBroadcastStatus(status mail.BroadcastStatus) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.broadcastStatus = status
}

func (m *mockResendServer) SenderFactory() newsletter.SenderFactory {
	return func(apiKey string) mail.Sender {
		return mail.NewResendClient(apiKey, mail.WithBaseURL(m.server.URL))
	}
}

func (m *mockResendServer) Calls() []recordedResendCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]recordedResendCall, len(m.calls))
	copy(out, m.calls)
	return out
}

func buildTestMux(t *testing.T, app core.App) http.Handler {
	t.Helper()
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	se := &core.ServeEvent{App: app, Router: r}
	var mux http.Handler
	err = app.OnServe().Trigger(se, func(e *core.ServeEvent) error {
		var buildErr error
		mux, buildErr = e.Router.BuildMux()
		return buildErr
	})
	if err != nil {
		t.Fatal(err)
	}
	return mux
}

func extractConfirmToken(t *testing.T, confirmURL string) string {
	t.Helper()
	u, err := url.Parse(confirmURL)
	if err != nil {
		t.Fatalf("parse confirmURL %q: %v", confirmURL, err)
	}
	tok := u.Query().Get("token")
	if tok == "" {
		t.Fatalf("missing token query param in %q", confirmURL)
	}
	return tok
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestSubscribeFlowHoneypotValidationAndRateLimit(t *testing.T) {
	t.Setenv("PUBLIC_ORIGIN", "https://webdavao.org")
	t.Setenv("RESEND_API_KEY", "re_test_key")
	t.Setenv("RESEND_AUDIENCE_ID", "aud_test_123")
	t.Setenv("RESEND_FROM", "webDavao Newsletter <newsletter@webdavao.org>")

	now := time.Date(2026, 12, 31, 2, 0, 0, 0, time.UTC)
	resendMock := newMockResendServer(t)
	renderer := &mockEmailRenderer{}
	nlService := newsletter.NewService(renderer, resendMock.SenderFactory())
	nlService.SetClock(func() time.Time { return now })

	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	registerNewsletterEmail(app, nlService)
	registerAdminNewsletter(app, nlService, nil)
	mux := buildTestMux(t, app)

	doSubscribe := func(ip, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/subscribe", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":12345"
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 1. Honeypot silently succeeds with generic message without DB write or Resend call.
	honeypotRec := doSubscribe("198.51.100.1", `{"email":"bot@example.com","website":"https://spam.example"}`)
	if honeypotRec.Code != http.StatusOK {
		t.Fatalf("honeypot status = %d, want 200: %s", honeypotRec.Code, honeypotRec.Body.String())
	}
	if !strings.Contains(honeypotRec.Body.String(), newsletter.GenericSubscribeMessage) {
		t.Fatalf("honeypot body missing generic message: %s", honeypotRec.Body.String())
	}
	if len(resendMock.Calls()) != 0 {
		t.Fatalf("honeypot triggered %d Resend calls, want 0", len(resendMock.Calls()))
	}
	if count, _ := app.CountRecords("subscribers"); count != 0 {
		t.Fatalf("honeypot created %d subscriber records, want 0", count)
	}

	// 2. Invalid email returns 400.
	invalidRec := doSubscribe("198.51.100.2", `{"email":"not-an-email"}`)
	if invalidRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid email status = %d, want 400", invalidRec.Code)
	}

	// 3. Valid email saves pending_confirm with hashed token and sends confirmation email (no audience sync yet).
	okRec := doSubscribe("198.51.100.3", `{"email":"Builder@Example.COM","source":"web:home"}`)
	if okRec.Code != http.StatusOK {
		t.Fatalf("valid subscribe status = %d, want 200: %s", okRec.Code, okRec.Body.String())
	}
	if !strings.Contains(okRec.Body.String(), newsletter.GenericSubscribeMessage) {
		t.Fatalf("subscribe body missing generic message: %s", okRec.Body.String())
	}

	sub, err := app.FindFirstRecordByFilter("subscribers", "email = 'builder@example.com'")
	if err != nil {
		t.Fatalf("expected subscriber record: %v", err)
	}
	if sub.GetString("status") != "pending_confirm" {
		t.Fatalf("status = %q, want pending_confirm", sub.GetString("status"))
	}
	if sub.GetString("consent_source") != "web:home" {
		t.Fatalf("consent_source = %q, want web:home", sub.GetString("consent_source"))
	}
	if sub.GetString("consent_version") == "" {
		t.Fatal("expected consent_version to be recorded")
	}
	if len(renderer.confirmCalls) != 1 {
		t.Fatalf("expected 1 confirmation email render, got %d", len(renderer.confirmCalls))
	}
	rawToken := extractConfirmToken(t, renderer.confirmCalls[0].ConfirmURL)
	if stored := sub.GetString("confirm_token_hash"); stored == rawToken || stored != sha256Hex(rawToken) {
		t.Fatalf("confirm_token_hash must store SHA-256 hex only, got %q", stored)
	}
	calls := resendMock.Calls()
	if len(calls) != 1 || calls[0].Path != "/emails" {
		t.Fatalf("expected only confirmation /emails call before confirm, got %+v", calls)
	}
	if calls[0].Body["reply_to"] != "hello@webdavao.org" {
		t.Fatalf("expected reply_to hello@webdavao.org on confirmation email, got %v", calls[0].Body["reply_to"])
	}

	// 4. Per-email resend throttle: repeating within 10m returns generic 200 without sending another email.
	throttledRec := doSubscribe("198.51.100.3", `{"email":"builder@example.com"}`)
	if throttledRec.Code != http.StatusOK || !strings.Contains(throttledRec.Body.String(), newsletter.GenericSubscribeMessage) {
		t.Fatalf("throttled subscribe unexpected response: %d %s", throttledRec.Code, throttledRec.Body.String())
	}
	if len(renderer.confirmCalls) != 1 {
		t.Fatalf("throttled subscribe sent extra confirmation email: %d", len(renderer.confirmCalls))
	}

	// 5. After 10m elapses, resend issues a fresh token.
	now = now.Add(11 * time.Minute)
	resendRec := doSubscribe("198.51.100.3", `{"email":"builder@example.com","source":"evil:source"}`)
	if resendRec.Code != http.StatusOK {
		t.Fatalf("resend after throttle status = %d, want 200", resendRec.Code)
	}
	if len(renderer.confirmCalls) != 2 {
		t.Fatalf("expected 2 confirmation emails after throttle window, got %d", len(renderer.confirmCalls))
	}
	sub, _ = app.FindFirstRecordByFilter("subscribers", "email = 'builder@example.com'")
	if sub.GetString("consent_source") != "web" {
		t.Fatalf("disallowed consent_source should default to 'web', got %q", sub.GetString("consent_source"))
	}

	// 6. Rate limit: 6th request from same IP within window returns 429.
	for i := 0; i < 2; i++ {
		r := doSubscribe("198.51.100.3", `{"email":"another@example.com"}`)
		if r.Code != http.StatusOK {
			t.Fatalf("subscribe #%d status = %d, want 200", i+4, r.Code)
		}
	}
	limitedRec := doSubscribe("198.51.100.3", `{"email":"sixth@example.com"}`)
	if limitedRec.Code != http.StatusTooManyRequests {
		t.Fatalf("6th request status = %d, want 429: %s", limitedRec.Code, limitedRec.Body.String())
	}

	// 7. Already active subscriber returns exact same generic 200 without overwriting status or emailing.
	sub.Set("status", "active")
	sub.Set("confirmed_at", now.Format(time.RFC3339))
	if err := app.Save(sub); err != nil {
		t.Fatal(err)
	}
	prevConfirms := len(renderer.confirmCalls)
	activeRec := doSubscribe("198.51.100.99", `{"email":"builder@example.com"}`)
	if activeRec.Code != http.StatusOK || !strings.Contains(activeRec.Body.String(), newsletter.GenericSubscribeMessage) {
		t.Fatalf("active subscribe unexpected response: %d %s", activeRec.Code, activeRec.Body.String())
	}
	sub, _ = app.FindFirstRecordByFilter("subscribers", "email = 'builder@example.com'")
	if sub.GetString("status") != "active" {
		t.Fatalf("active subscriber status was overwritten to %q", sub.GetString("status"))
	}
	if len(renderer.confirmCalls) != prevConfirms {
		t.Fatalf("active subscriber triggered an unexpected confirmation email")
	}
}

func TestDoubleOptInConfirmReSubscribeAndSyncRetries(t *testing.T) {
	t.Setenv("PUBLIC_ORIGIN", "https://webdavao.org")
	t.Setenv("RESEND_API_KEY", "re_test_key")
	t.Setenv("RESEND_AUDIENCE_ID", "aud_test_123")
	t.Setenv("RESEND_FROM", "webDavao Newsletter <newsletter@webdavao.org>")
	t.Setenv("ADMIN_NOTIFY_EMAIL", "admin@webdavao.org")

	now := time.Date(2026, 12, 31, 4, 0, 0, 0, time.UTC)
	resendMock := newMockResendServer(t)
	renderer := &mockEmailRenderer{}
	nlService := newsletter.NewService(renderer, resendMock.SenderFactory())
	nlService.SetClock(func() time.Time { return now })

	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	// Seed one sample issue and one non-sample published issue.
	issuesCol, err := app.FindCollectionByNameOrId("newsletter_issues")
	if err != nil {
		t.Fatal(err)
	}
	sampleIssue := core.NewRecord(issuesCol)
	sampleIssue.Set("slug", "issue-sample")
	sampleIssue.Set("issue_number", 99)
	sampleIssue.Set("title", "Sample Issue Should Be Ignored")
	sampleIssue.Set("status", "published")
	sampleIssue.Set("is_sample", true)
	if err := app.Save(sampleIssue); err != nil {
		t.Fatal(err)
	}
	realIssue := core.NewRecord(issuesCol)
	realIssue.Set("slug", "issue-02")
	realIssue.Set("issue_number", 2)
	realIssue.Set("title", "Real Published Issue")
	realIssue.Set("status", "published")
	realIssue.Set("is_sample", false)
	realIssue.Set("published_at", "2026-12-20T08:00:00Z")
	if err := app.Save(realIssue); err != nil {
		t.Fatal(err)
	}

	registerNewsletterEmail(app, nlService)
	registerAdminNewsletter(app, nlService, nil)
	mux := buildTestMux(t, app)

	postJSON := func(path, ip, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":12345"
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 1. Missing and invalid tokens return 400.
	if r := postJSON("/api/subscribe/confirm", "198.51.100.1", `{"token":""}`); r.Code != http.StatusBadRequest {
		t.Fatalf("empty token status = %d, want 400", r.Code)
	}
	if r := postJSON("/api/subscribe/confirm", "198.51.100.1", `{"token":"nonexistent"}`); r.Code != http.StatusBadRequest {
		t.Fatalf("unknown token status = %d, want 400", r.Code)
	}

	// 2. Expired token (>48h) returns 400 and does not confirm.
	if r := postJSON("/api/subscribe", "198.51.100.10", `{"email":"expired@example.com","source":"web:newsletter"}`); r.Code != http.StatusOK {
		t.Fatalf("subscribe expired user status = %d", r.Code)
	}
	expiredToken := extractConfirmToken(t, renderer.confirmCalls[len(renderer.confirmCalls)-1].ConfirmURL)
	now = now.Add(48*time.Hour + time.Minute)
	if r := postJSON("/api/subscribe/confirm", "198.51.100.10", `{"token":"`+expiredToken+`"}`); r.Code != http.StatusBadRequest {
		t.Fatalf("expired token status = %d, want 400", r.Code)
	}

	// 3. Re-subscribing a previously unsubscribed email succeeds and restores active with unsubscribed:false.
	subCol, err := app.FindCollectionByNameOrId("subscribers")
	if err != nil {
		t.Fatal(err)
	}
	unsub := core.NewRecord(subCol)
	unsub.Set("email", "returning@example.com")
	unsub.Set("source", "web")
	unsub.Set("status", "unsubscribed")
	if err := app.Save(unsub); err != nil {
		t.Fatal(err)
	}

	if r := postJSON("/api/subscribe", "198.51.100.11", `{"email":"returning@example.com","source":"web:issue"}`); r.Code != http.StatusOK {
		t.Fatalf("re-subscribe status = %d", r.Code)
	}
	returnToken := extractConfirmToken(t, renderer.confirmCalls[len(renderer.confirmCalls)-1].ConfirmURL)
	confirmRec := postJSON("/api/subscribe/confirm", "198.51.100.11", `{"token":"`+returnToken+`"}`)
	if confirmRec.Code != http.StatusOK {
		t.Fatalf("confirm returning status = %d: %s", confirmRec.Code, confirmRec.Body.String())
	}
	var confirmPayload newsletter.ConfirmResult
	if err := json.Unmarshal(confirmRec.Body.Bytes(), &confirmPayload); err != nil {
		t.Fatal(err)
	}
	if !confirmPayload.OK || confirmPayload.Status != "active" {
		t.Fatalf("unexpected confirm payload: %+v", confirmPayload)
	}
	if confirmPayload.LatestIssue == nil || confirmPayload.LatestIssue.Slug != "issue-02" {
		t.Fatalf("expected latest non-sample issue-02, got %+v", confirmPayload.LatestIssue)
	}

	// Token replay returns 400.
	if replay := postJSON("/api/subscribe/confirm", "198.51.100.11", `{"token":"`+returnToken+`"}`); replay.Code != http.StatusBadRequest {
		t.Fatalf("replayed token status = %d, want 400", replay.Code)
	}

	returningRec, _ := app.FindFirstRecordByFilter("subscribers", "email = 'returning@example.com'")
	if returningRec.GetString("status") != "active" || returningRec.GetString("confirm_token_hash") != "" || returningRec.GetString("confirmed_at") == "" {
		t.Fatalf("unexpected returning subscriber state: status=%q hash=%q confirmed_at=%q",
			returningRec.GetString("status"), returningRec.GetString("confirm_token_hash"), returningRec.GetString("confirmed_at"))
	}

	// 4. Confirming when Resend /contacts fails queues pending_sync with backoff, retries 5m/15m/1h/4h,
	//    then marks sync_failed and sends exactly ONE admin alert email.
	resendMock.SetContactsFailure(http.StatusServiceUnavailable, "resend down")
	if r := postJSON("/api/subscribe", "198.51.100.12", `{"email":"retry@example.com"}`); r.Code != http.StatusOK {
		t.Fatalf("subscribe retry user status = %d", r.Code)
	}
	retryToken := extractConfirmToken(t, renderer.confirmCalls[len(renderer.confirmCalls)-1].ConfirmURL)
	confirmFail := postJSON("/api/subscribe/confirm", "198.51.100.12", `{"token":"`+retryToken+`"}`)
	if confirmFail.Code != http.StatusOK {
		t.Fatalf("confirm with Resend outage should still succeed: %d %s", confirmFail.Code, confirmFail.Body.String())
	}
	retryRec, _ := app.FindFirstRecordByFilter("subscribers", "email = 'retry@example.com'")
	if retryRec.GetString("status") != "pending_sync" || retryRec.GetInt("sync_attempts") != 1 {
		t.Fatalf("expected pending_sync with sync_attempts=1, got status=%q attempts=%d",
			retryRec.GetString("status"), retryRec.GetInt("sync_attempts"))
	}
	if retryRec.GetString("last_sync_error") == "" {
		t.Fatal("expected last_sync_error to be stored")
	}

	// Walk through exponential backoff: attempts 2 (15m), 3 (1h), 4 (4h), 5 (sync_failed + single alert).
	wantWaits := []time.Duration{15 * time.Minute, 1 * time.Hour, 4 * time.Hour}
	for i, wantWait := range wantWaits {
		// Before next_sync_at, nothing should be processed.
		early, err := nlService.RetryPendingSyncs(context.Background(), app, 10)
		if err != nil || early.Processed != 0 {
			t.Fatalf("attempt %d early run = (%+v, %v), want 0 processed", i+2, early, err)
		}
		nextAt, err := time.Parse(time.RFC3339, retryRec.GetString("next_sync_at"))
		if err != nil {
			t.Fatal(err)
		}
		now = nextAt
		res, err := nlService.RetryPendingSyncs(context.Background(), app, 10)
		if err != nil {
			t.Fatal(err)
		}
		if res.Processed != 1 || res.Rescheduled != 1 || res.Failed != 0 {
			t.Fatalf("attempt %d result = %+v, want processed=1 rescheduled=1", i+2, res)
		}
		retryRec, _ = app.FindRecordById("subscribers", retryRec.Id)
		gotNext, _ := time.Parse(time.RFC3339, retryRec.GetString("next_sync_at"))
		if diff := gotNext.Sub(now); diff != wantWait {
			t.Fatalf("attempt %d backoff = %v, want %v", i+2, diff, wantWait)
		}
	}

	// 5th attempt transitions to sync_failed and sends a single admin alert.
	nextAt, _ := time.Parse(time.RFC3339, retryRec.GetString("next_sync_at"))
	now = nextAt
	callsBeforeAlert := len(resendMock.Calls())
	finalRes, err := nlService.RetryPendingSyncs(context.Background(), app, 10)
	if err != nil {
		t.Fatal(err)
	}
	if finalRes.Failed != 1 || finalRes.Alerted != 1 {
		t.Fatalf("final retry result = %+v, want failed=1 alerted=1", finalRes)
	}
	retryRec, _ = app.FindRecordById("subscribers", retryRec.Id)
	if retryRec.GetString("status") != "sync_failed" || retryRec.GetString("sync_alerted_at") == "" {
		t.Fatalf("expected sync_failed with sync_alerted_at set, got status=%q alerted=%q",
			retryRec.GetString("status"), retryRec.GetString("sync_alerted_at"))
	}
	alertCalls := 0
	for _, c := range resendMock.Calls()[callsBeforeAlert:] {
		if c.Path == "/emails" && c.Body["subject"] != nil && strings.Contains(c.Body["subject"].(string), "Subscriber sync failed") {
			alertCalls++
		}
	}
	if alertCalls != 1 {
		t.Fatalf("expected 1 admin alert email, got %d", alertCalls)
	}

	// Running retry again must NOT re-process or re-alert sync_failed row.
	if extra, err := nlService.RetryPendingSyncs(context.Background(), app, 10); err != nil || extra.Processed != 0 {
		t.Fatalf("sync_failed row should not be reprocessed: (%+v, %v)", extra, err)
	}

	// 5. Recovery path: a pending_sync subscriber succeeds once Resend recovers.
	resendMock.SetContactsFailure(0, "")
	recoverable := core.NewRecord(subCol)
	recoverable.Set("email", "recover@example.com")
	recoverable.Set("source", "web")
	recoverable.Set("status", "pending_sync")
	recoverable.Set("confirmed_at", now.Format(time.RFC3339))
	recoverable.Set("sync_attempts", 1)
	recoverable.Set("next_sync_at", now.Format(time.RFC3339))
	recoverable.Set("last_sync_error", "temporary outage")
	if err := app.Save(recoverable); err != nil {
		t.Fatal(err)
	}
	recRes, err := nlService.RetryPendingSyncs(context.Background(), app, 10)
	if err != nil || recRes.Succeeded != 1 {
		t.Fatalf("recovery retry = (%+v, %v), want succeeded=1", recRes, err)
	}
	recoverable, _ = app.FindRecordById("subscribers", recoverable.Id)
	if recoverable.GetString("status") != "active" || recoverable.GetInt("sync_attempts") != 0 || recoverable.GetString("last_sync_error") != "" || recoverable.GetString("resend_contact_id") != "contact_123" {
		t.Fatalf("unexpected recovered subscriber state: status=%q attempts=%d err=%q contact=%q",
			recoverable.GetString("status"), recoverable.GetInt("sync_attempts"), recoverable.GetString("last_sync_error"), recoverable.GetString("resend_contact_id"))
	}

	// 6. Missing RESEND_API_KEY gracefully saves pending_confirm without failing.
	t.Setenv("RESEND_API_KEY", "")
	devRec := postJSON("/api/subscribe", "198.51.100.13", `{"email":"localdev@example.com"}`)
	if devRec.Code != http.StatusOK {
		t.Fatalf("local dev subscribe without API key status = %d, want 200: %s", devRec.Code, devRec.Body.String())
	}
	devSub, err := app.FindFirstRecordByFilter("subscribers", "email = 'localdev@example.com'")
	if err != nil || devSub.GetString("status") != "pending_confirm" {
		t.Fatalf("expected pending_confirm in local dev, got (%v, %v)", devSub, err)
	}
}

func TestSubmissionsFlow(t *testing.T) {
	t.Setenv("PUBLIC_ORIGIN", "https://webdavao.org")
	t.Setenv("RESEND_API_KEY", "re_test_key")
	t.Setenv("RESEND_FROM", "webDavao Newsletter <newsletter@webdavao.org>")
	t.Setenv("ADMIN_NOTIFY_EMAIL", "admin@webdavao.org")

	resendMock := newMockResendServer(t)
	renderer := &mockEmailRenderer{}
	nlService := newsletter.NewService(renderer, resendMock.SenderFactory())

	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	registerSubmissions(app, nlService)
	mux := buildTestMux(t, app)

	doSubmit := func(ip, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/submit", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":12345"
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 1. Honeypot silently succeeds without saving.
	hp := doSubmit("203.0.113.1", `{"kind":"project","title":"Spam","url":"https://spam.example","description":"Spam description here","website":"bot"}`)
	if hp.Code != http.StatusCreated {
		t.Fatalf("honeypot submit status = %d, want 201", hp.Code)
	}
	if count, _ := app.CountRecords("submissions"); count != 0 {
		t.Fatalf("honeypot created %d submission records, want 0", count)
	}

	// 2. Invalid URL returns 400.
	badURL := doSubmit("203.0.113.2", `{"kind":"project","title":"Davao Map","url":"ftp://example.com","description":"A local web map for Davao commuters."}`)
	if badURL.Code != http.StatusBadRequest {
		t.Fatalf("invalid URL status = %d, want 400: %s", badURL.Code, badURL.Body.String())
	}

	// 3. Valid project submission saves and notifies admin.
	projRec := doSubmit("203.0.113.3", `{
		"kind":"project",
		"title":"Davao Transit Guide",
		"url":"https://transit.davao.example",
		"locationLabel":"Davao City",
		"description":"Open-source jeepney route explorer built with React and Leaflet.",
		"submitterName":"Juan",
		"submitterEmail":"juan@example.com"
	}`)
	if projRec.Code != http.StatusCreated {
		t.Fatalf("project submit status = %d, want 201: %s", projRec.Code, projRec.Body.String())
	}

	// 4. Valid event submission saves and notifies admin.
	evRec := doSubmit("203.0.113.4", `{
		"kind":"event",
		"title":"Davao Web Meetup #12",
		"url":"https://webdavao.org/events/meetup-12/",
		"locationLabel":"Matina, Davao City",
		"whenLabel":"Jan 18, 2027 · 2:00 PM",
		"description":"Monthly web developer meetup covering TypeScript and local builds."
	}`)
	if evRec.Code != http.StatusCreated {
		t.Fatalf("event submit status = %d, want 201: %s", evRec.Code, evRec.Body.String())
	}

	idea := doSubmit("203.0.113.5", `{
		"kind":"idea",
		"title":"Accessible forms workshop",
		"description":"Build and test a form that works well with a keyboard."
	}`)
	if idea.Code != http.StatusCreated {
		t.Fatalf("idea without a link returned %d, want 201: %s", idea.Code, idea.Body.String())
	}

	for _, invalid := range []string{
		`{"kind":"idea","title":"Accessible forms","url":"ftp://example.com","description":"Learn to build keyboard-friendly forms."}`,
		`{"kind":"event","title":"Web meetup","description":"A meetup about building websites."}`,
		`{"kind":"project","title":"Davao Map","description":"A local web map for Davao commuters."}`,
	} {
		if response := doSubmit("203.0.113.6", invalid); response.Code != http.StatusBadRequest {
			t.Fatalf("invalid link returned %d, want 400: %s", response.Code, response.Body.String())
		}
	}

	if count, _ := app.CountRecords("submissions"); count != 3 {
		t.Fatalf("expected 3 submission records, got %d", count)
	}
	if len(renderer.alertCalls) != 3 {
		t.Fatalf("expected 3 submission alert renders, got %d", len(renderer.alertCalls))
	}
	if alert := renderer.alertCalls[2]; alert.Kind != "idea" || alert.URL != "" {
		t.Fatalf("idea alert = %+v, want idea without a link", alert)
	}
	if len(resendMock.Calls()) != 3 {
		t.Fatalf("expected 3 Resend email calls, got %d", len(resendMock.Calls()))
	}

	recs, err := app.FindAllRecords("submissions")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range recs {
		if !r.GetBool("notified") {
			t.Fatalf("submission %q not marked notified=true", r.GetString("title"))
		}
		if r.GetString("status") != "new" {
			t.Fatalf("submission %q status=%q, want new", r.GetString("title"), r.GetString("status"))
		}
	}
}

func TestBroadcastDoubleSendGuard(t *testing.T) {
	t.Setenv("PUBLIC_ORIGIN", "https://webdavao.org")
	t.Setenv("RESEND_API_KEY", "re_test_key")
	t.Setenv("RESEND_AUDIENCE_ID", "aud_test_123")
	t.Setenv("RESEND_FROM", "webDavao Newsletter <newsletter@webdavao.org>")

	resendMock := newMockResendServer(t)
	renderer := &mockEmailRenderer{}
	nlService := newsletter.NewService(renderer, resendMock.SenderFactory())

	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	registerNewsletterEmail(app, nlService)
	registerAdminNewsletter(app, nlService, nil)
	mux := buildTestMux(t, app)

	// Create superuser for protected admin endpoint.
	suCol, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatal(err)
	}
	su := core.NewRecord(suCol)
	su.SetEmail("admin@webdavao.org")
	su.SetPassword("supersecret123")
	if err := app.Save(su); err != nil {
		t.Fatal(err)
	}
	token, err := su.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}

	issuesCol, err := app.FindCollectionByNameOrId("newsletter_issues")
	if err != nil {
		t.Fatal(err)
	}

	draft := core.NewRecord(issuesCol)
	draft.Set("slug", "issue-draft")
	draft.Set("issue_number", 2)
	draft.Set("title", "Draft Issue")
	draft.Set("summary", "Not ready yet")
	draft.Set("status", "draft")
	if err := app.Save(draft); err != nil {
		t.Fatal(err)
	}

	pub := core.NewRecord(issuesCol)
	pub.Set("slug", "issue-1")
	pub.Set("issue_number", 1)
	pub.Set("title", "First Dispatch")
	pub.Set("summary", "Curated web links and Davao events.")
	pub.Set("intro", "Welcome to the first issue.")
	pub.Set("status", "published")
	pub.Set("published_at", "2026-12-09 10:00:00.000Z")
	if err := app.Save(pub); err != nil {
		t.Fatal(err)
	}

	sendReq := func(slug string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/newsletter/"+slug+"/send", nil)
		req.Header.Set("Authorization", token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 1. Draft issue cannot be broadcast (blocked by preflight).
	draftRec := sendReq("issue-draft")
	if draftRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("draft send status = %d, want 422: %s", draftRec.Code, draftRec.Body.String())
	}
	if len(resendMock.Calls()) != 0 {
		t.Fatalf("draft send made %d Resend calls, want 0", len(resendMock.Calls()))
	}

	// 2. First send of published issue succeeds and sets Resend unsubscribe placeholder.
	firstRec := sendReq("issue-1")
	if firstRec.Code != http.StatusOK {
		t.Fatalf("first send status = %d, want 200: %s", firstRec.Code, firstRec.Body.String())
	}
	if len(renderer.issueCalls) == 0 || renderer.issueCalls[len(renderer.issueCalls)-1].UnsubscribeURL != "{{{RESEND_UNSUBSCRIBE_URL}}}" {
		t.Fatalf("expected UnsubscribeURL placeholder, got %+v", renderer.issueCalls)
	}
	calls := resendMock.Calls()
	if len(calls) != 2 || calls[0].Path != "/broadcasts" || calls[1].Path != "/broadcasts/broadcast_123/send" {
		t.Fatalf("unexpected Resend broadcast calls: %+v", calls)
	}

	updated, err := app.FindRecordById("newsletter_issues", pub.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updated.GetString("resend_broadcast_id") != "broadcast_123" || updated.GetString("sent_at") == "" {
		t.Fatalf("expected resend_broadcast_id and sent_at to be persisted, got id=%q sent_at=%q",
			updated.GetString("resend_broadcast_id"), updated.GetString("sent_at"))
	}

	// 3. Second send returns 422 Unprocessable Entity (already_sent preflight blocker) and makes zero additional Resend calls.
	secondRec := sendReq("issue-1")
	if secondRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("second send status = %d, want 422: %s", secondRec.Code, secondRec.Body.String())
	}
	if len(resendMock.Calls()) != 2 {
		t.Fatalf("second send made extra Resend calls: total=%d, want 2", len(resendMock.Calls()))
	}
}
