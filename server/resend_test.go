package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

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
	Method string
	Path   string
	Body   map[string]any
}

type mockResendServer struct {
	server *httptest.Server
	mu     sync.Mutex
	calls  []recordedResendCall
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
			Method: r.Method,
			Path:   r.URL.Path,
			Body:   body,
		})
		m.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/contacts"):
			_, _ = w.Write([]byte(`{"id":"contact_123"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/emails":
			_, _ = w.Write([]byte(`{"id":"email_123"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/broadcasts":
			_, _ = w.Write([]byte(`{"id":"broadcast_123"}`))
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

func TestSubscribeFlowHoneypotValidationAndRateLimit(t *testing.T) {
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
	mux := buildTestMux(t, app)

	doSubscribe := func(ip, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/subscribe", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":12345"
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 1. Honeypot silently succeeds without DB write or Resend call.
	honeypotRec := doSubscribe("198.51.100.1", `{"email":"bot@example.com","website":"https://spam.example"}`)
	if honeypotRec.Code != http.StatusOK {
		t.Fatalf("honeypot status = %d, want 200: %s", honeypotRec.Code, honeypotRec.Body.String())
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

	// 3. Valid email creates subscriber, adds to Resend audience, and sends welcome email.
	okRec := doSubscribe("198.51.100.3", `{"email":"Builder@Example.COM"}`)
	if okRec.Code != http.StatusOK {
		t.Fatalf("valid subscribe status = %d, want 200: %s", okRec.Code, okRec.Body.String())
	}
	sub, err := app.FindFirstRecordByFilter("subscribers", "email = 'builder@example.com'")
	if err != nil {
		t.Fatalf("expected subscriber record: %v", err)
	}
	if sub.GetString("status") != "active" || sub.GetString("resend_contact_id") != "contact_123" {
		t.Fatalf("unexpected subscriber state: status=%q contact=%q", sub.GetString("status"), sub.GetString("resend_contact_id"))
	}
	calls := resendMock.Calls()
	if len(calls) != 2 {
		t.Fatalf("expected 2 Resend calls (contact + welcome email), got %d", len(calls))
	}
	if calls[0].Path != "/audiences/aud_test_123/contacts" || calls[1].Path != "/emails" {
		t.Fatalf("unexpected Resend paths: %+v", calls)
	}
	if calls[1].Body["reply_to"] != "hello@webdavao.org" {
		t.Fatalf("expected reply_to hello@webdavao.org on welcome email, got %v", calls[1].Body["reply_to"])
	}
	if len(renderer.welcomeCalls) != 1 {
		t.Fatalf("expected 1 welcome render, got %d", len(renderer.welcomeCalls))
	}
	if renderer.welcomeCalls[0].LatestIssue != nil {
		t.Fatalf("expected nil LatestIssue when no non-sample issue exists, got %+v", renderer.welcomeCalls[0].LatestIssue)
	}

	// 4. Duplicate active email returns 200 without sending duplicate welcome email.
	dupRec := doSubscribe("198.51.100.3", `{"email":"builder@example.com"}`)
	if dupRec.Code != http.StatusOK {
		t.Fatalf("duplicate subscribe status = %d, want 200", dupRec.Code)
	}
	if len(renderer.welcomeCalls) != 1 {
		t.Fatalf("duplicate active subscribe sent extra welcome email: %d", len(renderer.welcomeCalls))
	}

	// 5. Rate limit: 6th request from same IP within window returns 429.
	for i := 0; i < 3; i++ {
		r := doSubscribe("198.51.100.3", `{"email":"another@example.com"}`)
		if r.Code != http.StatusOK {
			t.Fatalf("subscribe #%d status = %d, want 200", i+3, r.Code)
		}
	}
	limitedRec := doSubscribe("198.51.100.3", `{"email":"sixth@example.com"}`)
	if limitedRec.Code != http.StatusTooManyRequests {
		t.Fatalf("6th request status = %d, want 429: %s", limitedRec.Code, limitedRec.Body.String())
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

	// 1. Draft issue cannot be broadcast.
	draftRec := sendReq("issue-draft")
	if draftRec.Code != http.StatusBadRequest {
		t.Fatalf("draft send status = %d, want 400: %s", draftRec.Code, draftRec.Body.String())
	}
	if len(resendMock.Calls()) != 0 {
		t.Fatalf("draft send made %d Resend calls, want 0", len(resendMock.Calls()))
	}

	// 2. First send of published issue succeeds and sets Resend unsubscribe placeholder.
	firstRec := sendReq("issue-1")
	if firstRec.Code != http.StatusOK {
		t.Fatalf("first send status = %d, want 200: %s", firstRec.Code, firstRec.Body.String())
	}
	if len(renderer.issueCalls) != 1 || renderer.issueCalls[0].UnsubscribeURL != "{{{RESEND_UNSUBSCRIBE_URL}}}" {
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

	// 3. Second send returns 409 Conflict and makes zero additional Resend calls.
	secondRec := sendReq("issue-1")
	if secondRec.Code != http.StatusConflict {
		t.Fatalf("second send status = %d, want 409: %s", secondRec.Code, secondRec.Body.String())
	}
	if len(resendMock.Calls()) != 2 {
		t.Fatalf("second send made extra Resend calls: total=%d, want 2", len(resendMock.Calls()))
	}
}
