package main

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/siteconfig"
)

func escapeXML(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r != 0x09 && r != 0x0A && r != 0x0D && !(r >= 0x20 && r <= 0xD7FF) && !(r >= 0xE000 && r <= 0xFFFD) && !(r >= 0x10000 && r <= 0x10FFFF) {
			continue
		}
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&apos;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func formatAtomTimestamp(raw string) string {
	if t, err := time.Parse(time.RFC3339, strings.TrimSpace(raw)); err == nil {
		return t.UTC().Format("2006-01-02T15:04:05Z")
	}
	if len(strings.TrimSpace(raw)) == 10 {
		if t, err := time.Parse("2006-01-02", strings.TrimSpace(raw)); err == nil {
			return t.UTC().Format("2006-01-02T15:04:05Z")
		}
	}
	return "1970-01-01T00:00:00Z"
}

// renderNewsletterAtom renders the Atom feed for published newsletter issues.
func renderNewsletterAtom(origin string, issues []catalog.IssueSummary) string {
	feedUpdated := "1970-01-01T00:00:00Z"
	if len(issues) > 0 {
		for _, issue := range issues {
			ts := formatAtomTimestamp(issue.PublishedAt)
			if ts > feedUpdated {
				feedUpdated = ts
			}
		}
	}

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?>` + "\n")
	b.WriteString(`<feed xmlns="http://www.w3.org/2005/Atom" xml:lang="en">` + "\n")
	b.WriteString(fmt.Sprintf("  <id>%s</id>\n", escapeXML(siteconfig.AbsoluteURL(origin, "/newsletter.atom"))))
	b.WriteString("  <title>" + escapeXML(siteconfig.NewsletterName) + "</title>\n")
	b.WriteString("  <subtitle>Tech links, projects built in Davao, and events around the Philippines.</subtitle>\n")
	b.WriteString(fmt.Sprintf("  <updated>%s</updated>\n", escapeXML(feedUpdated)))
	b.WriteString(fmt.Sprintf("  <author><name>%s</name><uri>%s</uri></author>\n", escapeXML(siteconfig.BrandName), escapeXML(origin)))
	b.WriteString(fmt.Sprintf(`  <link rel="self" type="application/atom+xml" href="%s"/>`+"\n", escapeXML(siteconfig.AbsoluteURL(origin, "/newsletter.atom"))))
	b.WriteString(fmt.Sprintf(`  <link rel="alternate" type="text/html" href="%s"/>`+"\n", escapeXML(siteconfig.AbsoluteURL(origin, "/newsletter"))))

	for _, issue := range issues {
		issueURL := siteconfig.AbsoluteURL(origin, "/newsletter/"+url.PathEscape(issue.Slug))
		updated := formatAtomTimestamp(issue.PublishedAt)
		b.WriteString("  <entry>\n")
		b.WriteString(fmt.Sprintf("    <id>%s</id>\n", escapeXML(issueURL)))
		b.WriteString(fmt.Sprintf("    <title>%s</title>\n", escapeXML(issue.Title)))
		b.WriteString(fmt.Sprintf("    <updated>%s</updated>\n", escapeXML(updated)))
		b.WriteString(fmt.Sprintf(`    <link rel="alternate" type="text/html" href="%s"/>`+"\n", escapeXML(issueURL)))
		if strings.TrimSpace(issue.Summary) != "" {
			b.WriteString(fmt.Sprintf(`    <summary type="text">%s</summary>`+"\n", escapeXML(issue.Summary)))
		}
		b.WriteString("  </entry>\n")
	}

	b.WriteString("</feed>\n")
	return b.String()
}
