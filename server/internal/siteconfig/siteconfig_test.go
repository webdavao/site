package siteconfig

import (
	"testing"

	"github.com/pocketbase/pocketbase/tests"
)

func TestCanonicalOriginResolution(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)

	t.Run("defaults to DefaultOrigin when unset and app URL is local", func(t *testing.T) {
		t.Setenv("PUBLIC_ORIGIN", "")
		app.Settings().Meta.AppURL = "http://localhost:8090"
		if got := CanonicalOrigin(app); got != DefaultOrigin {
			t.Fatalf("CanonicalOrigin = %q, want %q", got, DefaultOrigin)
		}
	})

	t.Run("uses non-local PocketBase Meta.AppURL when PUBLIC_ORIGIN is unset", func(t *testing.T) {
		t.Setenv("PUBLIC_ORIGIN", "")
		app.Settings().Meta.AppURL = "https://community.example.org/"
		if got := CanonicalOrigin(app); got != "https://community.example.org" {
			t.Fatalf("CanonicalOrigin = %q, want https://community.example.org", got)
		}
	})

	t.Run("PUBLIC_ORIGIN takes precedence over Meta.AppURL", func(t *testing.T) {
		t.Setenv("PUBLIC_ORIGIN", "https://www.webdavao.org/")
		app.Settings().Meta.AppURL = "https://community.example.org"
		if got := CanonicalOrigin(app); got != "https://www.webdavao.org" {
			t.Fatalf("CanonicalOrigin = %q, want https://www.webdavao.org", got)
		}
	})

	t.Run("ignores invalid PUBLIC_ORIGIN values", func(t *testing.T) {
		t.Setenv("PUBLIC_ORIGIN", "https://user:pass@example.com/sub?x=1")
		app.Settings().Meta.AppURL = "https://community.example.org"
		if got := CanonicalOrigin(app); got != "https://community.example.org" {
			t.Fatalf("CanonicalOrigin = %q, want https://community.example.org", got)
		}
	})
}

func TestAbsoluteURLAndDefaults(t *testing.T) {
	cases := []struct {
		origin, path, want string
	}{
		{"https://webdavao.org", "/events", "https://webdavao.org/events"},
		{"https://webdavao.org/", "events/meetup/", "https://webdavao.org/events/meetup/"},
		{"", "/newsletter", "https://webdavao.org/newsletter"},
		{"https://webdavao.org", "", "https://webdavao.org"},
		{"https://webdavao.org", "https://other.example/x", "https://other.example/x"},
	}
	for _, tc := range cases {
		if got := AbsoluteURL(tc.origin, tc.path); got != tc.want {
			t.Errorf("AbsoluteURL(%q, %q) = %q, want %q", tc.origin, tc.path, got, tc.want)
		}
	}

	t.Setenv("PUBLIC_ORIGIN", "")
	t.Setenv("RESEND_FROM", "")
	t.Setenv("CONTACT_EMAIL", "")
	t.Setenv("ADMIN_NOTIFY_EMAIL", "")

	cfg := Load(nil)
	if cfg.Origin != DefaultOrigin {
		t.Fatalf("Origin = %q, want %q", cfg.Origin, DefaultOrigin)
	}
	if cfg.ResendFrom != DefaultResendFrom {
		t.Fatalf("ResendFrom = %q, want %q", cfg.ResendFrom, DefaultResendFrom)
	}
	if cfg.ResendFrom != "webDavao Newsletter <newsletter@webdavao.org>" {
		t.Fatalf("DefaultResendFrom casing = %q", cfg.ResendFrom)
	}
	if cfg.AdminNotifyEmail != "hello@webdavao.org" {
		t.Fatalf("AdminNotifyEmail = %q, want hello@webdavao.org", cfg.AdminNotifyEmail)
	}
	if ICSProdID != "-//webDavao//webdavao.org//EN" {
		t.Fatalf("ICSProdID = %q", ICSProdID)
	}
}
