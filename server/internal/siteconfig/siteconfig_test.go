package siteconfig

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	_ "github.com/webdavao/site/server/migrations"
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
	t.Setenv("REPLY_TO_EMAIL", "")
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
	if cfg.ReplyToEmail != "hello@webdavao.org" {
		t.Fatalf("ReplyToEmail = %q, want hello@webdavao.org", cfg.ReplyToEmail)
	}
	if cfg.AdminNotifyEmail != "hello@webdavao.org" {
		t.Fatalf("AdminNotifyEmail = %q, want hello@webdavao.org", cfg.AdminNotifyEmail)
	}
	if cfg.CadenceAdjective != DefaultCadenceAdjective {
		t.Fatalf("CadenceAdjective = %q, want %q", cfg.CadenceAdjective, DefaultCadenceAdjective)
	}
	if cfg.ScheduleSentence != DefaultScheduleSentence {
		t.Fatalf("ScheduleSentence = %q, want %q", cfg.ScheduleSentence, DefaultScheduleSentence)
	}
	if cfg.SenderLocation != DefaultSenderLocation {
		t.Fatalf("SenderLocation = %q, want %q", cfg.SenderLocation, DefaultSenderLocation)
	}
	if cfg.NoticeVersion != DefaultNoticeVersion {
		t.Fatalf("NoticeVersion = %q, want %q", cfg.NoticeVersion, DefaultNoticeVersion)
	}
	if ICSProdID != "-//webDavao//webdavao.org//EN" {
		t.Fatalf("ICSProdID = %q", ICSProdID)
	}
}

func TestSiteSettingsOverridesAndReplyToFallback(t *testing.T) {
	t.Setenv("CONTACT_EMAIL", "contact@example.org")
	t.Setenv("REPLY_TO_EMAIL", "reply-env@example.org")

	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)

	// When reply_to_email is blank in site_settings, falls back to REPLY_TO_EMAIL env.
	cfg := Load(app)
	if cfg.ReplyToEmail != "reply-env@example.org" {
		t.Fatalf("ReplyToEmail = %q, want reply-env@example.org", cfg.ReplyToEmail)
	}
	if cfg.CadenceAdjective != "weekly" {
		t.Fatalf("CadenceAdjective = %q, want weekly", cfg.CadenceAdjective)
	}

	col, err := app.FindCollectionByNameOrId("site_settings")
	if err != nil {
		t.Fatalf("expected site_settings collection from migration: %v", err)
	}
	var records = make([]*core.Record, 0)
	if err := app.RecordQuery(col.Name).Limit(1).All(&records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 seeded site_settings row, got %d", len(records))
	}
	rec := records[0]
	rec.Set("cadence_adjective", "biweekly")
	rec.Set("schedule_sentence", "We send one email every two weeks.")
	rec.Set("sender_location", "Davao City, PH")
	rec.Set("reply_to_email", "editors@webdavao.org")
	rec.Set("notice_version", "2027-01")
	if err := app.Save(rec); err != nil {
		t.Fatal(err)
	}

	cfg = Load(app)
	if cfg.CadenceAdjective != "biweekly" {
		t.Fatalf("CadenceAdjective = %q, want biweekly", cfg.CadenceAdjective)
	}
	if cfg.ScheduleSentence != "We send one email every two weeks." {
		t.Fatalf("ScheduleSentence = %q", cfg.ScheduleSentence)
	}
	if cfg.SenderLocation != "Davao City, PH" {
		t.Fatalf("SenderLocation = %q", cfg.SenderLocation)
	}
	if cfg.ReplyToEmail != "editors@webdavao.org" {
		t.Fatalf("ReplyToEmail = %q, want editors@webdavao.org", cfg.ReplyToEmail)
	}
	if cfg.NoticeVersion != "2027-01" {
		t.Fatalf("NoticeVersion = %q, want 2027-01", cfg.NoticeVersion)
	}
}
