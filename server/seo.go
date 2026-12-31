package main

import (
	"encoding/xml"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/siteconfig"
)

type sitemap struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	Pages   []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc string `json:"loc" xml:"loc"`
}

// renderSitemap renders sitemap XML for static routes and non-sample published events and issues.
func renderSitemap(origin string, events []catalog.EventDetail, issues []catalog.IssueSummary) ([]byte, error) {
	doc := sitemap{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range []string{"/", "/events", "/newsletter", "/submit", "/tools/patterns"} {
		doc.Pages = append(doc.Pages, sitemapURL{Loc: siteconfig.AbsoluteURL(origin, p)})
	}

	eventSlugs := make([]string, 0, len(events))
	for _, ev := range events {
		if ev.IsSample {
			continue
		}
		if s := strings.TrimSpace(ev.Slug); s != "" {
			eventSlugs = append(eventSlugs, s)
		}
	}
	sort.Strings(eventSlugs)
	for _, s := range eventSlugs {
		doc.Pages = append(doc.Pages, sitemapURL{Loc: siteconfig.AbsoluteURL(origin, "/events/"+url.PathEscape(s)+"/")})
	}

	issueSlugs := make([]string, 0, len(issues))
	for _, issue := range issues {
		if issue.IsSample {
			continue
		}
		if s := strings.TrimSpace(issue.Slug); s != "" {
			issueSlugs = append(issueSlugs, s)
		}
	}
	sort.Strings(issueSlugs)
	for _, s := range issueSlugs {
		doc.Pages = append(doc.Pages, sitemapURL{Loc: siteconfig.AbsoluteURL(origin, "/newsletter/"+url.PathEscape(s))})
	}

	body, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), body...), nil
}

func registerSEO(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/robots.txt", func(e *core.RequestEvent) error {
			body := "User-agent: *\nDisallow: /_/\nDisallow: /admin/\nSitemap: " +
				siteconfig.AbsoluteURL(siteconfig.CanonicalOrigin(e.App), "/sitemap.xml") + "\n"
			return e.String(http.StatusOK, body)
		})

		se.Router.GET("/sitemap.xml", func(e *core.RequestEvent) error {
			events, err := catalog.LoadPublishedEvents(e.App)
			if err != nil {
				return e.InternalServerError("failed to load events for sitemap", err)
			}
			issues, err := catalog.LoadPublishedIssues(e.App)
			if err != nil {
				return e.InternalServerError("failed to load issues for sitemap", err)
			}
			body, err := renderSitemap(siteconfig.CanonicalOrigin(e.App), events, issues)
			if err != nil {
				return e.InternalServerError("failed to build sitemap", err)
			}
			return e.Blob(http.StatusOK, "application/xml; charset=utf-8", body)
		})

		return se.Next()
	})
}
