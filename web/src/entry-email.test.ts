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

  it('renders every structured block type cleanly and blocks javascript links', async () => {
    const rendered = await emails.render('issue', {
      origin: 'https://webdavao.org',
      issueNumber: 5,
      emailSubject: 'Custom Email Subject Override',
      title: 'Structured Blocks Issue',
      webUrl: 'https://webdavao.org/newsletter/issue-05',
      intro: '',
      unsubscribeUrl: '{{{RESEND_UNSUBSCRIBE_URL}}}',
      mediaUrls: {
        'shot.png': 'https://webdavao.org/api/media/email/newsletter_issues/abc/shot.png',
        'bad.svg': 'https://webdavao.org/api/files/newsletter_issues/abc/bad.svg',
      },
      document: {
        version: 1,
        blocks: [
          {
            id: 'p1',
            type: 'paragraph',
            children: [
              { type: 'text', text: 'Bold', marks: ['bold'] },
              { type: 'text', text: ' and ' },
              { type: 'text', text: 'italic', marks: ['italic'] },
              { type: 'text', text: ' and ' },
              { type: 'text', text: 'code()', marks: ['code'] },
              { type: 'text', text: ' with ' },
              { type: 'link', href: 'https://example.org', children: [{ type: 'text', text: 'safe link' }] },
              { type: 'text', text: ' and ' },
              { type: 'link', href: 'javascript:alert(1)', children: [{ type: 'text', text: 'blocked link' }] },
            ],
          },
          { id: 'h2', type: 'heading', level: 2, text: 'Section Heading' },
          { id: 'h3', type: 'heading', level: 3, text: 'Subheading' },
          {
            id: 'lc1',
            type: 'linkCard',
            kind: 'launch',
            title: 'Launched Tool',
            url: 'https://tool.example.org',
            note: 'Great new launch.',
            body: [[{ type: 'text', text: 'Body paragraph inside card.' }]],
          },
          {
            id: 'lc-bad',
            type: 'linkCard',
            kind: 'link',
            title: 'Unsafe Card',
            url: 'javascript:alert(2)',
          },
          {
            id: 'img1',
            type: 'image',
            mediaFile: 'shot.png',
            alt: 'Screenshot alt text',
            caption: 'Image caption text',
          },
          {
            id: 'img-svg',
            type: 'image',
            mediaFile: 'bad.svg',
            alt: 'Should not render SVG in email',
          },
          {
            id: 'co1',
            type: 'callout',
            tone: 'highlight',
            title: 'Heads up',
            children: [{ type: 'text', text: 'Callout body text.' }],
          },
          {
            id: 'ul1',
            type: 'list',
            ordered: false,
            items: [
              [{ type: 'text', text: 'Bullet one' }],
              [{ type: 'text', text: 'Bullet two' }],
            ],
          },
          {
            id: 'ol1',
            type: 'list',
            ordered: true,
            items: [[{ type: 'text', text: 'Numbered one' }]],
          },
          { id: 'd1', type: 'divider' },
        ],
      },
      events: [
        {
          title: 'Local Event',
          url: 'https://webdavao.org/events/local/',
          whenLabel: 'Jan 10, 6:00 PM',
          locationLabel: 'Davao City',
          scope: 'davao',
          localEventSlug: 'local',
          localEventIcsUrl: 'https://webdavao.org/events/local/event.ics',
          localEventOpenAjangUrl: 'https://webdavao.org/events/local/event.openajang.json',
        },
        {
          title: 'External Event',
          url: 'https://partner.example/ev',
          whenLabel: 'Jan 12',
          locationLabel: 'Online',
          scope: 'online',
          icsUrl: 'https://partner.example/ev.ics',
          openajangUrl: 'https://partner.example/ev.json',
        },
      ],
    });

    expect(rendered.subject).toBe('Custom Email Subject Override');
    expect(rendered.html).toContain('Section Heading');
    expect(rendered.html).toContain('Subheading');
    expect(rendered.html).toContain('Launched Tool');
    expect(rendered.html).toContain('tool.example.org');
    expect(rendered.html).toContain('Body paragraph inside card.');
    expect(rendered.html).toContain('Screenshot alt text');
    expect(rendered.html).toContain('Image caption text');
    expect(rendered.html).toContain('Heads up');
    expect(rendered.html).toContain('Callout body text.');
    expect(rendered.html).toContain('Bullet one');
    expect(rendered.html).toContain('Numbered one');
    expect(rendered.html).toContain('Add to calendar');
    expect(rendered.html).toContain('OpenAjang JSON');
    expect(rendered.html).toMatch(/font-size:\s*20px/i);
    expect(rendered.html).not.toContain('javascript:');
    expect(rendered.html).not.toContain('bad.svg');
    expect(rendered.text).not.toContain('<');
    expect(rendered.text.toLowerCase()).toContain('section heading');
    expect(rendered.text).toContain('Launched Tool');
    expect(rendered.text).toContain('Heads up');
    expect(rendered.text).toContain('Bullet one');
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
