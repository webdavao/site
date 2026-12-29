package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/catalog"
)

func registerSiteAPI(app core.App) {
	catalog.RegisterHooks(app)

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/api/site/info", func(e *core.RequestEvent) error {
			return e.JSON(http.StatusOK, catalog.BuildSiteInfo(e.App))
		})

		se.Router.GET("/api/site/home", func(e *core.RequestEvent) error {
			home, err := catalog.LoadHome(e.App, time.Now())
			if err != nil {
				return e.InternalServerError(err.Error(), err)
			}
			return e.JSON(http.StatusOK, home)
		})

		se.Router.GET("/api/site/issues", func(e *core.RequestEvent) error {
			issues, err := catalog.LoadPublishedIssues(e.App)
			if err != nil {
				return e.InternalServerError("failed to load issues", err)
			}
			return e.JSON(http.StatusOK, map[string]any{
				"items": issues,
			})
		})

		se.Router.GET("/api/site/issues/{slug}", func(e *core.RequestEvent) error {
			slug := strings.TrimSpace(e.Request.PathValue("slug"))
			issue, _, err := catalog.LoadIssueBySlug(e.App, slug, false)
			if errors.Is(err, sql.ErrNoRows) {
				return e.NotFoundError("issue not found", err)
			}
			if err != nil {
				return e.InternalServerError("failed to load issue", err)
			}
			allIssues, err := catalog.LoadPublishedIssues(e.App)
			if err != nil {
				return e.InternalServerError("failed to load issue navigation", err)
			}
			var prevNav, nextNav *catalog.IssueNav
			for i, item := range allIssues {
				if item.Slug == issue.Slug {
					// allIssues is sorted descending by issue_number
					if i+1 < len(allIssues) {
						p := allIssues[i+1]
						prevNav = &catalog.IssueNav{Slug: p.Slug, IssueNumber: p.IssueNumber, Title: p.Title}
					}
					if i-1 >= 0 {
						n := allIssues[i-1]
						nextNav = &catalog.IssueNav{Slug: n.Slug, IssueNumber: n.IssueNumber, Title: n.Title}
					}
					break
				}
			}
			return e.JSON(http.StatusOK, map[string]any{
				"issue": issue,
				"prev":  prevNav,
				"next":  nextNav,
			})
		})

		se.Router.GET("/api/site/events", func(e *core.RequestEvent) error {
			events, err := catalog.LoadPublishedEvents(e.App)
			if err != nil {
				return e.InternalServerError("failed to load events", err)
			}
			return e.JSON(http.StatusOK, map[string]any{
				"items": events,
			})
		})

		se.Router.GET("/api/site/events/{slug}", func(e *core.RequestEvent) error {
			slug := strings.TrimSpace(e.Request.PathValue("slug"))
			event, _, err := catalog.LoadPublishedEventBySlug(e.App, slug)
			if errors.Is(err, sql.ErrNoRows) {
				return e.NotFoundError("event not found", err)
			}
			if err != nil {
				return e.InternalServerError("failed to load event", err)
			}
			return e.JSON(http.StatusOK, map[string]any{
				"event": event,
			})
		})

		return se.Next()
	})
}
