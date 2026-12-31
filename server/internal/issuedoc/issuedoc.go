package issuedoc

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

const (
	// SchemaVersion is the current supported IssueDocument schema version.
	SchemaVersion = 1

	// MaxPayloadBytes caps serialized Document JSON size (512 KiB).
	MaxPayloadBytes = 524288

	// MaxBlockCount caps the number of blocks permitted in a single issue document.
	MaxBlockCount = 200

	// EmailClipWarnBytes triggers a Gmail clipping proximity warning (90 KiB).
	EmailClipWarnBytes = 90 * 1024

	// EmailClipLimitBytes marks the approximate Gmail clipping threshold (102 KiB).
	EmailClipLimitBytes = 102 * 1024
)

var blankLineRe = regexp.MustCompile(`\n{2,}`)

var allowedMarks = map[string]bool{
	"bold":   true,
	"italic": true,
	"code":   true,
}

var allowedLinkCardKinds = map[string]bool{
	"demo":    true,
	"article": true,
	"launch":  true,
	"link":    true,
}

var allowedCalloutTones = map[string]bool{
	"note":      true,
	"tip":       true,
	"highlight": true,
}

// Document is the versioned structured editorial document stored in newsletter_issues.blocks.
type Document struct {
	Version int     `json:"version"`
	Blocks  []Block `json:"blocks"`
}

// Block represents a single editorial content block in an issue document.
type Block struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Children  []InlineNode   `json:"children,omitempty"`
	Level     int            `json:"level,omitempty"`
	Text      string         `json:"text,omitempty"`
	Kind      string         `json:"kind,omitempty"`
	Title     string         `json:"title,omitempty"`
	URL       string         `json:"url,omitempty"`
	Note      string         `json:"note,omitempty"`
	Body      [][]InlineNode `json:"body,omitempty"`
	MediaFile string         `json:"mediaFile,omitempty"`
	Alt       string         `json:"alt,omitempty"`
	Caption   string         `json:"caption,omitempty"`
	Tone      string         `json:"tone,omitempty"`
	Ordered   bool           `json:"ordered,omitempty"`
	Items     [][]InlineNode `json:"items,omitempty"`
}

// InlineNode represents an inline text span or hyperlink inside a block.
type InlineNode struct {
	Type     string       `json:"type"`
	Text     string       `json:"text,omitempty"`
	Marks    []string     `json:"marks,omitempty"`
	Href     string       `json:"href,omitempty"`
	Children []InlineNode `json:"children,omitempty"`
}

// LegacyPick mirrors the legacy issue_picks shape used when projecting older issues into Document v1.
type LegacyPick struct {
	ID      string
	Kind    string
	Title   string
	URL     string
	Note    string
	Content string
}

// PreflightEvent carries the event fields checked during preflight validation.
type PreflightEvent struct {
	Title        string
	URL          string
	OpenAjangURL string
	IcsURL       string
}

// PreflightProject carries the project fields checked during preflight validation.
type PreflightProject struct {
	Name    string
	URL     string
	RepoURL string
}

// PreflightInput aggregates issue metadata, content, attachments, and rendered email size.
type PreflightInput struct {
	Status            string
	IsSample          bool
	Title             string
	Summary           string
	EmailSubject      string
	PublishedAt       string
	ReplyTo           string
	SendState         string
	SentAt            string
	ResendBroadcastID string
	Document          Document
	Events            []PreflightEvent
	Projects          []PreflightProject
	HTMLBytes         int
}

// PreflightIssue describes a single blocker or warning discovered before sending an issue.
type PreflightIssue struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	BlockID  string `json:"blockId,omitempty"`
}

// PreflightReport summarizes whether an issue is safe to broadcast.
type PreflightReport struct {
	OK        bool             `json:"ok"`
	Blockers  []PreflightIssue `json:"blockers"`
	Warnings  []PreflightIssue `json:"warnings"`
	Issues    []PreflightIssue `json:"issues"`
	HTMLBytes int              `json:"htmlBytes"`
}

// IsSafeHTTPURL reports whether raw is an absolute http:// or https:// URL without control characters.
func IsSafeHTTPURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n") {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return scheme == "http" || scheme == "https"
}

func isStrictHTTPSURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if !IsSafeHTTPURL(trimmed) {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Scheme, "https")
}

// ValidateBlocks validates schema version, size limits, block IDs, marks, URLs, image alt text,
// and optional media membership against allowedMedia (when non-nil).
func ValidateBlocks(doc Document, allowedMedia map[string]bool) error {
	if doc.Version != SchemaVersion {
		return fmt.Errorf("unsupported document version %d (want %d)", doc.Version, SchemaVersion)
	}
	if len(doc.Blocks) > MaxBlockCount {
		return fmt.Errorf("document has %d blocks (max %d)", len(doc.Blocks), MaxBlockCount)
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal document: %w", err)
	}
	if len(raw) > MaxPayloadBytes {
		return fmt.Errorf("document payload is %d bytes (max %d)", len(raw), MaxPayloadBytes)
	}

	seenIDs := make(map[string]struct{}, len(doc.Blocks))
	for i, b := range doc.Blocks {
		id := strings.TrimSpace(b.ID)
		if id == "" {
			return fmt.Errorf("block[%d]: id is required", i)
		}
		if _, dup := seenIDs[id]; dup {
			return fmt.Errorf("block[%d]: duplicate block id %q", i, id)
		}
		seenIDs[id] = struct{}{}

		switch b.Type {
		case "paragraph":
			if err := validateInlineNodes(b.Children, false, fmt.Sprintf("block[%s]", id)); err != nil {
				return err
			}
		case "heading":
			if b.Level != 2 && b.Level != 3 {
				return fmt.Errorf("block[%s]: heading level must be 2 or 3 (got %d)", id, b.Level)
			}
			if strings.TrimSpace(b.Text) == "" {
				return fmt.Errorf("block[%s]: heading text is required", id)
			}
		case "linkCard":
			if !allowedLinkCardKinds[b.Kind] {
				return fmt.Errorf("block[%s]: invalid linkCard kind %q", id, b.Kind)
			}
			if strings.TrimSpace(b.Title) == "" {
				return fmt.Errorf("block[%s]: linkCard title is required", id)
			}
			if !IsSafeHTTPURL(b.URL) {
				return fmt.Errorf("block[%s]: linkCard url must be an absolute http or https URL", id)
			}
			for pi, para := range b.Body {
				if err := validateInlineNodes(para, false, fmt.Sprintf("block[%s].body[%d]", id, pi)); err != nil {
					return err
				}
			}
		case "image":
			mediaFile := strings.TrimSpace(b.MediaFile)
			if mediaFile == "" {
				return fmt.Errorf("block[%s]: image mediaFile is required", id)
			}
			if strings.ContainsAny(mediaFile, `/\`) || strings.Contains(mediaFile, "..") {
				return fmt.Errorf("block[%s]: invalid mediaFile %q", id, mediaFile)
			}
			if strings.TrimSpace(b.Alt) == "" {
				return fmt.Errorf("block[%s]: image alt text is required", id)
			}
			if allowedMedia != nil && !allowedMedia[mediaFile] {
				return fmt.Errorf("block[%s]: mediaFile %q is not attached to this issue", id, mediaFile)
			}
		case "callout":
			if !allowedCalloutTones[b.Tone] {
				return fmt.Errorf("block[%s]: invalid callout tone %q", id, b.Tone)
			}
			if err := validateInlineNodes(b.Children, false, fmt.Sprintf("block[%s]", id)); err != nil {
				return err
			}
		case "list":
			for ii, item := range b.Items {
				if err := validateInlineNodes(item, false, fmt.Sprintf("block[%s].items[%d]", id, ii)); err != nil {
					return err
				}
			}
		case "divider":
			// no fields required
		default:
			return fmt.Errorf("block[%s]: unsupported block type %q", id, b.Type)
		}
	}
	return nil
}

func validateInlineNodes(nodes []InlineNode, insideLink bool, loc string) error {
	for i, n := range nodes {
		nodeLoc := fmt.Sprintf("%s.children[%d]", loc, i)
		switch n.Type {
		case "text":
			for _, m := range n.Marks {
				if !allowedMarks[m] {
					return fmt.Errorf("%s: unsupported mark %q", nodeLoc, m)
				}
			}
		case "link":
			if insideLink {
				return fmt.Errorf("%s: nested links are not allowed", nodeLoc)
			}
			if !IsSafeHTTPURL(n.Href) {
				return fmt.Errorf("%s: link href must be an absolute http or https URL", nodeLoc)
			}
			if err := validateInlineNodes(n.Children, true, nodeLoc); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s: unsupported inline node type %q", nodeLoc, n.Type)
		}
	}
	return nil
}

// ParseDocument attempts to decode rawBlocks as a Document v1.
func ParseDocument(rawBlocks any) (Document, bool) {
	if rawBlocks == nil {
		return Document{}, false
	}

	switch v := rawBlocks.(type) {
	case Document:
		if v.Version == SchemaVersion {
			return v, true
		}
		return Document{}, false
	case *Document:
		if v != nil && v.Version == SchemaVersion {
			return *v, true
		}
		return Document{}, false
	case []byte:
		return parseDocumentBytes(v)
	case string:
		return parseDocumentBytes([]byte(v))
	case json.RawMessage:
		return parseDocumentBytes(v)
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			return Document{}, false
		}
		return parseDocumentBytes(encoded)
	}
}

func parseDocumentBytes(data []byte) (Document, bool) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" || trimmed == "{}" || trimmed == "[]" {
		return Document{}, false
	}
	var doc Document
	if err := json.Unmarshal([]byte(trimmed), &doc); err != nil {
		return Document{}, false
	}
	if doc.Version != SchemaVersion {
		return Document{}, false
	}
	return doc, true
}

// NormalizeIssue returns rawBlocks verbatim when it parses as a non-empty Document v1,
// otherwise projecting legacy intro text and picks into a single Document v1 representation.
func NormalizeIssue(rawBlocks any, legacyIntro string, legacyPicks []LegacyPick) Document {
	if doc, ok := ParseDocument(rawBlocks); ok && len(doc.Blocks) > 0 {
		return doc
	}

	blocks := make([]Block, 0, len(legacyPicks)+4)
	for i, para := range splitParagraphs(legacyIntro) {
		blocks = append(blocks, Block{
			ID:       fmt.Sprintf("legacy-intro-%d", i+1),
			Type:     "paragraph",
			Children: []InlineNode{{Type: "text", Text: para}},
		})
	}

	if len(legacyPicks) > 0 {
		blocks = append(blocks, Block{
			ID:    "legacy-picks-heading",
			Type:  "heading",
			Level: 2,
			Text:  "From the web",
		})
		for i, pick := range legacyPicks {
			kind := strings.TrimSpace(pick.Kind)
			if !allowedLinkCardKinds[kind] {
				kind = "link"
			}
			id := fmt.Sprintf("legacy-pick-%d", i+1)
			if pid := strings.TrimSpace(pick.ID); pid != "" {
				id = "legacy-pick-" + pid
			}
			var body [][]InlineNode
			for _, para := range splitParagraphs(pick.Content) {
				body = append(body, []InlineNode{{Type: "text", Text: para}})
			}
			blocks = append(blocks, Block{
				ID:    id,
				Type:  "linkCard",
				Kind:  kind,
				Title: strings.TrimSpace(pick.Title),
				URL:   strings.TrimSpace(pick.URL),
				Note:  strings.TrimSpace(pick.Note),
				Body:  body,
			})
		}
	}

	return Document{
		Version: SchemaVersion,
		Blocks:  blocks,
	}
}

// Preflight evaluates broadcast readiness, returning hard blockers and advisory warnings.
func Preflight(input PreflightInput) PreflightReport {
	var blockers []PreflightIssue
	var warnings []PreflightIssue

	addBlocker := func(code, msg, blockID string) {
		blockers = append(blockers, PreflightIssue{
			Code:     code,
			Severity: "blocker",
			Message:  msg,
			BlockID:  blockID,
		})
	}
	addWarning := func(code, msg, blockID string) {
		warnings = append(warnings, PreflightIssue{
			Code:     code,
			Severity: "warning",
			Message:  msg,
			BlockID:  blockID,
		})
	}

	if input.IsSample {
		addBlocker("sample_issue", "Sample issues cannot be broadcast to subscribers.", "")
	}
	if strings.TrimSpace(input.Status) != "published" {
		addBlocker("not_published", "Issue status must be published before sending.", "")
	}
	if strings.TrimSpace(input.Title) == "" {
		addBlocker("empty_title", "Issue title is required.", "")
	}
	if strings.TrimSpace(input.Summary) == "" {
		addBlocker("empty_summary", "Issue summary is required for email preview text.", "")
	}
	if strings.TrimSpace(input.SendState) == "needs_reconciliation" {
		addBlocker("needs_reconciliation", "Broadcast state needs reconciliation with Resend before sending again.", "")
	}
	if strings.TrimSpace(input.SentAt) != "" || strings.TrimSpace(input.ResendBroadcastID) != "" {
		addBlocker("already_sent", "This issue has already been sent or has a broadcast ID assigned.", "")
	}

	for _, b := range input.Document.Blocks {
		switch b.Type {
		case "image":
			if strings.TrimSpace(b.Alt) == "" {
				addBlocker("missing_image_alt", fmt.Sprintf("Image %q is missing alt text.", b.MediaFile), b.ID)
			}
		case "linkCard":
			if !isStrictHTTPSURL(b.URL) {
				addBlocker("invalid_block_url", fmt.Sprintf("Link card URL %q must be a valid https:// URL.", b.URL), b.ID)
			}
			for _, para := range b.Body {
				checkPreflightLinks(para, b.ID, addBlocker)
			}
		case "paragraph", "callout":
			checkPreflightLinks(b.Children, b.ID, addBlocker)
		case "list":
			for _, item := range b.Items {
				checkPreflightLinks(item, b.ID, addBlocker)
			}
		}
	}

	for _, ev := range input.Events {
		checkPreflightOptionalURL("invalid_event_url", "event", ev.Title, "url", ev.URL, addBlocker)
		checkPreflightOptionalURL("invalid_event_url", "event", ev.Title, "openajangUrl", ev.OpenAjangURL, addBlocker)
		checkPreflightOptionalURL("invalid_event_url", "event", ev.Title, "icsUrl", ev.IcsURL, addBlocker)
	}
	for _, proj := range input.Projects {
		checkPreflightOptionalURL("invalid_project_url", "project", proj.Name, "url", proj.URL, addBlocker)
		checkPreflightOptionalURL("invalid_project_url", "project", proj.Name, "repoUrl", proj.RepoURL, addBlocker)
	}

	if input.HTMLBytes >= EmailClipLimitBytes {
		addWarning(
			"html_exceeds_clip_limit",
			fmt.Sprintf("Rendered email HTML is %.1f KB, exceeding Gmail's ~102 KB clipping threshold.", float64(input.HTMLBytes)/1024),
			"",
		)
	} else if input.HTMLBytes > EmailClipWarnBytes {
		addWarning(
			"html_near_clip_limit",
			fmt.Sprintf("Rendered email HTML is %.1f KB, close to Gmail's ~102 KB clipping threshold.", float64(input.HTMLBytes)/1024),
			"",
		)
	}
	if len(input.Events) == 0 {
		addWarning("no_events", "No tech events are attached to this issue.", "")
	}
	if strings.TrimSpace(input.EmailSubject) == "" {
		addWarning("missing_email_subject", "No custom email subject override is set; the default issue subject will be used.", "")
	}
	if strings.TrimSpace(input.ReplyTo) == "" {
		addWarning("empty_reply_to", "Reply-to email is empty; replies may not reach an active inbox.", "")
	}
	if strings.TrimSpace(input.PublishedAt) == "" {
		addWarning("missing_published_at", "Issue published_at timestamp is missing.", "")
	}

	issues := make([]PreflightIssue, 0, len(blockers)+len(warnings))
	issues = append(issues, blockers...)
	issues = append(issues, warnings...)

	return PreflightReport{
		OK:        len(blockers) == 0,
		Blockers:  blockers,
		Warnings:  warnings,
		Issues:    issues,
		HTMLBytes: input.HTMLBytes,
	}
}

func checkPreflightLinks(nodes []InlineNode, blockID string, addBlocker func(code, msg, blockID string)) {
	for _, n := range nodes {
		if n.Type == "link" {
			if !isStrictHTTPSURL(n.Href) {
				addBlocker("invalid_block_url", fmt.Sprintf("Inline link URL %q must be a valid https:// URL.", n.Href), blockID)
			}
			checkPreflightLinks(n.Children, blockID, addBlocker)
		}
	}
}

func checkPreflightOptionalURL(code, entity, name, field, raw string, addBlocker func(code, msg, blockID string)) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return
	}
	if !isStrictHTTPSURL(trimmed) {
		addBlocker(code, fmt.Sprintf("%s %q has invalid %s %q (must be https://).", entity, name, field, trimmed), "")
	}
}

// PlainTextSummary renders a plain-text representation of doc for summaries and text fallbacks.
func PlainTextSummary(doc Document) string {
	var parts []string
	for _, b := range doc.Blocks {
		switch b.Type {
		case "paragraph":
			if s := strings.TrimSpace(inlineNodesText(b.Children)); s != "" {
				parts = append(parts, s)
			}
		case "heading":
			if s := strings.TrimSpace(b.Text); s != "" {
				parts = append(parts, s)
			}
		case "linkCard":
			var lines []string
			if title := strings.TrimSpace(b.Title); title != "" {
				if u := strings.TrimSpace(b.URL); u != "" {
					lines = append(lines, fmt.Sprintf("%s (%s)", title, u))
				} else {
					lines = append(lines, title)
				}
			}
			if note := strings.TrimSpace(b.Note); note != "" {
				lines = append(lines, note)
			}
			for _, para := range b.Body {
				if s := strings.TrimSpace(inlineNodesText(para)); s != "" {
					lines = append(lines, s)
				}
			}
			if len(lines) > 0 {
				parts = append(parts, strings.Join(lines, "\n"))
			}
		case "image":
			label := strings.TrimSpace(b.Caption)
			if label == "" {
				label = strings.TrimSpace(b.Alt)
			}
			if label != "" {
				parts = append(parts, label)
			}
		case "callout":
			var lines []string
			if title := strings.TrimSpace(b.Title); title != "" {
				lines = append(lines, title)
			}
			if body := strings.TrimSpace(inlineNodesText(b.Children)); body != "" {
				lines = append(lines, body)
			}
			if len(lines) > 0 {
				parts = append(parts, strings.Join(lines, "\n"))
			}
		case "list":
			var lines []string
			for i, item := range b.Items {
				s := strings.TrimSpace(inlineNodesText(item))
				if s == "" {
					continue
				}
				if b.Ordered {
					lines = append(lines, fmt.Sprintf("%d. %s", i+1, s))
				} else {
					lines = append(lines, "- "+s)
				}
			}
			if len(lines) > 0 {
				parts = append(parts, strings.Join(lines, "\n"))
			}
		}
	}
	return strings.Join(parts, "\n\n")
}

func inlineNodesText(nodes []InlineNode) string {
	var sb strings.Builder
	for _, n := range nodes {
		switch n.Type {
		case "text":
			sb.WriteString(n.Text)
		case "link":
			sb.WriteString(inlineNodesText(n.Children))
			if u := strings.TrimSpace(n.Href); u != "" {
				sb.WriteString(" (")
				sb.WriteString(u)
				sb.WriteByte(')')
			}
		}
	}
	return sb.String()
}

func splitParagraphs(text string) []string {
	raw := blankLineRe.Split(text, -1)
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
