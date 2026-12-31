package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRouteMatcherConsumerPolicy(t *testing.T) {
	cases := []struct {
		method string
		path   string
		query  string
		want   bool
	}{
		{http.MethodGet, "/api/site/info", "", true},
		{http.MethodGet, "/api/site/home", "", true},
		{http.MethodGet, "/api/site/issues", "", true},
		{http.MethodGet, "/api/site/events", "", true},
		{http.MethodGet, "/api/site/issues/december", "", true},
		{http.MethodGet, "/api/site/events/meetup", "page=1", true},
		{http.MethodPost, "/api/site/info", "", false},
		{http.MethodHead, "/api/site/home", "", false},
		{http.MethodPost, "/api/site/issues/december", "", false},
		{http.MethodGet, "/api/site/issues/", "", false},
		{http.MethodGet, "/api/site/issues/.", "", false},
		{http.MethodGet, "/api/site/issues/..", "", false},
		{http.MethodGet, "/api/site/events/a/b", "", false},
		{http.MethodGet, "/api/site/other", "", false},
		{http.MethodGet, "/api/subscribe", "", false},
		{http.MethodGet, "/api/submit", "", false},
	}
	for _, tc := range cases {
		req := &http.Request{Method: tc.method, URL: &url.URL{Path: tc.path, RawQuery: tc.query}}
		if got := allowSiteSSRFetch(req); got != tc.want {
			t.Errorf("%s %s?%s: allowSiteSSRFetch = %v, want %v", tc.method, tc.path, tc.query, got, tc.want)
		}
	}
	for _, raw := range []string{"/bad%2fpath", "/malformed%zz"} {
		req := &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "/api/site/issues/december", RawPath: raw}}
		if allowSiteSSRFetch(req) {
			t.Errorf("accepted RawPath %q", raw)
		}
	}
	if allowSiteSSRFetch(nil) || allowSiteSSRFetch(&http.Request{Method: http.MethodGet}) {
		t.Error("accepted nil request or nil URL")
	}
}

func TestSiteCacheRoutes(t *testing.T) {
	allow := siteCacheConfig().Allow
	for _, path := range []string{
		"/", "/events", "/events/", "/events/meetup", "/events/meetup/",
		"/newsletter", "/newsletter/", "/newsletter/issue", "/newsletter/issue/", "/tools/patterns",
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			if !allow(httptest.NewRequest(method, path, nil)) {
				t.Errorf("expected cache eligibility for %s %s", method, path)
			}
		}
	}
	for _, path := range []string{
		"/?", "/?headOnly=1", "/events/%61", "/events/a%2Fb", "/events/a/b",
		"/newsletter/issue/edit", "/tools/patterns/", "/submit", "/subscribe/confirm", "/api/site/home", "/api/subscribe/confirm",
	} {
		if allow(httptest.NewRequest(http.MethodGet, path, nil)) {
			t.Errorf("unexpected cache eligibility for GET %s", path)
		}
	}
	if allow(httptest.NewRequest(http.MethodPost, "/events", nil)) {
		t.Error("unexpected cache eligibility for POST /events")
	}
}

func stubSiteDir(t *testing.T, bundle string) string {
	t.Helper()
	dir := t.TempDir()
	for _, subdir := range []string{"client", "server", "server/ssr"} {
		if err := os.Mkdir(filepath.Join(dir, subdir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range map[string]string{
		"client/index.html":              "<html>webdavao shell</html>",
		"server/ssr/entry-server.cjs":    bundle,
		"server/ssr/pbssr-manifest.json": `{"version":2,"kind":"ssr","entry":"server/ssr/entry-server.cjs","global":"__PB_SSR__","template":"client/index.html","clientDir":"client"}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestStaticRoutingPreservesSSRResponses(t *testing.T) {
	dir := stubSiteDir(t, `globalThis.__PB_SSR__ = {fetch(req) {
		  const path = new URL(req.url).pathname;
		  switch (path) {
		    case '/events/unavailable': return new Response('event unavailable', {status: 503});
		    case '/events/old': return Response.redirect('https://webdavao.org/events', 302);
		    case '/newsletter/missing': return new Response('issue missing', {status: 404});
		  }
		  return new Response('SSR: ' + path, {headers: {'Content-Type': 'text/html'}});
		}};`)
	app := newTestApp(t)
	registerSEO(app)
	registerStatic(app, dir)
	handler := newTestHandler(t, app)
	for _, tc := range []struct {
		path, body, location string
		status               int
	}{
		{"/events", "SSR: /events", "", 200},
		{"/events/unavailable", "event unavailable", "", 503},
		{"/events/old", "", "https://webdavao.org/events", 302},
		{"/newsletter/missing", "issue missing", "", 404},
		{"/api/unknown", `"status":404`, "", 404},
		{"/missing.js", `"status":404`, "", 404},
		{"/index.html", "<html>webdavao shell</html>", "", 200},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := doRequest(t, handler, http.MethodGet, tc.path, tc.status)
			if !strings.Contains(w.Body.String(), tc.body) || w.Header().Get("Location") != tc.location {
				t.Fatalf("body = %q, Location = %q", w.Body.String(), w.Header().Get("Location"))
			}
		})
	}
}

func TestProductionEmailPreviewExcluded(t *testing.T) {
	dir := filepath.Join("..", "web", "dist")
	if _, err := os.Stat(filepath.Join(dir, "client", "index.html")); os.IsNotExist(err) {
		t.Skip("web/dist/client/index.html not built; run pnpm --dir web build")
	} else if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dir, "server", "email", "entry-email.cjs")); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		t.Fatalf("expected a built server-only email entry, got %v, %v", info, err)
	}

	app := newTestApp(t)
	registerStatic(app, dir)
	handler := newTestHandler(t, app)
	doRequest(t, handler, http.MethodGet, "/index.html", http.StatusOK)
	for _, path := range []string{
		"/__emails", "/__emails/welcome", "/__emails/welcome?format=json",
		"/__emails/welcome?format=text", "/__emails/welcome?format=html",
		"/entry-email.cjs", "/server/entry-email.cjs", "/server/entry-email.cjs.map",
		"/server/email/entry-email.cjs", "/server/email/entry-email.cjs.map", "/server/email/pbssr-manifest.json",
		"/server/ssr/entry-server.cjs", "/server/ssr/pbssr-manifest.json",
	} {
		t.Run(path, func(t *testing.T) {
			w := doRequest(t, handler, http.MethodGet, path, http.StatusNotFound)
			if subject := w.Header().Get("X-Email-Subject"); subject != "" {
				t.Fatalf("unexpected email subject %q", subject)
			}
			for _, marker := range []string{"Email Previews", "__PB_EMAIL__", "dev@davao.example"} {
				if strings.Contains(w.Body.String(), marker) {
					t.Errorf("response contains email preview marker %q", marker)
				}
			}
		})
	}
}
