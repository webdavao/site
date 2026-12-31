package adminauth

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	_ "github.com/webdavao/site/server/migrations"
)

func newAuthTestApp(t *testing.T) core.App {
	t.Helper()
	app := core.NewBaseApp(core.BaseAppConfig{
		DataDir: filepath.Join(t.TempDir(), "pb_data"),
	})
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = app.ResetBootstrapState()
	})
	return app
}

func createTestSuperuser(t *testing.T, app core.App, email, password string) *core.Record {
	t.Helper()
	col, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatal(err)
	}
	rec := core.NewRecord(col)
	rec.SetEmail(email)
	rec.SetPassword(password)
	if err := app.Save(rec); err != nil {
		t.Fatal(err)
	}
	return rec
}

func TestLoginAndLogoutCookies(t *testing.T) {
	app := newAuthTestApp(t)
	createTestSuperuser(t, app, "Admin@WebDavao.org", "supersecret123")

	// Wrong password fails.
	if _, _, err := Login(app, "admin@webdavao.org", "wrongpass", true); err == nil {
		t.Fatal("expected error for wrong password")
	}

	// Unknown email fails.
	if _, _, err := Login(app, "nobody@webdavao.org", "supersecret123", true); err == nil {
		t.Fatal("expected error for unknown email")
	}

	// Valid login returns HttpOnly Secure SameSite=Lax cookie.
	cookie, info, err := Login(app, "admin@webdavao.org", "supersecret123", true)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if cookie.Name != CookieName || cookie.Value == "" {
		t.Fatalf("unexpected cookie: %+v", cookie)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatalf("cookie flags mismatch: %+v", cookie)
	}
	if !strings.EqualFold(info.Email, "admin@webdavao.org") || info.ID == "" {
		t.Fatalf("unexpected SuperuserInfo: %+v", info)
	}

	// Dev (non-HTTPS) cookie omits Secure.
	devCookie, _, err := Login(app, "admin@webdavao.org", "supersecret123", false)
	if err != nil {
		t.Fatalf("dev Login failed: %v", err)
	}
	if devCookie.Secure {
		t.Fatal("expected Secure=false for non-HTTPS origin")
	}

	// Logout clears cookie.
	out := Logout(true)
	if out.Name != CookieName || out.Value != "" || out.MaxAge >= 0 || !out.HttpOnly || !out.Secure {
		t.Fatalf("unexpected logout cookie: %+v", out)
	}
}

func TestAuthenticateAndCSRFValidation(t *testing.T) {
	t.Setenv("PUBLIC_ORIGIN", "https://webdavao.org")
	app := newAuthTestApp(t)
	su := createTestSuperuser(t, app, "admin@webdavao.org", "supersecret123")
	cookie, _, err := Login(app, "admin@webdavao.org", "supersecret123", true)
	if err != nil {
		t.Fatal(err)
	}
	rawToken, err := su.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}

	makeEvent := func(method, host string, headers map[string]string, c *http.Cookie) *core.RequestEvent {
		req := httptest.NewRequest(method, "https://"+host+"/api/admin/newsletter/issues", nil)
		req.Host = host
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		if c != nil {
			req.AddCookie(c)
		}
		return &core.RequestEvent{
			App:     app,
			Request: req,
		}
	}

	// Bearer token accepted with or without Bearer prefix.
	for _, hdr := range []string{"Bearer " + rawToken, rawToken} {
		re := makeEvent(http.MethodPost, "webdavao.org", map[string]string{"Authorization": hdr}, nil)
		rec, method, authErr := AuthenticateRequest(re)
		if authErr != nil || method != AuthMethodBearer || rec.Id != su.Id {
			t.Fatalf("bearer auth failed for %q: rec=%v method=%q err=%v", hdr, rec, method, authErr)
		}
	}

	// Missing auth rejected.
	re := makeEvent(http.MethodGet, "webdavao.org", nil, nil)
	if _, _, authErr := AuthenticateRequest(re); authErr == nil {
		t.Fatal("expected error for missing auth")
	}

	// Cookie safe GET skips CSRF.
	re = makeEvent(http.MethodGet, "webdavao.org", nil, &cookie)
	if _, method, authErr := AuthenticateRequest(re); authErr != nil || method != AuthMethodCookie {
		t.Fatalf("cookie GET failed: method=%q err=%v", method, authErr)
	}
	if err := ValidateCSRF(re); err != nil {
		t.Fatalf("safe GET should skip CSRF: %v", err)
	}

	// Cookie POST missing X-WebDavao-Admin header fails CSRF.
	re = makeEvent(http.MethodPost, "webdavao.org", map[string]string{"Origin": "https://webdavao.org"}, &cookie)
	if err := ValidateCSRF(re); err == nil {
		t.Fatal("expected CSRF error when X-WebDavao-Admin is missing")
	}

	// Cookie POST with wrong Origin fails CSRF.
	re = makeEvent(http.MethodPost, "webdavao.org", map[string]string{
		CSRFHeader: CSRFHeaderValue,
		"Origin":   "https://evil.example",
	}, &cookie)
	if err := ValidateCSRF(re); err == nil {
		t.Fatal("expected CSRF error for mismatched Origin")
	}

	// Cookie POST with Origin: null fails CSRF.
	re = makeEvent(http.MethodPost, "webdavao.org", map[string]string{
		CSRFHeader: CSRFHeaderValue,
		"Origin":   "null",
	}, &cookie)
	if err := ValidateCSRF(re); err == nil {
		t.Fatal("expected CSRF error for Origin: null")
	}

	// Cookie POST matching PUBLIC_ORIGIN succeeds.
	re = makeEvent(http.MethodPost, "webdavao.org", map[string]string{
		CSRFHeader: CSRFHeaderValue,
		"Origin":   "https://webdavao.org",
	}, &cookie)
	if err := ValidateCSRF(re); err != nil {
		t.Fatalf("expected CSRF pass for matching PUBLIC_ORIGIN, got %v", err)
	}

	// Cookie POST matching PUBLIC_ORIGIN with explicit default :443 port succeeds.
	re = makeEvent(http.MethodPost, "webdavao.org", map[string]string{
		CSRFHeader: CSRFHeaderValue,
		"Origin":   "https://webdavao.org:443",
	}, &cookie)
	if err := ValidateCSRF(re); err != nil {
		t.Fatalf("expected CSRF pass for default port :443, got %v", err)
	}

	// Cookie POST matching Referer when Origin absent succeeds.
	re = makeEvent(http.MethodPatch, "webdavao.org", map[string]string{
		CSRFHeader: CSRFHeaderValue,
		"Referer":  "https://webdavao.org/admin/newsletter",
	}, &cookie)
	if err := ValidateCSRF(re); err != nil {
		t.Fatalf("expected CSRF pass for matching Referer, got %v", err)
	}

	// Local dev host allowed when Origin matches localhost request host.
	re = makeEvent(http.MethodPost, "127.0.0.1:8090", map[string]string{
		CSRFHeader: CSRFHeaderValue,
		"Origin":   "http://127.0.0.1:8090",
	}, &cookie)
	if err := ValidateCSRF(re); err != nil {
		t.Fatalf("expected CSRF pass for local dev host, got %v", err)
	}
}
