import { describe, expect, it } from 'vitest';
import emails from './entry-email';
import { ConfirmSubscriptionEmail } from './emails/ConfirmSubscriptionEmail';
import { NewsletterIssueEmail } from './emails/NewsletterIssueEmail';
import { SubmissionAlertEmail } from './emails/SubmissionAlertEmail';
import { WelcomeEmail } from './emails/WelcomeEmail';

describe('entry-email', () => {
  it('lists issue, welcome, confirmSubscription, and submissionAlert templates', () => {
    const list = emails.list();
    expect(list.map((entry) => entry.name)).toEqual([
      'issue',
      'welcome',
      'confirmSubscription',
      'submissionAlert',
    ]);
  });

  it('renders newsletter issue email with subject, Read on the web, verbatim Resend unsubscribe placeholder, and inlined styles', async () => {
    const rendered = await emails.render('issue', NewsletterIssueEmail.PreviewProps);

    expect(rendered.subject).toBe(
      'webDavao Newsletter #01: Local-first SQLite in the browser, CSS anchor positioning, and December meetups',
    );
    expect(rendered.html).toContain('Read on the web');
    expect(rendered.html).toContain('{{{RESEND_UNSUBSCRIBE_URL}}}');
    expect(rendered.html).toContain('https://webdavao.org/newsletter/issue-01');
    expect(rendered.html).toMatch(/style="[^"]*background-color:(rgb\(240,255,239\)|#f0ffef)/i);
    expect(rendered.text.toLowerCase()).toContain('local-first sqlite in the browser');
    expect(rendered.text).not.toContain('<');
  });

  it('renders welcome email with subject, latest issue link, cadence copy, location, and clean plain text', async () => {
    const rendered = await emails.render('welcome', WelcomeEmail.PreviewProps);

    expect(rendered.subject).toBe('Welcome to webDavao Newsletter');
    expect(rendered.html).toContain('dev@davao.example');
    expect(rendered.html).toContain('We send one email a week.');
    expect(rendered.html).toContain('Davao City, Philippines');
    expect(rendered.html).toContain('https://webdavao.org/newsletter/issue-01');
    expect(rendered.html).toContain('https://webdavao.org/events');
    expect(rendered.html).toContain('https://webdavao.org/submit');
    expect(rendered.text.toLowerCase()).toContain('welcome to webdavao newsletter');
    expect(rendered.text).not.toContain('<');
  });

  it('renders welcome email with Go-shaped latestIssue object without issueNumber', async () => {
    const rendered = await emails.render('welcome', {
      siteName: 'webDavao Newsletter',
      origin: 'https://webdavao.org',
      contactEmail: 'hello@webdavao.org',
      email: 'dev@davao.example',
      latestIssue: {
        title: 'Local-first demos and December meetups',
        url: 'https://webdavao.org/newsletter/issue-01',
      },
      scheduleSentence: 'We send one email every two weeks.',
      senderLocation: 'Davao City, Philippines',
    });

    expect(rendered.subject).toBe('Welcome to webDavao Newsletter');
    expect(rendered.html).toContain('We send one email every two weeks.');
    expect(rendered.html).toContain('Local-first demos and December meetups');
    expect(rendered.html).toContain('https://webdavao.org/newsletter/issue-01');
    expect(rendered.html).not.toContain('Issue #');
  });

  it('renders confirmSubscription email with subject, 48-hour notice, confirm URL, location, and clean plain text', async () => {
    const rendered = await emails.render('confirmSubscription', ConfirmSubscriptionEmail.PreviewProps);

    expect(rendered.subject).toBe('Confirm your subscription to webDavao Newsletter');
    expect(rendered.html).toContain('Confirm my subscription');
    expect(rendered.html).toContain('https://webdavao.org/subscribe/confirm?token=sample-confirmation-token');
    expect(rendered.html).toContain('48 hours');
    expect(rendered.html).toContain('We send one email a week.');
    expect(rendered.html).toContain('Davao City, Philippines');
    expect(rendered.text.toLowerCase()).toContain('confirm your subscription');
    expect(rendered.text).not.toContain('<');
  });

  it('renders submission alert email with subject, clickable url, and admin link', async () => {
    const rendered = await emails.render('submissionAlert', SubmissionAlertEmail.PreviewProps);

    expect(rendered.subject).toBe('[webDavao] New event submission: Davao Frontend Meetup #4');
    expect(rendered.html).toContain('https://events.example.org/davao-frontend-4');
    expect(rendered.html).toContain('https://webdavao.org/_/');
    expect(rendered.text.toLowerCase()).toContain('davao frontend meetup #4');
    expect(rendered.text).not.toContain('<');
  });

  it('renders a workshop or talk idea without an empty link', async () => {
    const rendered = await emails.render('submissionAlert', {
      kind: 'idea',
      title: 'Accessible forms workshop',
      description: 'Build and test a form that works well with a keyboard.',
      adminUrl: 'https://webdavao.org/_/',
    });

    expect(rendered.html).toContain('Workshop or talk idea');
    expect(rendered.html).not.toContain('href=""');
    expect(rendered.text).not.toContain('URL:');
  });
});
