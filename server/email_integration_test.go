package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/nedpals/pbssr/email"
	"github.com/nedpals/pbssr/email/emailtest"
	"github.com/nedpals/pbssr/runtime"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/mail"
	"github.com/webdavao/site/server/internal/newsletter"
)

func triggerServe(app core.App) error {
	r, err := apis.NewRouter(app)
	if err != nil {
		return err
	}
	se := &core.ServeEvent{App: app, Router: r}
	return app.OnServe().Trigger(se, func(e *core.ServeEvent) error {
		_, buildErr := e.Router.BuildMux()
		return buildErr
	})
}

func TestGojaEmailStartupValidation(t *testing.T) {
	distDir := requireBuiltWebDist(t)

	t.Run("built production bundle satisfies required templates", func(t *testing.T) {
		renderer := mail.NewPBSSRRenderer(distDir, false)
		t.Cleanup(func() { _ = renderer.Close() })

		if err := renderer.ValidateTemplates(context.Background()); err != nil {
			t.Fatalf("ValidateTemplates failed on built bundle: %v", err)
		}

		app := newTestApp(t)
		registerEmailValidation(app, renderer)
		if err := triggerServe(app); err != nil {
			t.Fatalf("startup validation failed on built bundle: %v", err)
		}
	})

	t.Run("missing required template fails startup cleanly", func(t *testing.T) {
		incompleteBundle := []byte(`globalThis.__PB_EMAIL__ = {
			list() { return [{ name: "issue" }, { name: "welcome" }]; },
			render() { return { html: "<p>ok</p>", text: "ok", subject: "ok" }; },
		};`)
		renderer := mail.NewPBSSRRendererWithConfig(email.Config{
			Runtime: runtime.Config{Bundle: runtime.BundleBytes("incomplete-email.cjs", incompleteBundle)},
		})
		t.Cleanup(func() { _ = renderer.Close() })

		app := newTestApp(t)
		registerEmailValidation(app, renderer)
		err := triggerServe(app)
		if err == nil {
			t.Fatal("expected startup validation error when submissionAlert template is missing")
		}
		if !errors.Is(err, email.ErrTemplateNotFound) {
			t.Fatalf("expected errors.Is(err, email.ErrTemplateNotFound), got %v", err)
		}
		var notFound *email.TemplateNotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *email.TemplateNotFoundError, got %T: %v", err, err)
		}
		if !slices.Equal(notFound.Missing, []string{"confirmSubscription", "submissionAlert"}) {
			t.Fatalf("Missing = %v, want [confirmSubscription submissionAlert]", notFound.Missing)
		}
		if !slices.Equal(notFound.Available, []string{"issue", "welcome"}) {
			t.Fatalf("Available = %v, want [issue welcome]", notFound.Available)
		}
	})

	t.Run("missing bundle fails startup when Resend is configured", func(t *testing.T) {
		t.Setenv("RESEND_API_KEY", "re_test_key")
		renderer := mail.NewPBSSRRenderer(t.TempDir(), false)
		t.Cleanup(func() { _ = renderer.Close() })

		app := newTestApp(t)
		registerEmailValidation(app, renderer)
		err := triggerServe(app)
		if !errors.Is(err, email.ErrBundleNotFound) {
			t.Fatalf("expected email.ErrBundleNotFound when RESEND_API_KEY is set, got %v", err)
		}
	})

	t.Run("missing bundle without Resend skips validation for API-only dev", func(t *testing.T) {
		t.Setenv("RESEND_API_KEY", "")
		renderer := mail.NewPBSSRRenderer(t.TempDir(), true)
		t.Cleanup(func() { _ = renderer.Close() })

		app := newTestApp(t)
		registerEmailValidation(app, renderer)
		if err := triggerServe(app); err != nil {
			t.Fatalf("expected startup to proceed without RESEND_API_KEY, got %v", err)
		}
	})
}

func TestGojaEmailEndToEndWithFakeResend(t *testing.T) {
	distDir := requireBuiltWebDist(t)
	t.Setenv("PUBLIC_ORIGIN", "https://webdavao.org")
	t.Setenv("RESEND_API_KEY", "re_test_key")
	t.Setenv("RESEND_AUDIENCE_ID", "aud_test_123")
	t.Setenv("RESEND_FROM", "webDavao Newsletter <newsletter@webdavao.org>")
	t.Setenv("ADMIN_NOTIFY_EMAIL", "admin@webdavao.org")

	resendMock := newMockResendServer(t)
	renderer := mail.NewPBSSRRenderer(distDir, false)
	t.Cleanup(func() { _ = renderer.Close() })
	nlService := newsletter.NewService(renderer, resendMock.SenderFactory())

	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatalf("runSeed: %v", err)
	}
	registerEmailValidation(app, renderer)
	registerNewsletterEmail(app, nlService)
	registerAdminNewsletter(app, nlService, nil)
	registerSubmissions(app, nlService)
	mux := newTestHandler(t, app)

	// 1. Double opt-in via POST /api/subscribe -> confirmSubscription -> POST /api/subscribe/confirm -> welcome email.
	subReq := httptest.NewRequest(http.MethodPost, "/api/subscribe", strings.NewReader(`{"email":"Davao.Builder@Example.com","source":"web:home"}`))
	subReq.Header.Set("Content-Type", "application/json")
	subReq.RemoteAddr = "198.51.100.10:12345"
	subRec := httptest.NewRecorder()
	mux.ServeHTTP(subRec, subReq)
	if subRec.Code != http.StatusOK {
		t.Fatalf("subscribe status = %d, want 200: %s", subRec.Code, subRec.Body.String())
	}

	calls := resendMock.Calls()
	if len(calls) != 1 || calls[0].Path != "/emails" {
		t.Fatalf("unexpected Resend calls after subscribe: %+v", calls)
	}
	confirmBody := calls[0].Body
	if got := confirmBody["subject"]; got != "Confirm your subscription to webDavao Newsletter" {
		t.Fatalf("confirm subject = %v", got)
	}
	confirmHTML, _ := confirmBody["html"].(string)
	confirmText, _ := confirmBody["text"].(string)
	assertContainsAll(t, "confirm html", confirmHTML,
		"davao.builder@example.com",
		"Confirm my subscription",
		"48 hours",
		"Davao City, Philippines",
		"/subscribe/confirm?token=",
	)
	assertContainsNone(t, "confirm text", confirmText, "<html", "<div", "<a ")
	tokMatch := regexp.MustCompile(`/subscribe/confirm\?token=([A-Za-z0-9_-]+)`).FindStringSubmatch(confirmHTML)
	if len(tokMatch) != 2 {
		t.Fatalf("could not extract confirmation token from HTML: %s", confirmHTML)
	}

	confirmReq := httptest.NewRequest(http.MethodPost, "/api/subscribe/confirm", strings.NewReader(`{"token":"`+tokMatch[1]+`"}`))
	confirmReq.Header.Set("Content-Type", "application/json")
	confirmReq.RemoteAddr = "198.51.100.10:12345"
	confirmRec := httptest.NewRecorder()
	mux.ServeHTTP(confirmRec, confirmReq)
	if confirmRec.Code != http.StatusOK {
		t.Fatalf("confirm status = %d, want 200: %s", confirmRec.Code, confirmRec.Body.String())
	}

	calls = resendMock.Calls()
	if len(calls) != 3 || calls[1].Path != "/audiences/aud_test_123/contacts" || calls[2].Path != "/emails" {
		t.Fatalf("unexpected Resend calls after confirm: %+v", calls)
	}
	if calls[1].IdempotencyKey == "" {
		t.Fatal("expected Idempotency-Key on AddAudienceContact")
	}
	welcomeBody := calls[2].Body
	if got := welcomeBody["subject"]; got != "Welcome to webDavao Newsletter" {
		t.Fatalf("welcome subject = %v, want Welcome to webDavao Newsletter", got)
	}
	welcomeHTML, _ := welcomeBody["html"].(string)
	welcomeText, _ := welcomeBody["text"].(string)
	assertContainsAll(t, "welcome html", welcomeHTML,
		"davao.builder@example.com",
		"Davao City, Philippines",
		"https://webdavao.org/events",
		"https://webdavao.org/submit",
	)
	assertContainsNone(t, "welcome html excludes sample issue", welcomeHTML,
		"Local-first demos at the Davao Web Meetup (Sample)",
		"issue-01-sample",
	)
	if got := welcomeBody["reply_to"]; got != "hello@webdavao.org" {
		t.Fatalf("welcome reply_to = %v, want hello@webdavao.org", got)
	}
	assertContainsAll(t, "welcome text", strings.ToLower(welcomeText),
		"welcome to webdavao newsletter",
		"davao.builder@example.com",
	)
	assertContainsNone(t, "welcome text", welcomeText, "<html", "<div", "<a ")

	// 2. Submission alert emails (project with URL + idea without URL) -> real Goja bundle -> fake Resend.
	projReq := httptest.NewRequest(http.MethodPost, "/api/submit", strings.NewReader(`{
		"kind": "project",
		"title": "Davao Commuter Map",
		"url": "https://commute.davao.example",
		"locationLabel": "Davao City",
		"description": "Offline-ready jeepney and bus route finder built by Davao engineers.",
		"submitterName": "Mika Santos",
		"submitterEmail": "mika@example.com"
	}`))
	projReq.Header.Set("Content-Type", "application/json")
	projReq.RemoteAddr = "198.51.100.11:12345"
	projRec := httptest.NewRecorder()
	mux.ServeHTTP(projRec, projReq)
	if projRec.Code != http.StatusCreated {
		t.Fatalf("project submit status = %d, want 201: %s", projRec.Code, projRec.Body.String())
	}

	ideaReq := httptest.NewRequest(http.MethodPost, "/api/submit", strings.NewReader(`{
		"kind": "idea",
		"title": "Accessible Forms Workshop",
		"description": "Hands-on session testing keyboard and screen reader behavior on local civic forms."
	}`))
	ideaReq.Header.Set("Content-Type", "application/json")
	ideaReq.RemoteAddr = "198.51.100.12:12345"
	ideaRec := httptest.NewRecorder()
	mux.ServeHTTP(ideaRec, ideaReq)
	if ideaRec.Code != http.StatusCreated {
		t.Fatalf("idea submit status = %d, want 201: %s", ideaRec.Code, ideaRec.Body.String())
	}

	calls = resendMock.Calls()
	if len(calls) != 5 {
		t.Fatalf("expected 5 total Resend calls after confirm + 2 submissions, got %d", len(calls))
	}
	projMail := calls[3].Body
	if got := projMail["subject"]; got != "[webDavao] New project submission: Davao Commuter Map" {
		t.Fatalf("project alert subject = %v", got)
	}
	projHTML, _ := projMail["html"].(string)
	projText, _ := projMail["text"].(string)
	assertContainsAll(t, "project alert html", projHTML,
		"Davao Commuter Map",
		"https://commute.davao.example",
		"Mika Santos",
		"mika@example.com",
		"https://webdavao.org/_/",
	)
	assertContainsAll(t, "project alert text", strings.ToLower(projText),
		"davao commuter map",
		"https://commute.davao.example",
	)
	assertContainsNone(t, "project alert text", projText, "<html", "<a ")

	ideaMail := calls[4].Body
	if got := ideaMail["subject"]; got != "[webDavao] New idea submission: Accessible Forms Workshop" {
		t.Fatalf("idea alert subject = %v", got)
	}
	ideaHTML, _ := ideaMail["html"].(string)
	ideaText, _ := ideaMail["text"].(string)
	assertContainsAll(t, "idea alert html", ideaHTML, "Workshop or talk idea", "Accessible Forms Workshop", "https://webdavao.org/_/")
	assertContainsNone(t, "idea alert html", ideaHTML, `href=""`)
	assertContainsNone(t, "idea alert text", ideaText, "URL:", "<html")

	// 3. Newsletter issue preview (JSON email.Message) & broadcast send -> real Goja bundle -> fake Resend.
	suCol, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatal(err)
	}
	su := core.NewRecord(suCol)
	su.SetEmail("admin-email@webdavao.org")
	su.SetPassword("supersecret123")
	if err := app.Save(su); err != nil {
		t.Fatal(err)
	}
	token, err := su.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}

	previewRec := doRequestWithHeaders(t, mux, http.MethodGet, "/api/admin/newsletter/issue-01-sample/preview-email?format=json", map[string]string{
		"Authorization": token,
	}, http.StatusOK)
	var previewMsg email.Message
	if err := json.Unmarshal(previewRec.Body.Bytes(), &previewMsg); err != nil {
		t.Fatalf("decode preview email.Message: %v", err)
	}
	emailtest.RequireParts(t, previewMsg)
	emailtest.RequireSubject(t, previewMsg, "webDavao Newsletter #01: Local-first demos at the Davao Web Meetup (Sample)")
	emailtest.RequireLink(t, previewMsg, "https://webdavao.org/newsletter/issue-01-sample")
	assertContainsAll(t, "preview html", previewMsg.HTML,
		"Read on the web",
		"SQLite in the browser (Sample)",
		"Davao Jeepney Route Explorer (Sample)",
	)

	// Sample issue preview succeeds, while /send is blocked by preflight (is_sample).
	sampleSendRec := doRequestWithHeaders(t, mux, http.MethodPost, "/api/admin/newsletter/issue-01-sample/send", map[string]string{
		"Authorization": token,
	}, http.StatusUnprocessableEntity)
	assertContainsAll(t, "sample send blocked", sampleSendRec.Body.String(), `"sample_issue"`, "Sample issues cannot be broadcast")

	// Publish a real non-sample issue and verify end-to-end broadcast.
	issuesCol, err := app.FindCollectionByNameOrId("newsletter_issues")
	if err != nil {
		t.Fatal(err)
	}
	eventsCol, err := app.FindCollectionByNameOrId("events")
	if err != nil {
		t.Fatal(err)
	}
	liveEv := core.NewRecord(eventsCol)
	liveEv.Set("slug", "davao-web-live")
	liveEv.Set("title", "Davao Web Live Meetup")
	liveEv.Set("summary", "Monthly Davao web engineering meetup.")
	liveEv.Set("status", "scheduled")
	liveEv.Set("starts_at", "2027-01-20T18:00:00+08:00")
	liveEv.Set("time_zone", "Asia/Manila")
	liveEv.Set("location_type", "physical")
	liveEv.Set("venue_locality", "Davao City")
	liveEv.Set("published", true)
	liveEv.Set("is_sample", false)
	if err := app.Save(liveEv); err != nil {
		t.Fatal(err)
	}
	liveIssue := core.NewRecord(issuesCol)
	liveIssue.Set("slug", "issue-02-live")
	liveIssue.Set("issue_number", 2)
	liveIssue.Set("title", "Davao Web Dispatch Live")
	liveIssue.Set("summary", "Real web engineering links and the January meetup in Davao.")
	liveIssue.Set("status", "published")
	liveIssue.Set("published_at", "2027-01-10T08:00:00Z")
	liveIssue.Set("is_sample", false)
	liveIssue.Set("email_subject", "webDavao #02: Davao Web Dispatch Live")
	liveIssue.Set("blocks", `{"version":1,"blocks":[{"id":"b1","type":"paragraph","children":[{"type":"text","text":"Welcome to the live issue."}]},{"id":"b2","type":"linkCard","kind":"demo","title":"SQLite in the browser","url":"https://sqlite.org/wasm","note":"Offline SQL queries in a worker."}]}`)
	if err := app.Save(liveIssue); err != nil {
		t.Fatal(err)
	}
	ieCol, err := app.FindCollectionByNameOrId("issue_events")
	if err != nil {
		t.Fatal(err)
	}
	ie := core.NewRecord(ieCol)
	ie.Set("issue", liveIssue.Id)
	ie.Set("event", liveEv.Id)
	ie.Set("scope", "davao")
	ie.Set("sort", 0)
	if err := app.Save(ie); err != nil {
		t.Fatal(err)
	}

	sendRec := doRequestWithHeaders(t, mux, http.MethodPost, "/api/admin/newsletter/issue-02-live/send", map[string]string{
		"Authorization": token,
	}, http.StatusOK)
	if !strings.Contains(sendRec.Body.String(), `"broadcastId":"broadcast_123"`) {
		t.Fatalf("unexpected send response: %s", sendRec.Body.String())
	}

	calls = resendMock.Calls()
	if len(calls) != 7 || calls[5].Path != "/broadcasts" || calls[6].Path != "/broadcasts/broadcast_123/send" {
		t.Fatalf("unexpected Resend calls after broadcast: %+v", calls)
	}
	broadcastBody := calls[5].Body
	if got := broadcastBody["subject"]; got != "webDavao #02: Davao Web Dispatch Live" {
		t.Fatalf("broadcast subject = %v", got)
	}
	if got := broadcastBody["reply_to"]; got != "hello@webdavao.org" {
		t.Fatalf("broadcast reply_to = %v, want hello@webdavao.org", got)
	}
	broadcastHTML, _ := broadcastBody["html"].(string)
	broadcastText, _ := broadcastBody["text"].(string)
	assertContainsAll(t, "broadcast html", broadcastHTML,
		"Read on the web",
		"{{{RESEND_UNSUBSCRIBE_URL}}}",
		"https://webdavao.org/newsletter/issue-02-live",
		"https://webdavao.org/events/davao-web-live/",
		"SQLite in the browser",
		"Davao Web Live Meetup",
	)
	assertContainsAll(t, "broadcast text", strings.ToLower(broadcastText),
		"davao web dispatch live",
		"sqlite in the browser",
	)
	assertContainsNone(t, "broadcast text", broadcastText, "<html", "<div", "<a ")
}
