package openajang

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"strings"
)

const (
	atomNamespace = "http://www.w3.org/2005/Atom"
	// MaxAtomNestingDepth caps XML element nesting depth when parsing Atom 1.0 feeds.
	MaxAtomNestingDepth = 64
)

// looksLikeAtomFeed reports whether body starts with an Atom <feed> element
// after optional UTF-8 BOM, XML declaration, comments, and whitespace.
func looksLikeAtomFeed(body []byte) bool {
	trimmed := bytes.TrimPrefix(body, []byte{0xEF, 0xBB, 0xBF})
	dec := xml.NewDecoder(bytes.NewReader(trimmed))
	dec.Strict = true
	for {
		tok, err := dec.Token()
		if err != nil {
			return false
		}
		switch t := tok.(type) {
		case xml.ProcInst, xml.Comment:
			continue
		case xml.CharData:
			if len(bytes.TrimSpace(t)) == 0 {
				continue
			}
			return false
		case xml.StartElement:
			return t.Name.Local == "feed" && t.Name.Space == atomNamespace
		default:
			return false
		}
	}
}

// ParseAtomFeed parses an Atom 1.0 XML feed using hardened settings that reject
// DTDs (<!DOCTYPE), entity declarations (<!ENTITY), unknown entity references,
// and excessive XML nesting depth.
func ParseAtomFeed(data []byte, feedURL string) (*DiscoveredFeed, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty atom feed", ErrInvalidDocument)
	}
	if len(data) > MaxAtomBodyBytes {
		return nil, fmt.Errorf("%w: atom feed exceeds %d bytes", ErrInvalidDocument, MaxAtomBodyBytes)
	}

	var baseURL *url.URL
	if trimmed := strings.TrimSpace(feedURL); trimmed != "" {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid feed URL", ErrInvalidURL)
		}
		baseURL = parsed
	}

	cleaned := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	dec := xml.NewDecoder(bytes.NewReader(cleaned))
	dec.Strict = true
	dec.Entity = nil // allow only predefined XML 1.0 entities

	feed := &DiscoveredFeed{
		URL:     strings.TrimSpace(feedURL),
		Entries: []FeedEntry{},
	}

	depth := 0
	sawRoot := false
	inFeed := false
	inEntry := false
	baseStack := []*url.URL{baseURL}
	var currentEntry FeedEntry
	var textTarget *string
	var textBuf strings.Builder
	var textDepth int

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: invalid atom XML", ErrInvalidDocument)
		}

		switch t := tok.(type) {
		case xml.Directive:
			return nil, fmt.Errorf("%w: XML directives such as DOCTYPE or ENTITY are not allowed", ErrInvalidDocument)

		case xml.StartElement:
			depth++
			if depth > MaxAtomNestingDepth {
				return nil, fmt.Errorf("%w: atom XML exceeds maximum nesting depth (%d)", ErrInvalidDocument, MaxAtomNestingDepth)
			}

			parentBase := baseStack[len(baseStack)-1]
			elemBase, baseErr := resolveElementXMLBase(parentBase, t.Attr)
			if baseErr != nil {
				return nil, fmt.Errorf("%w: invalid xml:base attribute", ErrInvalidDocument)
			}
			baseStack = append(baseStack, elemBase)

			if !sawRoot {
				sawRoot = true
				if t.Name.Local != "feed" || t.Name.Space != atomNamespace {
					return nil, fmt.Errorf("%w: expected Atom 1.0 <feed> root element", ErrInvalidDocument)
				}
				inFeed = true
				continue
			}

			if !inFeed || t.Name.Space != atomNamespace {
				continue
			}

			switch {
			case depth == 2 && !inEntry:
				switch t.Name.Local {
				case "title":
					textTarget = &feed.Title
					textBuf.Reset()
					textDepth = depth
				case "entry":
					inEntry = true
					currentEntry = FeedEntry{}
				}
			case depth == 3 && inEntry:
				switch t.Name.Local {
				case "id":
					textTarget = &currentEntry.ID
					textBuf.Reset()
					textDepth = depth
				case "title":
					textTarget = &currentEntry.Title
					textBuf.Reset()
					textDepth = depth
				case "updated":
					textTarget = &currentEntry.UpdatedAt
					textBuf.Reset()
					textDepth = depth
				case "summary":
					textTarget = &currentEntry.Summary
					textBuf.Reset()
					textDepth = depth
				case "link":
					applyAtomEntryLink(&currentEntry, t.Attr, elemBase)
				}
			}

		case xml.CharData:
			if textTarget != nil {
				textBuf.Write(t)
			}

		case xml.EndElement:
			if textTarget != nil && depth == textDepth {
				*textTarget = oneLine(textBuf.String())
				textTarget = nil
				textBuf.Reset()
			}
			if inEntry && depth == 2 && t.Name.Local == "entry" {
				inEntry = false
				if currentEntry.Title != "" && (currentEntry.DocumentURL != "" || currentEntry.EventURL != "") {
					feed.Entries = append(feed.Entries, currentEntry)
				}
			}
			if inFeed && depth == 1 && t.Name.Local == "feed" {
				inFeed = false
			}
			if len(baseStack) > 1 {
				baseStack = baseStack[:len(baseStack)-1]
			}
			depth--
		}
	}

	if !sawRoot {
		return nil, fmt.Errorf("%w: missing Atom 1.0 <feed> root element", ErrInvalidDocument)
	}
	return feed, nil
}

const xmlNamespace = "http://www.w3.org/XML/1998/namespace"

func resolveElementXMLBase(parent *url.URL, attrs []xml.Attr) (*url.URL, error) {
	rawBase := ""
	for _, a := range attrs {
		if (a.Name.Space == xmlNamespace || a.Name.Space == "xml") && a.Name.Local == "base" {
			rawBase = strings.TrimSpace(a.Value)
			break
		}
	}
	if rawBase == "" {
		return parent, nil
	}
	if err := validateRawURLRef(rawBase); err != nil {
		return nil, err
	}
	ref, err := url.Parse(rawBase)
	if err != nil {
		return nil, err
	}
	if parent != nil {
		resolved := parent.ResolveReference(ref)
		if _, err := normalizeDiscoveryURL(resolved); err != nil {
			return nil, err
		}
		return resolved, nil
	}
	if !ref.IsAbs() {
		return nil, ErrInvalidURL
	}
	if _, err := normalizeDiscoveryURL(ref); err != nil {
		return nil, err
	}
	return ref, nil
}

func applyAtomEntryLink(entry *FeedEntry, attrs []xml.Attr, baseURL *url.URL) {
	var rel, typ, href string
	for _, a := range attrs {
		if a.Name.Space != "" {
			continue
		}
		switch strings.ToLower(a.Name.Local) {
		case "rel":
			rel = a.Value
		case "type":
			typ = a.Value
		case "href":
			href = a.Value
		}
	}
	if href == "" {
		return
	}
	relTrim := strings.TrimSpace(rel)
	if relTrim != "" && !strings.EqualFold(relTrim, "alternate") {
		return
	}

	var resolved string
	if baseURL != nil {
		norm, err := resolveAndNormalizeRef(baseURL, href)
		if err != nil {
			return
		}
		resolved = norm
	} else {
		if err := validateRawURLRef(href); err != nil {
			return
		}
		u, err := url.Parse(href)
		if err != nil {
			return
		}
		norm, err := normalizeDiscoveryURL(u)
		if err != nil {
			return
		}
		resolved = norm
	}

	essence := mediaTypeEssence(typ)
	switch {
	case essence == MediaType:
		if entry.DocumentURL == "" {
			entry.DocumentURL = resolved
		}
	case essence == "" || essence == "text/html":
		if entry.EventURL == "" {
			entry.EventURL = resolved
		}
	}
}

func feedHasOpenAjangEntries(feed *DiscoveredFeed) bool {
	if feed == nil {
		return false
	}
	for _, e := range feed.Entries {
		if e.DocumentURL != "" {
			return true
		}
	}
	return false
}
