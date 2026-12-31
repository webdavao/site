package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/adminauth"
	"github.com/webdavao/site/server/internal/mail"
	"github.com/webdavao/site/server/internal/newsletter"
	"github.com/webdavao/site/server/internal/openajang"
)

func TestAdminNewsletterAPIWorkflow(t *testing.T) {
	t.Setenv("PUBLIC_ORIGIN", "https://webdavao.org")
	t.Setenv("RESEND_API_KEY", "re_test_key")
	t.Setenv("RESEND_AUDIENCE_ID", "aud_test_123")
	t.Setenv("RESEND_FROM", "webDavao Newsletter <newsletter@webdavao.org>")

	resendMock := newMockResendServer(t)
	renderer := &mockEmailRenderer{}
	nlService := newsletter.NewService(renderer, resendMock.SenderFactory())
	var openAjangURL string
	openAjangSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/event.json":
			w.Header().Set("Content-Type", "application/vnd.openajang+json")
			_, _ = w.Write([]byte(`{
				"openajang": "0.1",
				"type": "event",
				"title": "Davao Rust Night",
				"url": "` + openAjangURL + `/event.html",
				"starts_at": "2027-02-15T18:00:00+08:00",
				"time_zone": "Asia/Manila",
				"location": { "type": "physical", "physical": { "name": "Davao Hub", "address": { "locality": "Davao City" } } },
				"organizer": { "name": "Davao Rust" }
			}`))
		case "/event.html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head>
				<link rel="canonical" href="` + openAjangURL + `/event.html">
				<link rel="alternate" type="application/vnd.openajang+json" href="/event.json">
			</head><body>Davao Rust Night</body></html>`))
		case "/events.atom":
			w.Header().Set("Content-Type", "application/atom+xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Davao Events Feed</title>
  <entry>
    <id>` + openAjangURL + `/event.html</id>
    <title>Davao Rust Night</title>
    <updated>2027-01-15T00:00:00Z</updated>
    <link rel="alternate" type="application/vnd.openajang+json" href="/event.json"/>
    <link rel="alternate" type="text/html" href="/event.html"/>
    <summary>Monthly Rust meetup in Davao.</summary>
  </entry>
</feed>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer openAjangSrv.Close()
	openAjangURL = openAjangSrv.URL

	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatal(err)
	}
	suCol, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatal(err)
	}
	su := core.NewRecord(suCol)
	su.SetEmail("editor@webdavao.org")
	su.SetPassword("supersecret123")
	if err := app.Save(su); err != nil {
		t.Fatal(err)
	}

	registerSEO(app)
	registerEmailMedia(app)
	registerNewsletterEmail(app, nlService)
	registerAdminNewsletter(app, nlService, &openajang.Resolver{AllowHTTP: true})
	registerSubmissions(app, nlService)
	mux := newTestHandler(t, app)

	// 1. robots.txt disallows /admin (exact and subpaths).
	robots := doRequest(t, mux, http.MethodGet, "/robots.txt", http.StatusOK)
	if !strings.Contains(robots.Body.String(), "Disallow: /admin\n") {
		t.Fatalf("expected Disallow: /admin in robots.txt: %s", robots.Body.String())
	}

	// 2. Unauthenticated access rejected with 401.
	unauth := httptest.NewRequest(http.MethodGet, "/api/admin/newsletter/issues", nil)
	unauthRec := httptest.NewRecorder()
	mux.ServeHTTP(unauthRec, unauth)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /issues unauth = %d, want 401", unauthRec.Code)
	}

	// 3. Login sets HttpOnly Secure SameSite=Lax cookie.
	loginReq := httptest.NewRequest(http.MethodPost, "/api/admin/auth/login", strings.NewReader(`{"email":"editor@webdavao.org","password":"supersecret123"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	mux.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status = %d: %s", loginRec.Code, loginRec.Body.String())
	}
	var sessionCookie *http.Cookie
	for _, c := range loginRec.Result().Cookies() {
		if c.Name == adminauth.CookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil || !sessionCookie.HttpOnly || !sessionCookie.Secure {
		t.Fatalf("missing or insecure session cookie: %+v", sessionCookie)
	}

	doCookie := func(method, path string, body string, csrf bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(sessionCookie)
		if csrf {
			req.Header.Set(adminauth.CSRFHeader, adminauth.CSRFHeaderValue)
			req.Header.Set("Origin", "https://webdavao.org")
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 4. CSRF rejected on mutating request without X-WebDavao-Admin header.
	csrfRec := doCookie(http.MethodPost, "/api/admin/newsletter/issues", `{"title":"Blocked"}`, false)
	if csrfRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on missing CSRF header, got %d", csrfRec.Code)
	}

	// 5. Create draft issue with valid CSRF.
	createRec := doCookie(http.MethodPost, "/api/admin/newsletter/issues", `{"title":"Draft Two"}`, true)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create draft = %d: %s", createRec.Code, createRec.Body.String())
	}
	var created adminIssuePayload
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Slug != "issue-02" || created.IssueNumber != 2 || created.Status != "draft" {
		t.Fatalf("unexpected created draft: %+v", created)
	}

	// 6. Upload PNG media to draft issue and verify draft superuser preview access.
	rawPNG, _ := base64.StdEncoding.DecodeString(testTinyPNGBase64)
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	part, err := mw.CreateFormFile("file", "diagram.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(part, bytes.NewReader(rawPNG)); err != nil {
		t.Fatal(err)
	}
	_ = mw.Close()

	upReq := httptest.NewRequest(http.MethodPost, "/api/admin/newsletter/issues/"+created.ID+"/media", &mpBuf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upReq.AddCookie(sessionCookie)
	upReq.Header.Set(adminauth.CSRFHeader, adminauth.CSRFHeaderValue)
	upReq.Header.Set("Origin", "https://webdavao.org")
	upRec := httptest.NewRecorder()
	mux.ServeHTTP(upRec, upReq)
	if upRec.Code != http.StatusCreated {
		t.Fatalf("upload media = %d: %s", upRec.Code, upRec.Body.String())
	}
	var upResp struct {
		Filename string `json:"filename"`
		EmailURL string `json:"emailUrl"`
	}
	if err := json.Unmarshal(upRec.Body.Bytes(), &upResp); err != nil {
		t.Fatal(err)
	}

	// Unauthenticated fetch to draft email media returns 404.
	draftAnon := httptest.NewRequest(http.MethodGet, upResp.EmailURL, nil)
	draftAnonRec := httptest.NewRecorder()
	mux.ServeHTTP(draftAnonRec, draftAnon)
	if draftAnonRec.Code != http.StatusNotFound {
		t.Fatalf("anon draft media = %d, want 404", draftAnonRec.Code)
	}

	// Superuser cookie fetch to draft email media returns 200 private, no-store.
	draftAuth := httptest.NewRequest(http.MethodGet, upResp.EmailURL, nil)
	draftAuth.AddCookie(sessionCookie)
	draftAuthRec := httptest.NewRecorder()
	mux.ServeHTTP(draftAuthRec, draftAuth)
	if draftAuthRec.Code != http.StatusOK || !strings.Contains(draftAuthRec.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("superuser draft media = %d Cache-Control=%q", draftAuthRec.Code, draftAuthRec.Header().Get("Cache-Control"))
	}

	// 7. PATCH draft to reference uploaded image, then verify deleting referenced media is blocked (409).
	patchBody := `{"summary":"Summary text","blocks":null,"document":{"version":1,"blocks":[{"id":"img1","type":"image","mediaFile":"` + upResp.Filename + `","alt":"Architecture diagram"}]}}`
	patchRec := doCookie(http.MethodPatch, "/api/admin/newsletter/issues/"+created.ID, patchBody, true)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("patch draft = %d: %s", patchRec.Code, patchRec.Body.String())
	}
	delBlocked := doCookie(http.MethodDelete, "/api/admin/newsletter/issues/"+created.ID+"/media/"+upResp.Filename, "", true)
	if delBlocked.Code != http.StatusConflict {
		t.Fatalf("delete in-use media = %d, want 409: %s", delBlocked.Code, delBlocked.Body.String())
	}

	// 8. Import OpenAjang event directly from JSON, from HTML discovery, and from Atom feed.
	importRec := doCookie(http.MethodPost, "/api/admin/newsletter/import-openajang", `{"url":"`+openAjangSrv.URL+`/event.json"}`, true)
	if importRec.Code != http.StatusOK || !strings.Contains(importRec.Body.String(), `"kind":"event"`) || !strings.Contains(importRec.Body.String(), "Davao Rust Night") {
		t.Fatalf("import-openajang json = %d: %s", importRec.Code, importRec.Body.String())
	}
	htmlImportRec := doCookie(http.MethodPost, "/api/admin/newsletter/import-openajang", `{"url":"`+openAjangSrv.URL+`/event.html"}`, true)
	if htmlImportRec.Code != http.StatusOK || !strings.Contains(htmlImportRec.Body.String(), `"kind":"event"`) || !strings.Contains(htmlImportRec.Body.String(), "Davao Rust Night") {
		t.Fatalf("import-openajang html = %d: %s", htmlImportRec.Code, htmlImportRec.Body.String())
	}
	atomImportRec := doCookie(http.MethodPost, "/api/admin/newsletter/import-openajang", `{"url":"`+openAjangSrv.URL+`/events.atom"}`, true)
	if atomImportRec.Code != http.StatusOK || !strings.Contains(atomImportRec.Body.String(), `"kind":"feed"`) || !strings.Contains(atomImportRec.Body.String(), "Davao Events Feed") {
		t.Fatalf("import-openajang atom = %d: %s", atomImportRec.Code, atomImportRec.Body.String())
	}
	// Blocked IP error must be sanitized (no internal IP/dial leakage).
	blockedRec := doCookie(http.MethodPost, "/api/admin/newsletter/import-openajang", `{"url":"https://169.254.169.254/latest/meta-data/"}`, true)
	if blockedRec.Code != http.StatusBadRequest || strings.Contains(blockedRec.Body.String(), "169.254.169.254") || strings.Contains(blockedRec.Body.String(), "dial") {
		t.Fatalf("blocked import-openajang leaked internals or wrong status = %d: %s", blockedRec.Code, blockedRec.Body.String())
	}

	// 9. Submission promotion to linkCard.
	subCol, _ := app.FindCollectionByNameOrId("submissions")
	subRec := core.NewRecord(subCol)
	subRec.Set("kind", "project")
	subRec.Set("title", "Davao Transit App")
	subRec.Set("url", "https://transit.davao.example")
	subRec.Set("description", "Community jeepney route explorer.")
	subRec.Set("status", "new")
	if err := app.Save(subRec); err != nil {
		t.Fatal(err)
	}
	promoRec := doCookie(http.MethodPost, "/api/admin/newsletter/submissions/"+subRec.Id+"/promote", `{"target":"linkCard","issueId":"`+created.ID+`"}`, true)
	if promoRec.Code != http.StatusOK || !strings.Contains(promoRec.Body.String(), `"promotedRef":"issue:issue-02"`) {
		t.Fatalf("promote submission = %d: %s", promoRec.Code, promoRec.Body.String())
	}
	// Double-promoting the same submission returns 409 Conflict.
	dupPromo := doCookie(http.MethodPost, "/api/admin/newsletter/submissions/"+subRec.Id+"/promote", `{"target":"linkCard","issueId":"`+created.ID+`"}`, true)
	if dupPromo.Code != http.StatusConflict {
		t.Fatalf("double promote submission = %d, want 409: %s", dupPromo.Code, dupPromo.Body.String())
	}

	// 10. Settings update rejects dotless reply-to email and persists valid updates.
	badSettings := doCookie(http.MethodPatch, "/api/admin/newsletter/settings", `{
		"cadenceAdjective": "biweekly",
		"scheduleSentence": "We send one email every two weeks.",
		"senderLocation": "Davao City, Philippines",
		"replyToEmail": "team@localhost",
		"noticeVersion": "2027-01"
	}`, true)
	if badSettings.Code != http.StatusBadRequest {
		t.Fatalf("bad replyToEmail settings = %d, want 400: %s", badSettings.Code, badSettings.Body.String())
	}
	settingsRec := doCookie(http.MethodPatch, "/api/admin/newsletter/settings", `{
		"cadenceAdjective": "biweekly",
		"scheduleSentence": "We send one email every two weeks.",
		"senderLocation": "Davao City, Philippines",
		"replyToEmail": "team@webdavao.org",
		"noticeVersion": "2027-01"
	}`, true)
	if settingsRec.Code != http.StatusOK || !strings.Contains(settingsRec.Body.String(), `"cadenceAdjective":"biweekly"`) {
		t.Fatalf("patch settings = %d: %s", settingsRec.Code, settingsRec.Body.String())
	}

	// 11. Send requires matching confirmSlug and blocks draft issues with 422.
	noConfirm := doCookie(http.MethodPost, "/api/admin/newsletter/issues/"+created.ID+"/send", `{}`, true)
	if noConfirm.Code != http.StatusBadRequest {
		t.Fatalf("send without confirmation = %d, want 400", noConfirm.Code)
	}
	draftBlocked := doCookie(http.MethodPost, "/api/admin/newsletter/issues/"+created.ID+"/send", `{"confirmSlug":"issue-02"}`, true)
	if draftBlocked.Code != http.StatusUnprocessableEntity {
		t.Fatalf("send draft issue = %d, want 422: %s", draftBlocked.Code, draftBlocked.Body.String())
	}

	// 12. Reconcile clears needs_reconciliation when Resend reports draft.
	issueRec, err := app.FindRecordById("newsletter_issues", created.ID)
	if err != nil {
		t.Fatal(err)
	}
	issueRec.Set("resend_broadcast_id", "broadcast_draft_1")
	issueRec.Set("send_state", "needs_reconciliation")
	if err := app.Save(issueRec); err != nil {
		t.Fatal(err)
	}
	resendMock.SetGetBroadcastStatus(mail.BroadcastStatus{ID: "broadcast_draft_1", Status: "draft"})
	reconcileRec := doCookie(http.MethodPost, "/api/admin/newsletter/issues/"+created.ID+"/reconcile", `{}`, true)
	if reconcileRec.Code != http.StatusOK || !strings.Contains(reconcileRec.Body.String(), `"cleared":true`) {
		t.Fatalf("reconcile = %d: %s", reconcileRec.Code, reconcileRec.Body.String())
	}

	// 13. URL-less idea promotes cleanly as callout; linkCard rejects URL-less submission.
	ideaRec := core.NewRecord(subCol)
	ideaRec.Set("kind", "idea")
	ideaRec.Set("title", "CSS Grid Workshop Idea")
	ideaRec.Set("url", "")
	ideaRec.Set("description", "A hands-on evening session covering subgrid and container queries.")
	ideaRec.Set("submitter_name", "Alex")
	ideaRec.Set("submitter_email", "alex@davao.example")
	ideaRec.Set("status", "new")
	if err := app.Save(ideaRec); err != nil {
		t.Fatal(err)
	}
	badLinkPromo := doCookie(http.MethodPost, "/api/admin/newsletter/submissions/"+ideaRec.Id+"/promote", `{"target":"linkCard","issueId":"`+created.ID+`"}`, true)
	if badLinkPromo.Code != http.StatusBadRequest {
		t.Fatalf("promote URL-less idea as linkCard = %d, want 400: %s", badLinkPromo.Code, badLinkPromo.Body.String())
	}
	calloutPromo := doCookie(http.MethodPost, "/api/admin/newsletter/submissions/"+ideaRec.Id+"/promote", `{"target":"callout","issueId":"`+created.ID+`"}`, true)
	if calloutPromo.Code != http.StatusOK || !strings.Contains(calloutPromo.Body.String(), `"target":"callout"`) {
		t.Fatalf("promote URL-less idea as callout = %d: %s", calloutPromo.Code, calloutPromo.Body.String())
	}

	// 14. PATCH submission status and editable copy.
	patchSub := doCookie(http.MethodPatch, "/api/admin/newsletter/submissions/"+ideaRec.Id, `{"status":"archived","title":"CSS Subgrid Workshop"}`, true)
	if patchSub.Code != http.StatusOK || !strings.Contains(patchSub.Body.String(), `"status":"archived"`) || !strings.Contains(patchSub.Body.String(), `"title":"CSS Subgrid Workshop"`) {
		t.Fatalf("patch submission = %d: %s", patchSub.Code, patchSub.Body.String())
	}
	badPatchSub := doCookie(http.MethodPatch, "/api/admin/newsletter/submissions/"+ideaRec.Id, `{"status":"bogus"}`, true)
	if badPatchSub.Code != http.StatusBadRequest {
		t.Fatalf("bad patch submission status = %d, want 400", badPatchSub.Code)
	}

	// 15. Subscriber list filter/search + waitingOnBackoff / force / single-id retry.
	subTableCol, _ := app.FindCollectionByNameOrId("subscribers")
	waitingSub := core.NewRecord(subTableCol)
	waitingSub.Set("email", "waiting-sync@example.com")
	waitingSub.Set("source", "web")
	waitingSub.Set("status", "pending_sync")
	waitingSub.Set("confirmed_at", time.Now().UTC().Format(time.RFC3339))
	waitingSub.Set("sync_attempts", 1)
	waitingSub.Set("next_sync_at", time.Now().UTC().Add(30*time.Minute).Format(time.RFC3339))
	if err := app.Save(waitingSub); err != nil {
		t.Fatal(err)
	}

	listAttn := doCookie(http.MethodGet, "/api/admin/newsletter/subscribers?status=attention&q=waiting-sync", "", false)
	if listAttn.Code != http.StatusOK || !strings.Contains(listAttn.Body.String(), `"waiting-sync@example.com"`) || !strings.Contains(listAttn.Body.String(), `"total":1`) {
		t.Fatalf("GET /subscribers?status=attention&q=waiting-sync = %d: %s", listAttn.Code, listAttn.Body.String())
	}

	retryNormal := doCookie(http.MethodPost, "/api/admin/newsletter/subscribers/retry-sync", `{"force":false}`, true)
	if retryNormal.Code != http.StatusOK || !strings.Contains(retryNormal.Body.String(), `"waitingOnBackoff":1`) || !strings.Contains(retryNormal.Body.String(), `"processed":0`) {
		t.Fatalf("retry-sync normal = %d: %s", retryNormal.Code, retryNormal.Body.String())
	}

	retrySingle := doCookie(http.MethodPost, "/api/admin/newsletter/subscribers/retry-sync", `{"id":"`+waitingSub.Id+`"}`, true)
	if retrySingle.Code != http.StatusOK || !strings.Contains(retrySingle.Body.String(), `"succeeded":1`) {
		t.Fatalf("retry-sync single id = %d: %s", retrySingle.Code, retrySingle.Body.String())
	}

	// 16. Available events format WhenLabel in Asia/Manila (no raw RFC3339).
	reloadedIssue := doCookie(http.MethodGet, "/api/admin/newsletter/issues/"+created.ID, "", false)
	if reloadedIssue.Code != http.StatusOK {
		t.Fatalf("GET issue = %d: %s", reloadedIssue.Code, reloadedIssue.Body.String())
	}
	var reloaded adminIssuePayload
	if err := json.Unmarshal(reloadedIssue.Body.Bytes(), &reloaded); err != nil {
		t.Fatal(err)
	}
	if len(reloaded.AvailableEvents) > 0 {
		for _, ev := range reloaded.AvailableEvents {
			if strings.Contains(ev.WhenLabel, "T") && strings.Contains(ev.WhenLabel, "Z") {
				t.Errorf("availableEvent %q still has raw RFC3339 whenLabel %q", ev.Title, ev.WhenLabel)
			}
		}
	}

	// 17. Editor-curated saved link (no alert email, source=editor, fallback title, filterable, promotes to linkCard).
	callsBeforeSaveLink := len(resendMock.Calls())
	savedLinkRec := doCookie(http.MethodPost, "/api/admin/newsletter/submissions", `{"url":"https://www.css-tricks.example/grid-subgrid","kind":"link"}`, true)
	if savedLinkRec.Code != http.StatusCreated {
		t.Fatalf("POST /submissions editor link = %d: %s", savedLinkRec.Code, savedLinkRec.Body.String())
	}
	var savedLink struct {
		ID     string `json:"id"`
		Source string `json:"source"`
		Kind   string `json:"kind"`
		Title  string `json:"title"`
	}
	if err := json.Unmarshal(savedLinkRec.Body.Bytes(), &savedLink); err != nil {
		t.Fatal(err)
	}
	if savedLink.Source != "editor" || savedLink.Kind != "link" || savedLink.Title != "css-tricks.example/grid-subgrid" {
		t.Fatalf("unexpected saved link: %+v", savedLink)
	}
	if len(resendMock.Calls()) != callsBeforeSaveLink {
		t.Fatalf("editor-curated saved link must NOT send alert email, got %d new Resend calls", len(resendMock.Calls())-callsBeforeSaveLink)
	}
	editorList := doCookie(http.MethodGet, "/api/admin/newsletter/submissions?source=editor", "", false)
	if editorList.Code != http.StatusOK || !strings.Contains(editorList.Body.String(), savedLink.ID) {
		t.Fatalf("GET /submissions?source=editor = %d: %s", editorList.Code, editorList.Body.String())
	}
	commList := doCookie(http.MethodGet, "/api/admin/newsletter/submissions?source=community", "", false)
	if commList.Code != http.StatusOK || strings.Contains(commList.Body.String(), savedLink.ID) {
		t.Fatalf("GET /submissions?source=community leaked editor link: %s", commList.Body.String())
	}
	promoLink := doCookie(http.MethodPost, "/api/admin/newsletter/submissions/"+savedLink.ID+"/promote", `{"target":"linkCard","issueId":"`+created.ID+`"}`, true)
	if promoLink.Code != http.StatusOK || !strings.Contains(promoLink.Body.String(), `"target":"linkCard"`) {
		t.Fatalf("promote editor link = %d: %s", promoLink.Code, promoLink.Body.String())
	}

	// 18. Public POST /api/submit rejects kind=link.
	pubLinkReq := httptest.NewRequest(http.MethodPost, "/api/submit", strings.NewReader(`{"kind":"link","title":"Nope","url":"https://nope.example","description":"Should be rejected publicly."}`))
	pubLinkReq.Header.Set("Content-Type", "application/json")
	pubLinkRec := httptest.NewRecorder()
	mux.ServeHTTP(pubLinkRec, pubLinkReq)
	if pubLinkRec.Code != http.StatusBadRequest {
		t.Fatalf("public POST /api/submit kind=link = %d, want 400: %s", pubLinkRec.Code, pubLinkRec.Body.String())
	}
}
