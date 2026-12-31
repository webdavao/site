package mail

import (
	"context"
	"errors"
	"testing"

	"github.com/nedpals/pbssr/email"
	"github.com/nedpals/pbssr/runtime"
	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/siteconfig"
)

func TestEmailRendererConfigLimitsAreNotSilentlyReplaced(t *testing.T) {
	invalid := NewPBSSRRendererWithConfig(email.Config{
		Runtime: runtime.Config{
			Bundle:        runtime.BundleBytes("entry-email.cjs", []byte(`globalThis.__PB_EMAIL__ = { render() { return { html: "<p>ok</p>" }; }, list() { return [{ name: "issue" }]; } };`)),
			RenderTimeout: -2,
		},
	})
	defer invalid.Close()
	if err := invalid.ValidateTemplates(t.Context()); !errors.Is(err, email.ErrInvalidConfig) {
		t.Fatalf("negative RenderTimeout = %v, want ErrInvalidConfig (not replaced with 15s)", err)
	}

	noTimeout := NewPBSSRRendererWithConfig(email.Config{
		Runtime: runtime.Config{
			Bundle:        runtime.BundleBytes("entry-email.cjs", []byte(`globalThis.__PB_EMAIL__ = { render() { return { html: "<p>ok</p>" }; }, list() { return [{ name: "issue" }, { name: "welcome" }, { name: "confirmSubscription" }, { name: "submissionAlert" }]; } };`)),
			RenderTimeout: runtime.NoTimeout,
		},
	})
	defer noTimeout.Close()
	if err := noTimeout.ValidateTemplates(t.Context()); err != nil {
		t.Fatalf("NoTimeout sentinel must validate: %v", err)
	}
}

func TestEmailRendererExecution(t *testing.T) {
	for _, tc := range []struct {
		name      string
		execution runtime.Execution
		want      int64
	}{
		{"default fresh", nil, 2},
		{"explicit pool", runtime.PoolConfig{MaxIdle: 1}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			renderer := NewPBSSRRendererWithConfig(email.Config{Runtime: runtime.Config{
				Execution: tc.execution,
				Bundle: runtime.BundleBytes("entry-email.cjs", []byte(`globalThis.__PB_EMAIL__ = {
					render() { return {html: "<p>ok</p>"}; },
					list() { return [{name:"issue"}, {name:"welcome"}, {name:"confirmSubscription"}, {name:"submissionAlert"}]; }
				};`)),
			}})
			defer renderer.Close()
			for range 2 {
				if err := renderer.ValidateTemplates(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			if got := renderer.inner.Runtime().Stats().VMCreations; got != tc.want {
				t.Fatalf("VM creations = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestEmailFallbackSubjectWording(t *testing.T) {
	emptySubjectBundle := []byte(`globalThis.__PB_EMAIL__ = {
		list() { return [{ name: "issue" }, { name: "welcome" }, { name: "confirmSubscription" }, { name: "submissionAlert" }]; },
		render(name, props) {
			return {
				subject: "   ",
				html: "<html><body>" + name + ":" + (props.title || props.email || "") + "</body></html>",
				text: name + ":" + (props.title || props.email || ""),
			};
		},
	};`)
	renderer := NewPBSSRRendererWithConfig(email.Config{
		Runtime: runtime.Config{Bundle: runtime.BundleBytes("empty-subject.cjs", emptySubjectBundle)},
	})
	t.Cleanup(func() { _ = renderer.Close() })

	ctx := context.Background()
	numbered, err := renderer.RenderIssue(ctx, NewsletterIssueEmailProps{IssueNumber: 7, Title: "Davao Build Night"})
	if err != nil {
		t.Fatal(err)
	}
	if numbered.Subject != "webDavao Newsletter #7: Davao Build Night" {
		t.Fatalf("numbered issue fallback subject = %q", numbered.Subject)
	}

	unnumbered, err := renderer.RenderIssue(ctx, NewsletterIssueEmailProps{Title: "Special Edition"})
	if err != nil {
		t.Fatal(err)
	}
	if unnumbered.Subject != "webDavao Newsletter: Special Edition" {
		t.Fatalf("unnumbered issue fallback subject = %q", unnumbered.Subject)
	}

	welcome, err := renderer.RenderWelcome(ctx, WelcomeEmailProps{Email: "user@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if welcome.Subject != "Welcome to webDavao Newsletter" {
		t.Fatalf("welcome fallback subject = %q", welcome.Subject)
	}

	confirm, err := renderer.RenderConfirmSubscription(ctx, ConfirmSubscriptionEmailProps{
		Email:      "user@example.com",
		ConfirmURL: "https://webdavao.org/subscribe/confirm?token=abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if confirm.Subject != "Confirm your subscription to webDavao Newsletter" {
		t.Fatalf("confirm fallback subject = %q", confirm.Subject)
	}

	alert, err := renderer.RenderSubmissionAlert(ctx, SubmissionAlertEmailProps{Kind: "event", Title: "CSS Meetup"})
	if err != nil {
		t.Fatal(err)
	}
	if alert.Subject != "[webDavao] New event submission: CSS Meetup" {
		t.Fatalf("submission alert fallback subject = %q", alert.Subject)
	}

	overridden, err := renderer.RenderIssue(ctx, NewsletterIssueEmailProps{
		IssueNumber:  7,
		Title:        "Davao Build Night",
		EmailSubject: "Custom Subject Line",
	})
	if err != nil {
		t.Fatal(err)
	}
	if overridden.Subject != "Custom Subject Line" {
		t.Fatalf("overridden subject = %q, want Custom Subject Line", overridden.Subject)
	}
}

func TestEmailSafeMediaURLAndIssueProps(t *testing.T) {
	gotWebP := EmailSafeMediaURL("https://webdavao.org", "/api/files/events/abc123/poster.webp")
	if gotWebP != "https://webdavao.org/api/media/email/events/abc123/poster.webp" {
		t.Fatalf("webp url = %q", gotWebP)
	}
	gotIssueWebP := EmailSafeMediaURL("https://webdavao.org", "/api/files/newsletter_issues/iss1/shot.WEBP")
	if gotIssueWebP != "https://webdavao.org/api/media/email/newsletter_issues/iss1/shot.WEBP" {
		t.Fatalf("issue webp url = %q", gotIssueWebP)
	}
	gotPNG := EmailSafeMediaURL("https://webdavao.org", "/api/files/events/abc123/poster.png")
	if gotPNG != "https://webdavao.org/api/files/events/abc123/poster.png" {
		t.Fatalf("png url = %q", gotPNG)
	}
	gotOtherCol := EmailSafeMediaURL("https://webdavao.org", "/api/files/other/abc123/pic.webp")
	if gotOtherCol != "https://webdavao.org/api/files/other/abc123/pic.webp" {
		t.Fatalf("non-allowlisted col should not rewrite: %q", gotOtherCol)
	}

	cfg := siteconfig.Config{Origin: "https://webdavao.org", ContactEmail: "hello@webdavao.org", SenderLocation: "Davao City"}
	props := IssueToEmailProps(cfg, &catalog.IssueDetail{
		IssueSummary: catalog.IssueSummary{Slug: "issue-5", IssueNumber: 5, Title: "Five"},
		Intro:        "Hello readers.",
		EmailSubject: "Issue Five Override",
		MediaURLs:    map[string]string{"shot.webp": "/api/files/newsletter_issues/iss1/shot.webp"},
		Events: []catalog.IssueEvent{
			{Title: "One", URL: "/events/one/", PosterURL: "/api/files/events/e1/p.webp", LocalEventIcsURL: "/events/one/event.ics"},
			{Title: "Two", URL: "https://partner.example/two", PosterURL: "/api/files/events/e2/p.png", OpenAjangURL: "https://partner.example/two.json"},
		},
	}, "{{{RESEND_UNSUBSCRIBE_URL}}}")

	if props.EmailSubject != "Issue Five Override" {
		t.Fatalf("EmailSubject = %q", props.EmailSubject)
	}
	if props.Document == nil || props.Document.Version != 1 || len(props.Document.Blocks) != 1 {
		t.Fatalf("expected normalized fallback document, got %+v", props.Document)
	}
	if props.MediaURLs["shot.webp"] != "https://webdavao.org/api/media/email/newsletter_issues/iss1/shot.webp" {
		t.Fatalf("MediaURLs = %+v", props.MediaURLs)
	}
	if props.Events[0].PosterURL != "https://webdavao.org/api/media/email/events/e1/p.webp" ||
		props.Events[0].LocalEventIcsURL != "https://webdavao.org/events/one/event.ics" {
		t.Fatalf("unexpected event[0]: %+v", props.Events[0])
	}
	if props.Events[1].PosterURL != "https://webdavao.org/api/files/events/e2/p.png" ||
		props.Events[1].OpenAjangURL != "https://partner.example/two.json" {
		t.Fatalf("unexpected event[1]: %+v", props.Events[1])
	}
}
