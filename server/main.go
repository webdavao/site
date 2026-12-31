package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/nedpals/pbssr"
	"github.com/nedpals/pbssr/email"
	"github.com/nedpals/pbssr/fetch"
	pbadapter "github.com/nedpals/pbssr/pocketbase"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"

	"github.com/webdavao/site/server/internal/mail"
	"github.com/webdavao/site/server/internal/newsletter"
	"github.com/webdavao/site/server/internal/ratelimit"
	"github.com/webdavao/site/server/internal/siteconfig"
	_ "github.com/webdavao/site/server/migrations"
)

func main() {
	app := pocketbase.New()

	var publicDir string
	app.RootCmd.PersistentFlags().StringVar(&publicDir, "publicDir", "./pb_public", "the directory to serve static files")
	_ = app.RootCmd.ParseFlags(os.Args[1:])

	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		TemplateLang: migratecmd.TemplateLangGo,
		Automigrate:  false,
	})

	renderer := mail.NewPBSSRRenderer(publicDir, app.IsDev())
	app.OnTerminate().BindFunc(func(e *core.TerminateEvent) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := renderer.Shutdown(ctx); err != nil && e.App != nil {
			e.App.Logger().Warn("failed to shut down email renderer", "error", err)
		}
		return e.Next()
	})

	nlService := newsletter.NewService(renderer, nil)
	nlService.SetLimiter(ratelimit.NewSQLiteLimiter(app))
	ratelimit.RegisterCleanupCron(app)
	newsletter.RegisterSyncRetryCron(app, nlService)
	registerRoutes(app, publicDir, nlService)
	registerSeedCommand(app)
	registerSendIssueCommand(app, nlService)

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(app core.App, publicDir string, nlService *newsletter.Service) {
	registerSiteAPI(app)
	registerSEO(app)
	registerOpenAjang(app)
	registerEmailMedia(app)
	if nlService != nil {
		registerEmailValidation(app, nlService.Renderer())
		registerNewsletterEmail(app, nlService)
		registerAdminNewsletter(app, nlService, nil)
		registerSubmissions(app, nlService)
	}
	registerStatic(app, publicDir)
}

func registerEmailValidation(app core.App, renderer mail.Renderer) {
	if renderer == nil {
		return
	}
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := renderer.ValidateTemplates(ctx); err != nil {
			if errors.Is(err, email.ErrBundleNotFound) && siteconfig.Load(e.App).ResendAPIKey == "" {
				e.App.Logger().Warn("email bundle not found; skipping startup email template validation", "error", err)
				return e.Next()
			}
			return fmt.Errorf("validate required email templates: %w", err)
		}
		return e.Next()
	})
}

func registerStatic(app core.App, dir string) {
	pbadapter.RegisterSite(app, pbadapter.SiteConfig{
		PublicDir:         dir,
		AllowMissingBuild: true,
		Origin:            siteconfig.CanonicalOrigin(app),
		Renderer: pbssr.Config{
			Fetch: fetch.Config{
				AllowFetch:           allowSiteSSRFetch,
				DisableOutboundFetch: true,
			},
		},
		Cache: siteCacheConfig(),
		InvalidateCollections: []string{
			"events",
			"newsletter_issues",
			"issue_picks",
			"issue_events",
			"featured_projects",
			"site_settings",
		},
		IsPage: isSitePagePath,
		Handler: pbadapter.HandlerOptions{Options: func(re *core.RequestEvent) (pbssr.FetchOptions, error) {
			return pbssr.FetchOptions{Origin: siteconfig.CanonicalOrigin(re.App)}, nil
		}},
	})
}

func siteCacheConfig() *pbssr.CacheConfig {
	allow, err := pbssr.AllowCacheRoutes(
		"/",
		"/events", "/events/", "/events/{slug}", "/events/{slug}/",
		"/newsletter", "/newsletter/", "/newsletter/{slug}", "/newsletter/{slug}/",
		"/tools/patterns",
	)
	if err != nil {
		panic(err)
	}
	return &pbssr.CacheConfig{
		Allow:                allow,
		TTL:                  30 * time.Second,
		StaleWhileRevalidate: 2 * time.Minute,
		MaxEntries:           500,
		MaxBytes:             32 << 20,
		StatusCodes: []int{
			http.StatusOK,
			http.StatusMovedPermanently,
			http.StatusPermanentRedirect,
		},
	}
}

func isSitePagePath(req *http.Request) bool {
	if req == nil || req.URL == nil {
		return false
	}
	p := req.URL.Path
	if strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/_/") {
		return false
	}
	switch p {
	case "/events.atom", "/events.ics", "/newsletter.atom":
		return false
	}
	if strings.Contains(p, ".") {
		return false
	}
	return true
}

var siteSSRFetchRoutes = []string{
	"GET /api/site/info",
	"GET /api/site/home",
	"GET /api/site/issues",
	"GET /api/site/events",
	"GET /api/site/issues/{slug}",
	"GET /api/site/events/{slug}",
}

var allowSiteSSRFetch = mustAllowRoutes(siteSSRFetchRoutes...)

func mustAllowRoutes(patterns ...string) func(*http.Request) bool {
	allow, err := fetch.AllowRoutes(patterns...)
	if err != nil {
		panic(err)
	}
	return allow
}
