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

	sendRec := doRequestWithHeaders(t, mux, http.MethodPost, "/api/admin/newsletter/issue-01-sample/send", map[string]string{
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
	if got := broadcastBody["subject"]; got != "webDavao Newsletter #01: Local-first demos at the Davao Web Meetup (Sample)" {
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
		"https://webdavao.org/newsletter/issue-01-sample",
		"https://webdavao.org/events/davao-web-meetup-sample/",
		"SQLite in the browser (Sample)",
		"Davao Jeepney Route Explorer (Sample)",
	)
	assertContainsAll(t, "broadcast text", strings.ToLower(broadcastText),
		"local-first demos at the davao web meetup (sample)",
		"sqlite in the browser (sample)",
	)
	assertContainsNone(t, "broadcast text", broadcastText, "<html", "<div", "<a ")
}
