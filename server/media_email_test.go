package main

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/filesystem"
)

// 1x1 lossless WebP (RGBA) fixture matching server/internal/media/webp_test.go.
const testTinyWebPBase64 = "UklGRh4AAABXRUJQVlA4TBEAAAAvAAAAAAfQ//73v/+BiOh/AAA="

// 1x1 transparent PNG fixture.
const testTinyPNGBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func TestEmailMediaEndpoint(t *testing.T) {
	app := newTestApp(t)
	registerEmailMedia(app)
	mux := newTestHandler(t, app)

	rawWebP, err := base64.StdEncoding.DecodeString(testTinyWebPBase64)
	if err != nil {
		t.Fatal(err)
	}
	rawPNG, err := base64.StdEncoding.DecodeString(testTinyPNGBase64)
	if err != nil {
		t.Fatal(err)
	}

	eventsCol, err := app.FindCollectionByNameOrId("events")
	if err != nil {
		t.Fatal(err)
	}
	pubEvent := core.NewRecord(eventsCol)
	pubEvent.Set("slug", "webp-event")
	pubEvent.Set("title", "WebP Event")
	pubEvent.Set("status", "scheduled")
	pubEvent.Set("starts_at", "2027-02-01T10:00:00+08:00")
	pubEvent.Set("location_type", "physical")
	pubEvent.Set("published", true)
	webpFile, err := filesystem.NewFileFromBytes(rawWebP, "poster.webp")
	if err != nil {
		t.Fatal(err)
	}
	pubEvent.Set("cover_image", webpFile)
	if err := app.Save(pubEvent); err != nil {
		t.Fatal(err)
	}
	storedWebPName := pubEvent.GetString("cover_image")

	draftEvent := core.NewRecord(eventsCol)
	draftEvent.Set("slug", "draft-event")
	draftEvent.Set("title", "Draft Event")
	draftEvent.Set("status", "scheduled")
	draftEvent.Set("starts_at", "2027-02-02T10:00:00+08:00")
	draftEvent.Set("location_type", "physical")
	draftEvent.Set("published", false)
	draftFile, err := filesystem.NewFileFromBytes(rawPNG, "draft.png")
	if err != nil {
		t.Fatal(err)
	}
	draftEvent.Set("cover_image", draftFile)
	if err := app.Save(draftEvent); err != nil {
		t.Fatal(err)
	}
	storedDraftName := draftEvent.GetString("cover_image")

	issuesCol, err := app.FindCollectionByNameOrId("newsletter_issues")
	if err != nil {
		t.Fatal(err)
	}
	pubIssue := core.NewRecord(issuesCol)
	pubIssue.Set("slug", "media-issue")
	pubIssue.Set("issue_number", 9)
	pubIssue.Set("title", "Media Issue")
	pubIssue.Set("status", "published")
	pngFile, err := filesystem.NewFileFromBytes(rawPNG, "diagram.png")
	if err != nil {
		t.Fatal(err)
	}
	pubIssue.Set("media", []*filesystem.File{pngFile})
	if err := app.Save(pubIssue); err != nil {
		t.Fatal(err)
	}
	storedIssueMedia := pubIssue.GetStringSlice("media")[0]

	// 1. Disallow non-allowlisted collections.
	for _, p := range []string{
		"/api/media/email/submissions/" + pubEvent.Id + "/" + storedWebPName,
		"/api/media/email/_superusers/" + pubEvent.Id + "/avatar.png",
		"/api/media/email/events/" + pubEvent.Id + "/..%2Fsecret.png",
		"/api/media/email/events/" + draftEvent.Id + "/" + storedDraftName,
		"/api/media/email/events/" + pubEvent.Id + "/other.png",
	} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", p, rec.Code)
		}
	}

	// 2. WebP poster converts to valid PNG and caches cleanly on repeat fetch.
	for range 2 {
		req := httptest.NewRequest(http.MethodGet, "/api/media/email/events/"+pubEvent.Id+"/"+storedWebPName, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET webp poster = %d: %s", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
			t.Fatalf("Content-Type = %q, want image/png", ct)
		}
		if _, err := png.Decode(bytes.NewReader(rec.Body.Bytes())); err != nil {
			t.Fatalf("response is not valid PNG: %v", err)
		}
	}

	// 3. Published newsletter_issues PNG passes through.
	req := httptest.NewRequest(http.MethodGet, "/api/media/email/newsletter_issues/"+pubIssue.Id+"/"+storedIssueMedia, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET issue png = %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", ct)
	}
	if _, err := png.Decode(bytes.NewReader(rec.Body.Bytes())); err != nil {
		t.Fatalf("issue media response is not valid PNG: %v", err)
	}
}
