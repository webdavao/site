package issuedoc

import (
	"fmt"
	"strings"
	"testing"
)

func sampleValidDoc() Document {
	return Document{
		Version: SchemaVersion,
		Blocks: []Block{
			{
				ID:   "b1",
				Type: "paragraph",
				Children: []InlineNode{
					{Type: "text", Text: "Bring a demo. Read "},
					{
						Type: "link",
						Href: "https://sqlite.org/wasm",
						Children: []InlineNode{
							{Type: "text", Text: "SQLite WASM", Marks: []string{"bold", "code"}},
						},
					},
				},
			},
			{ID: "b2", Type: "heading", Level: 2, Text: "From the web"},
			{
				ID:    "b3",
				Type:  "linkCard",
				Kind:  "demo",
				Title: "SQLite in the browser",
				URL:   "https://sqlite.org/wasm",
				Note:  "Runs SQL offline.",
				Body: [][]InlineNode{
					{{Type: "text", Text: "Powered by OPFS."}},
				},
			},
			{ID: "b4", Type: "image", MediaFile: "demo.png", Alt: "OPFS inspector", Caption: "Local tables"},
			{
				ID:    "b5",
				Type:  "callout",
				Tone:  "tip",
				Title: "CFP open",
				Children: []InlineNode{
					{Type: "text", Text: "Submit before Friday.", Marks: []string{"italic"}},
				},
			},
			{
				ID:      "b6",
				Type:    "list",
				Ordered: true,
				Items: [][]InlineNode{
					{{Type: "text", Text: "First item"}},
					{{Type: "text", Text: "Second item"}},
				},
			},
			{ID: "b7", Type: "divider"},
		},
	}
}

func TestValidateBlocks(t *testing.T) {
	allowed := map[string]bool{"demo.png": true}
	if err := ValidateBlocks(sampleValidDoc(), allowed); err != nil {
		t.Fatalf("valid doc rejected: %v", err)
	}

	// nil allowedMedia skips media membership check.
	if err := ValidateBlocks(sampleValidDoc(), nil); err != nil {
		t.Fatalf("valid doc with nil allowedMedia rejected: %v", err)
	}

	cases := []struct {
		name    string
		doc     Document
		media   map[string]bool
		wantErr string
	}{
		{
			name:    "bad version",
			doc:     Document{Version: 2},
			wantErr: "unsupported document version",
		},
		{
			name: "missing block id",
			doc: Document{
				Version: 1,
				Blocks:  []Block{{Type: "divider"}},
			},
			wantErr: "id is required",
		},
		{
			name: "duplicate block id",
			doc: Document{
				Version: 1,
				Blocks:  []Block{{ID: "dup", Type: "divider"}, {ID: "dup", Type: "divider"}},
			},
			wantErr: "duplicate block id",
		},
		{
			name: "javascript inline link",
			doc: Document{
				Version: 1,
				Blocks: []Block{{
					ID:       "p1",
					Type:     "paragraph",
					Children: []InlineNode{{Type: "link", Href: "javascript:alert(1)", Children: []InlineNode{{Type: "text", Text: "bad"}}}},
				}},
			},
			wantErr: "absolute http or https",
		},
		{
			name: "data url linkCard",
			doc: Document{
				Version: 1,
				Blocks: []Block{{
					ID:    "c1",
					Type:  "linkCard",
					Kind:  "link",
					Title: "Bad",
					URL:   "data:text/html,hi",
				}},
			},
			wantErr: "absolute http or https",
		},
		{
			name: "relative url linkCard",
			doc: Document{
				Version: 1,
				Blocks: []Block{{
					ID:    "c2",
					Type:  "linkCard",
					Kind:  "link",
					Title: "Relative",
					URL:   "/events/foo",
				}},
			},
			wantErr: "absolute http or https",
		},
		{
			name: "unsupported mark",
			doc: Document{
				Version: 1,
				Blocks: []Block{{
					ID:       "p2",
					Type:     "paragraph",
					Children: []InlineNode{{Type: "text", Text: "hi", Marks: []string{"blink"}}},
				}},
			},
			wantErr: "unsupported mark",
		},
		{
			name: "missing image alt",
			doc: Document{
				Version: 1,
				Blocks:  []Block{{ID: "i1", Type: "image", MediaFile: "demo.png", Alt: "  "}},
			},
			wantErr: "alt text is required",
		},
		{
			name: "media not attached",
			doc: Document{
				Version: 1,
				Blocks:  []Block{{ID: "i2", Type: "image", MediaFile: "missing.png", Alt: "desc"}},
			},
			media:   allowed,
			wantErr: "not attached",
		},
		{
			name: "path traversal media",
			doc: Document{
				Version: 1,
				Blocks:  []Block{{ID: "i3", Type: "image", MediaFile: "../secret.png", Alt: "desc"}},
			},
			wantErr: "invalid mediaFile",
		},
		{
			name: "invalid heading level",
			doc: Document{
				Version: 1,
				Blocks:  []Block{{ID: "h1", Type: "heading", Level: 1, Text: "Nope"}},
			},
			wantErr: "level must be 2 or 3",
		},
		{
			name: "nested links",
			doc: Document{
				Version: 1,
				Blocks: []Block{{
					ID:   "p3",
					Type: "paragraph",
					Children: []InlineNode{{
						Type: "link",
						Href: "https://example.org",
						Children: []InlineNode{{
							Type:     "link",
							Href:     "https://example.com",
							Children: []InlineNode{{Type: "text", Text: "nested"}},
						}},
					}},
				}},
			},
			wantErr: "nested links",
		},
		{
			name: "too many blocks",
			doc: func() Document {
				blocks := make([]Block, MaxBlockCount+1)
				for i := range blocks {
					blocks[i] = Block{ID: fmt.Sprintf("b%d", i), Type: "divider"}
				}
				return Document{Version: 1, Blocks: blocks}
			}(),
			wantErr: "max 200",
		},
		{
			name: "oversized payload",
			doc: Document{
				Version: 1,
				Blocks: []Block{{
					ID:       "big",
					Type:     "paragraph",
					Children: []InlineNode{{Type: "text", Text: strings.Repeat("a", MaxPayloadBytes)}},
				}},
			},
			wantErr: "max 524288",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateBlocks(tc.doc, tc.media)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestNormalizeIssue(t *testing.T) {
	existing := sampleValidDoc()
	got := NormalizeIssue(existing, "ignored intro", []LegacyPick{{Title: "Ignored"}})
	if len(got.Blocks) != len(existing.Blocks) || got.Blocks[0].ID != "b1" {
		t.Fatalf("expected existing document verbatim, got %+v", got)
	}

	// JSON string input
	rawJSON := `{"version":1,"blocks":[{"id":"x1","type":"divider"}]}`
	gotJSON := NormalizeIssue(rawJSON, "ignored", nil)
	if len(gotJSON.Blocks) != 1 || gotJSON.Blocks[0].ID != "x1" {
		t.Fatalf("expected parsed JSON string document, got %+v", gotJSON)
	}

	// Empty blocks fall back to legacy intro + picks
	projected := NormalizeIssue("null", "First para.\n\nSecond para.", []LegacyPick{
		{
			ID:      "p1",
			Kind:    "demo",
			Title:   "SQLite WASM",
			URL:     "https://sqlite.org/wasm",
			Note:    "Offline SQL.",
			Content: "Detail one.\n\nDetail two.",
		},
		{
			Kind:  "unknown",
			Title: "Plain link",
			URL:   "https://example.org",
		},
	})
	if projected.Version != 1 {
		t.Fatalf("projected version = %d, want 1", projected.Version)
	}
	if len(projected.Blocks) != 5 {
		t.Fatalf("projected blocks = %d, want 5 (2 intro + heading + 2 picks)", len(projected.Blocks))
	}
	if projected.Blocks[2].Type != "heading" || projected.Blocks[2].Text != "From the web" {
		t.Fatalf("unexpected picks heading: %+v", projected.Blocks[2])
	}
	if projected.Blocks[3].Type != "linkCard" || projected.Blocks[3].Kind != "demo" || len(projected.Blocks[3].Body) != 2 {
		t.Fatalf("unexpected first linkCard: %+v", projected.Blocks[3])
	}
	if projected.Blocks[4].Kind != "link" {
		t.Fatalf("unknown legacy kind should normalize to link, got %q", projected.Blocks[4].Kind)
	}
	if err := ValidateBlocks(projected, nil); err != nil {
		t.Fatalf("projected legacy doc must pass validation: %v", err)
	}
}

func TestPreflight(t *testing.T) {
	clean := PreflightInput{
		Status:       "published",
		IsSample:     false,
		Title:        "Real Issue",
		Summary:      "Summary line.",
		EmailSubject: "webDavao #05: Real Issue",
		PublishedAt:  "2026-12-31T00:00:00Z",
		ReplyTo:      "hello@webdavao.org",
		SendState:    "unsent",
		Document:     sampleValidDoc(),
		Events:       []PreflightEvent{{Title: "Meetup", URL: "https://webdavao.org/events/m/"}},
		Projects:     []PreflightProject{{Name: "Tool", URL: "https://tool.example", RepoURL: "https://github.com/example/tool"}},
		HTMLBytes:    20 * 1024,
	}
	report := Preflight(clean)
	if !report.OK || len(report.Blockers) != 0 || len(report.Warnings) != 0 {
		t.Fatalf("expected clean preflight report, got %+v", report)
	}

	// Blockers check
	blocked := PreflightInput{
		Status:            "draft",
		IsSample:          true,
		Title:             "",
		Summary:           "",
		SendState:         "needs_reconciliation",
		SentAt:            "2026-12-31T00:00:00Z",
		ResendBroadcastID: "bc_1",
		Document: Document{
			Version: 1,
			Blocks: []Block{
				{ID: "img1", Type: "image", MediaFile: "a.png", Alt: ""},
				{ID: "lc1", Type: "linkCard", Kind: "link", Title: "HTTP", URL: "http://insecure.example"},
			},
		},
		Events:   []PreflightEvent{{Title: "Ev", URL: "http://ev.example"}},
		Projects: []PreflightProject{{Name: "Proj", RepoURL: "javascript:alert(1)"}},
		HTMLBytes: 95 * 1024,
	}
	br := Preflight(blocked)
	if br.OK {
		t.Fatal("expected blocked report OK=false")
	}
	wantCodes := map[string]bool{
		"sample_issue":         false,
		"not_published":        false,
		"empty_title":          false,
		"empty_summary":        false,
		"needs_reconciliation": false,
		"already_sent":         false,
		"missing_image_alt":    false,
		"invalid_block_url":    false,
		"invalid_event_url":    false,
		"invalid_project_url":  false,
	}
	for _, b := range br.Blockers {
		if _, ok := wantCodes[b.Code]; ok {
			wantCodes[b.Code] = true
		}
	}
	for code, seen := range wantCodes {
		if !seen {
			t.Errorf("missing expected blocker %q in %+v", code, br.Blockers)
		}
	}

	wantWarnings := map[string]bool{
		"html_near_clip_limit": false,
		"empty_reply_to":       false,
		"missing_published_at": false,
	}
	for _, w := range br.Warnings {
		if w.Code == "missing_email_subject" {
			t.Errorf("did not expect missing_email_subject warning when emailSubject is omitted: %+v", br.Warnings)
		}
		if _, ok := wantWarnings[w.Code]; ok {
			wantWarnings[w.Code] = true
		}
	}
	for code, seen := range wantWarnings {
		if !seen {
			t.Errorf("missing expected warning %q in %+v", code, br.Warnings)
		}
	}

	clipInput := clean
	clipInput.HTMLBytes = EmailClipLimitBytes + 10
	clipInput.Events = nil
	cr := Preflight(clipInput)
	var sawExceed, sawNoEvents bool
	for _, w := range cr.Warnings {
		if w.Code == "html_exceeds_clip_limit" {
			sawExceed = true
		}
		if w.Code == "no_events" {
			sawNoEvents = true
		}
	}
	if !sawExceed || !sawNoEvents {
		t.Fatalf("expected html_exceeds_clip_limit and no_events warnings, got %+v", cr.Warnings)
	}
}

func TestPlainTextSummary(t *testing.T) {
	text := PlainTextSummary(sampleValidDoc())
	for _, want := range []string{
		"Bring a demo.",
		"SQLite WASM (https://sqlite.org/wasm)",
		"From the web",
		"SQLite in the browser (https://sqlite.org/wasm)",
		"Local tables",
		"CFP open",
		"1. First item",
		"2. Second item",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("PlainTextSummary missing %q\nfull output:\n%s", want, text)
		}
	}
}
