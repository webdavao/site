package mail

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/nedpals/pbssr/email"
	"github.com/nedpals/pbssr/runtime"

	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/issuedoc"
	"github.com/webdavao/site/server/internal/media"
	"github.com/webdavao/site/server/internal/siteconfig"
	"github.com/webdavao/site/server/internal/timeutil"
)

// EmailPick represents a curated link or article in a newsletter issue email.
type EmailPick struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Note    string `json:"note"`
	Content string `json:"content"`
}

// EmailEvent represents an event listing in a newsletter issue email.
type EmailEvent struct {
	Title                  string `json:"title"`
	URL                    string `json:"url"`
	WhenLabel              string `json:"whenLabel"`
	LocationLabel          string `json:"locationLabel"`
	Scope                  string `json:"scope"`
	Organizer              string `json:"organizer"`
	Note                   string `json:"note"`
	LocalEventSlug         string `json:"localEventSlug,omitempty"`
	PosterURL              string `json:"posterUrl,omitempty"`
	OpenAjangURL           string `json:"openajangUrl,omitempty"`
	IcsURL                 string `json:"icsUrl,omitempty"`
	LocalEventOpenAjangURL string `json:"localEventOpenAjangUrl,omitempty"`
	LocalEventIcsURL       string `json:"localEventIcsUrl,omitempty"`
}

// EmailProject represents a featured local project in a newsletter issue email.
type EmailProject struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	RepoURL string `json:"repoUrl"`
	Builder string `json:"builder"`
	Summary string `json:"summary"`
}

// NewsletterIssueEmailProps matches the "issue" template contract in web/src/entry-email.tsx.
type NewsletterIssueEmailProps struct {
	SiteName           string             `json:"siteName"`
	Origin             string             `json:"origin"`
	ContactEmail       string             `json:"contactEmail"`
	SenderLocation     string             `json:"senderLocation,omitempty"`
	IssueNumber        int                `json:"issueNumber"`
	Slug               string             `json:"slug"`
	Title              string             `json:"title"`
	Summary            string             `json:"summary"`
	Intro              string             `json:"intro"`
	Document           *issuedoc.Document `json:"document,omitempty"`
	MediaURLs          map[string]string  `json:"mediaUrls,omitempty"`
	EmailSubject       string             `json:"emailSubject,omitempty"`
	ScheduledFor       string             `json:"scheduledFor,omitempty"`
	SendState          string             `json:"sendState,omitempty"`
	PublishedDateLabel string             `json:"publishedDateLabel"`
	WebURL             string             `json:"webUrl"`
	UnsubscribeURL     string             `json:"unsubscribeUrl"`
	IsSample           bool               `json:"isSample"`
	Picks              []EmailPick        `json:"picks"`
	Events             []EmailEvent       `json:"events"`
	FeaturedProjects   []EmailProject     `json:"featuredProjects"`
}

// WelcomeLatestIssue identifies the latest non-sample published issue linked from a welcome email.
type WelcomeLatestIssue struct {
	IssueNumber int    `json:"issueNumber,omitempty"`
	Title       string `json:"title"`
	URL         string `json:"url"`
}

// WelcomeEmailProps matches the "welcome" template contract in web/src/entry-email.tsx.
type WelcomeEmailProps struct {
	SiteName         string              `json:"siteName"`
	Origin           string              `json:"origin"`
	ContactEmail     string              `json:"contactEmail"`
	Email            string              `json:"email"`
	LatestIssue      *WelcomeLatestIssue `json:"latestIssue,omitempty"`
	CadenceAdjective string              `json:"cadenceAdjective,omitempty"`
	ScheduleSentence string              `json:"scheduleSentence,omitempty"`
	SenderLocation   string              `json:"senderLocation,omitempty"`
}

// ConfirmSubscriptionEmailProps matches the "confirmSubscription" template contract in web/src/entry-email.tsx.
type ConfirmSubscriptionEmailProps struct {
	SiteName         string `json:"siteName"`
	Origin           string `json:"origin"`
	ContactEmail     string `json:"contactEmail"`
	Email            string `json:"email,omitempty"`
	ConfirmURL       string `json:"confirmUrl"`
	ScheduleSentence string `json:"scheduleSentence,omitempty"`
	SenderLocation   string `json:"senderLocation,omitempty"`
	ExpiresInHours   int    `json:"expiresInHours,omitempty"`
}

// SubmissionAlertEmailProps matches the "submissionAlert" template contract in web/src/entry-email.tsx.
type SubmissionAlertEmailProps struct {
	Origin         string `json:"origin"`
	Kind           string `json:"kind"`
	Title          string `json:"title"`
	URL            string `json:"url"`
	LocationLabel  string `json:"locationLabel,omitempty"`
	WhenLabel      string `json:"whenLabel,omitempty"`
	Description    string `json:"description"`
	SubmitterName  string `json:"submitterName,omitempty"`
	SubmitterEmail string `json:"submitterEmail,omitempty"`
	AdminURL       string `json:"adminUrl"`
}

var (
	newsletterIssueEmailTemplate     = email.NewTemplate[NewsletterIssueEmailProps]("issue")
	welcomeEmailTemplate             = email.NewTemplate[WelcomeEmailProps]("welcome")
	confirmSubscriptionEmailTemplate = email.NewTemplate[ConfirmSubscriptionEmailProps]("confirmSubscription")
	submissionAlertEmailTemplate     = email.NewTemplate[SubmissionAlertEmailProps]("submissionAlert")
)

var requiredEmailTemplates = []string{
	newsletterIssueEmailTemplate.Name,
	welcomeEmailTemplate.Name,
	confirmSubscriptionEmailTemplate.Name,
	submissionAlertEmailTemplate.Name,
}

// Renderer renders transactional and newsletter emails behind a port interface.
type Renderer interface {
	ValidateTemplates(ctx context.Context) error
	RenderIssue(ctx context.Context, props NewsletterIssueEmailProps) (email.Message, error)
	RenderWelcome(ctx context.Context, props WelcomeEmailProps) (email.Message, error)
	RenderConfirmSubscription(ctx context.Context, props ConfirmSubscriptionEmailProps) (email.Message, error)
	RenderSubmissionAlert(ctx context.Context, props SubmissionAlertEmailProps) (email.Message, error)
	Close() error
	Shutdown(ctx context.Context) error
}

// PBSSRRenderer renders React Email templates in-process via pbssr/email.
type PBSSRRenderer struct {
	inner *email.Renderer
}

var _ Renderer = (*PBSSRRenderer)(nil)

// NewPBSSRRenderer creates a production PBSSRRenderer rooted at publicDir.
func NewPBSSRRenderer(publicDir string, dev bool) *PBSSRRenderer {
	return NewPBSSRRendererWithConfig(email.Config{
		Dir: publicDir,
		Dev: dev,
		Runtime: runtime.Config{
			RenderTimeout:  15 * time.Second,
			AcquireTimeout: 5 * time.Second,
		},
	})
}

// NewPBSSRRendererWithConfig creates a PBSSRRenderer using an explicit pbssr/email config.
func NewPBSSRRendererWithConfig(cfg email.Config) *PBSSRRenderer {
	// Preserve explicit limits and documented sentinels (runtime.NoTimeout etc.);
	// only a zero RenderTimeout receives the app's bounded default.
	if cfg.Runtime.RenderTimeout == 0 {
		cfg.Runtime.RenderTimeout = 15 * time.Second
	}
	return &PBSSRRenderer{inner: email.New(cfg)}
}

// ValidateTemplates verifies that the configured email bundle registers all required templates.
func (r *PBSSRRenderer) ValidateTemplates(ctx context.Context) error {
	if r == nil || r.inner == nil {
		return errors.New("email renderer is not configured")
	}
	return r.inner.ValidateTemplates(ctx, requiredEmailTemplates...)
}

// RenderIssue renders a newsletter issue email with a fallback subject if blank.
func (r *PBSSRRenderer) RenderIssue(ctx context.Context, props NewsletterIssueEmailProps) (email.Message, error) {
	if r == nil || r.inner == nil {
		return email.Message{}, errors.New("email renderer is not configured")
	}
	msg, err := newsletterIssueEmailTemplate.Render(ctx, r.inner, props)
	if err != nil {
		return email.Message{}, err
	}
	if override := strings.TrimSpace(props.EmailSubject); override != "" {
		msg.Subject = override
	} else {
		msg.Subject = strings.TrimSpace(msg.Subject)
	}
	if msg.Subject == "" {
		if props.IssueNumber > 0 {
			msg.Subject = fmt.Sprintf("%s #%d: %s", siteconfig.NewsletterName, props.IssueNumber, props.Title)
		} else {
			msg.Subject = fmt.Sprintf("%s: %s", siteconfig.NewsletterName, props.Title)
		}
	}
	return msg, nil
}

// RenderWelcome renders a welcome email with a fallback subject if blank.
func (r *PBSSRRenderer) RenderWelcome(ctx context.Context, props WelcomeEmailProps) (email.Message, error) {
	if r == nil || r.inner == nil {
		return email.Message{}, errors.New("email renderer is not configured")
	}
	msg, err := welcomeEmailTemplate.Render(ctx, r.inner, props)
	if err != nil {
		return email.Message{}, err
	}
	msg.Subject = strings.TrimSpace(msg.Subject)
	if msg.Subject == "" {
		msg.Subject = "Welcome to " + siteconfig.NewsletterName
	}
	return msg, nil
}

// RenderConfirmSubscription renders a double opt-in confirmation email with a fallback subject if blank.
func (r *PBSSRRenderer) RenderConfirmSubscription(ctx context.Context, props ConfirmSubscriptionEmailProps) (email.Message, error) {
	if r == nil || r.inner == nil {
		return email.Message{}, errors.New("email renderer is not configured")
	}
	msg, err := confirmSubscriptionEmailTemplate.Render(ctx, r.inner, props)
	if err != nil {
		return email.Message{}, err
	}
	msg.Subject = strings.TrimSpace(msg.Subject)
	if msg.Subject == "" {
		msg.Subject = "Confirm your subscription to " + siteconfig.NewsletterName
	}
	return msg, nil
}

// RenderSubmissionAlert renders an admin alert email for a new community submission.
func (r *PBSSRRenderer) RenderSubmissionAlert(ctx context.Context, props SubmissionAlertEmailProps) (email.Message, error) {
	if r == nil || r.inner == nil {
		return email.Message{}, errors.New("email renderer is not configured")
	}
	msg, err := submissionAlertEmailTemplate.Render(ctx, r.inner, props)
	if err != nil {
		return email.Message{}, err
	}
	msg.Subject = strings.TrimSpace(msg.Subject)
	if msg.Subject == "" {
		msg.Subject = fmt.Sprintf("[webDavao] New %s submission: %s", props.Kind, props.Title)
	}
	return msg, nil
}

func (r *PBSSRRenderer) Close() error {
	if r == nil || r.inner == nil {
		return nil
	}
	return r.inner.Close()
}

func (r *PBSSRRenderer) Shutdown(ctx context.Context) error {
	if r == nil || r.inner == nil {
		return nil
	}
	return r.inner.Shutdown(ctx)
}

// EmailSafeMediaURL absolutizes a PocketBase file URL and routes .webp images from
// allowlisted collections through /api/media/email so email clients receive PNG bytes.
func EmailSafeMediaURL(origin, rawURL string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "/api/files/") {
		rest := strings.TrimPrefix(trimmed, "/api/files/")
		parts := strings.SplitN(rest, "/", 3)
		if len(parts) == 3 && (parts[0] == "events" || parts[0] == "newsletter_issues") {
			filename := parts[2]
			if idx := strings.IndexAny(filename, "?#"); idx >= 0 {
				filename = filename[:idx]
			}
			if media.IsWebP(filename) {
				return siteconfig.AbsoluteURL(origin, "/api/media/email/"+rest)
			}
		}
	}
	return siteconfig.AbsoluteURL(origin, trimmed)
}

// IssueToEmailProps converts a catalog.IssueDetail into React Email template props.
func IssueToEmailProps(cfg siteconfig.Config, issue *catalog.IssueDetail, unsubscribeURL string) NewsletterIssueEmailProps {
	picks := make([]EmailPick, 0, len(issue.Picks))
	for _, p := range issue.Picks {
		picks = append(picks, EmailPick{
			Kind:    p.Kind,
			Title:   p.Title,
			URL:     p.URL,
			Note:    p.Note,
			Content: p.Content,
		})
	}

	events := make([]EmailEvent, 0, len(issue.Events))
	for _, ev := range issue.Events {
		evURL := strings.TrimSpace(ev.URL)
		if evURL != "" {
			evURL = siteconfig.AbsoluteURL(cfg.Origin, evURL)
		}
		posterURL := EmailSafeMediaURL(cfg.Origin, ev.PosterURL)
		localOpenAjang := strings.TrimSpace(ev.LocalEventOpenAjangURL)
		if localOpenAjang != "" {
			localOpenAjang = siteconfig.AbsoluteURL(cfg.Origin, localOpenAjang)
		}
		localIcs := strings.TrimSpace(ev.LocalEventIcsURL)
		if localIcs != "" {
			localIcs = siteconfig.AbsoluteURL(cfg.Origin, localIcs)
		}
		events = append(events, EmailEvent{
			Title:                  ev.Title,
			URL:                    evURL,
			WhenLabel:              ev.WhenLabel,
			LocationLabel:          ev.LocationLabel,
			Scope:                  ev.Scope,
			Organizer:              ev.Organizer,
			Note:                   ev.Note,
			LocalEventSlug:         ev.LocalEventSlug,
			PosterURL:              posterURL,
			OpenAjangURL:           ev.OpenAjangURL,
			IcsURL:                 ev.IcsURL,
			LocalEventOpenAjangURL: localOpenAjang,
			LocalEventIcsURL:       localIcs,
		})
	}

	projects := make([]EmailProject, 0, len(issue.FeaturedProjects))
	for _, proj := range issue.FeaturedProjects {
		projects = append(projects, EmailProject{
			Name:    proj.Name,
			URL:     proj.URL,
			RepoURL: proj.RepoURL,
			Builder: proj.Builder,
			Summary: proj.Summary,
		})
	}

	var mediaURLs map[string]string
	if len(issue.MediaURLs) > 0 {
		mediaURLs = make(map[string]string, len(issue.MediaURLs))
		for filename, u := range issue.MediaURLs {
			mediaURLs[filename] = EmailSafeMediaURL(cfg.Origin, u)
		}
	}

	docCopy := issue.Document
	if docCopy.Version == 0 {
		legacyPicks := make([]issuedoc.LegacyPick, 0, len(issue.Picks))
		for _, p := range issue.Picks {
			legacyPicks = append(legacyPicks, issuedoc.LegacyPick{
				ID:      p.ID,
				Kind:    p.Kind,
				Title:   p.Title,
				URL:     p.URL,
				Note:    p.Note,
				Content: p.Content,
			})
		}
		docCopy = issuedoc.NormalizeIssue(nil, issue.Intro, legacyPicks)
	}

	return NewsletterIssueEmailProps{
		SiteName:           siteconfig.NewsletterName,
		Origin:             cfg.Origin,
		ContactEmail:       cfg.ContactEmail,
		SenderLocation:     cfg.SenderLocation,
		IssueNumber:        issue.IssueNumber,
		Slug:               issue.Slug,
		Title:              issue.Title,
		Summary:            issue.Summary,
		Intro:              issue.Intro,
		Document:           &docCopy,
		MediaURLs:          mediaURLs,
		EmailSubject:       strings.TrimSpace(issue.EmailSubject),
		ScheduledFor:       strings.TrimSpace(issue.ScheduledFor),
		SendState:          strings.TrimSpace(issue.SendState),
		PublishedDateLabel: timeutil.FormatPublishedDateLabel(issue.PublishedAt),
		WebURL:             siteconfig.AbsoluteURL(cfg.Origin, "/newsletter/"+url.PathEscape(issue.Slug)),
		UnsubscribeURL:     unsubscribeURL,
		IsSample:           issue.IsSample,
		Picks:              picks,
		Events:             events,
		FeaturedProjects:   projects,
	}
}
