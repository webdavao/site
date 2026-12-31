package mail

import (
	"context"
	"errors"
	"testing"

	"github.com/nedpals/pbssr/email"
	"github.com/nedpals/pbssr/runtime"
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
}
