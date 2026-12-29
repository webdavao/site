import { useState, type FormEvent } from 'react';
import { createFileRoute } from '@tanstack/react-router';
import { CheckCircle2 } from 'lucide-react';
import { SecondaryHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';
import { postSubmit } from '@/lib/api';
import { pageHead } from '@/lib/seo';
import type { SubmissionKind } from '@/lib/types';

const submissionTypes = {
  project: {
    label: 'Web project',
    titleLabel: 'Project name',
    linkLabel: 'Project link',
    descriptionHint: 'What does it do? Tell us who built it and what they used.',
  },
  event: {
    label: 'Tech event',
    titleLabel: 'Event title',
    linkLabel: 'Event link',
    descriptionHint: 'What’s the event about? Tell us who’s hosting and who it’s for.',
  },
  idea: {
    label: 'Workshop or talk idea',
    titleLabel: 'Proposed title',
    linkLabel: 'Supporting link (optional)',
    descriptionHint: 'What would you cover, and what could people learn or build?',
  },
} satisfies Record<SubmissionKind, {
  label: string;
  titleLabel: string;
  linkLabel: string;
  descriptionHint: string;
}>;

const submissionKinds: SubmissionKind[] = ['project', 'event', 'idea'];
const emptyDraft = { title: '', url: '', description: '' };

export const Route = createFileRoute('/submit')({
  validateSearch: ({ kind }: Record<string, unknown>): { kind?: SubmissionKind } =>
    kind === 'project' || kind === 'event' || kind === 'idea' ? { kind } : {},
  head: ({ match }) => pageHead(
    match.context.site.origin,
    '/submit',
    'Share a project, event, or workshop idea · webDavao',
    'Share a web project built in Davao, send us a tech event, or propose a workshop or talk for webDavao.',
  ),
  component: SubmitPage,
});

function SubmitPage() {
  const { kind = 'project' } = Route.useSearch();
  const navigate = Route.useNavigate();
  const [drafts, setDrafts] = useState<Partial<Record<SubmissionKind, typeof emptyDraft>>>({});
  const { title, url, description } = drafts[kind] ?? emptyDraft;
  const { titleLabel, linkLabel, descriptionHint } = submissionTypes[kind];
  const [locationLabel, setLocationLabel] = useState('');
  const [whenLabel, setWhenLabel] = useState('');
  const [submitterName, setSubmitterName] = useState('');
  const [submitterEmail, setSubmitterEmail] = useState('');
  const [website, setWebsite] = useState('');

  const [status, setStatus] = useState<'idle' | 'submitting' | 'success' | 'error'>('idle');
  const [feedback, setFeedback] = useState('');

  function updateDraft(field: keyof typeof emptyDraft, value: string) {
    setDrafts((current) => ({
      ...current,
      [kind]: { ...emptyDraft, ...current[kind], [field]: value },
    }));
  }

  function resetForm() {
    setDrafts((current) => ({ ...current, [kind]: emptyDraft }));
    if (kind === 'event') {
      setLocationLabel('');
      setWhenLabel('');
    }
    setSubmitterName('');
    setSubmitterEmail('');
    setWebsite('');
    setStatus('idle');
    setFeedback('');
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setStatus('submitting');
    setFeedback('');

    try {
      const res = await postSubmit({
        kind,
        title: title.trim(),
        url: url.trim(),
        locationLabel: kind === 'event' ? locationLabel.trim() || undefined : undefined,
        whenLabel: kind === 'event' ? whenLabel.trim() || undefined : undefined,
        description: description.trim(),
        submitterName: submitterName.trim() || undefined,
        submitterEmail: submitterEmail.trim() || undefined,
        website,
      });
      setStatus('success');
      setFeedback(res.message || 'Thanks for sharing it with us.');
    } catch (err) {
      setStatus('error');
      setFeedback(err instanceof Error ? err.message : 'We couldn’t send your submission. Please try again.');
    }
  }

  return (
    <>
      <SecondaryHeader />

      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-9 pb-14 grid gap-7">
        <header className="grid gap-2.5">
          <h1 className="text-[clamp(1.65rem,3.5vw,2.15rem)] leading-[1.2] font-bold">
            Submit to webDavao
          </h1>
          <p className="text-[var(--ink-muted)] max-w-[60ch]">
            Share a web project built in Davao or tell us about a tech event. You can also propose
            a workshop or talk for webDavao.
          </p>
        </header>

        {status === 'success' ? (
          <div
            role="status"
            className="bg-[var(--secondary)] border border-[var(--border)] rounded-[0.85rem] p-6 grid gap-3"
          >
            <div className="flex items-center gap-2 font-bold text-[var(--accent-strong)]">
              <CheckCircle2 size={18} strokeWidth={1.75} aria-hidden="true" />
              We got your submission
            </div>
            <p className="text-[var(--ink)] m-0">{feedback}</p>
            <div>
              <button
                type="button"
                onClick={resetForm}
                className="h-[2.45rem] px-4 rounded-[0.5rem] bg-[var(--surface)] border border-[var(--border)] text-[var(--ink)] font-semibold text-[0.9rem] cursor-pointer hover:border-[var(--accent)]"
              >
                Submit another
              </button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="grid gap-5">
            <fieldset disabled={status === 'submitting'} className="grid gap-2 border-0 p-0 m-0">
              <legend className="text-[0.9rem] font-semibold text-[var(--ink)] mb-1.5">
                What are you sharing?
              </legend>
              <div className="flex flex-wrap gap-2.5">
                {submissionKinds.map((option) => (
                  <label key={option}>
                    <input
                      type="radio"
                      name="submission-kind"
                      value={option}
                      checked={kind === option}
                      onChange={() => {
                        setStatus('idle');
                        setFeedback('');
                        void navigate({
                          search: { kind: option },
                          replace: true,
                          resetScroll: false,
                        });
                      }}
                      className="peer sr-only"
                    />
                    <span className="inline-flex min-h-11 cursor-pointer items-center rounded-[0.5rem] border border-[var(--border)] bg-[var(--surface)] px-3.5 text-[0.9rem] font-medium text-[var(--ink-muted)] hover:text-[var(--ink)] peer-checked:border-[var(--accent-strong)] peer-checked:bg-[var(--secondary)] peer-checked:text-[var(--ink)] peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-[var(--accent-strong)] peer-disabled:cursor-default">
                      {submissionTypes[option].label}
                    </span>
                  </label>
                ))}
              </div>
            </fieldset>

            <div className="grid gap-1.5">
              <label htmlFor="sub-title" className="text-[0.9rem] font-semibold text-[var(--ink)]">
                {titleLabel}
              </label>
              <input
                id="sub-title"
                type="text"
                required
                value={title}
                onChange={(e) => updateDraft('title', e.target.value)}
                className="h-[2.65rem] rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] placeholder:text-[var(--ink-muted)] px-3.5 text-[0.9375rem]"
              />
            </div>

            <div className="grid gap-1.5">
              <label htmlFor="sub-url" className="text-[0.9rem] font-semibold text-[var(--ink)]">
                {linkLabel}
              </label>
              <input
                id="sub-url"
                type="url"
                required={kind !== 'idea'}
                value={url}
                onChange={(e) => updateDraft('url', e.target.value)}
                placeholder="https://..."
                className="h-[2.65rem] rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] placeholder:text-[var(--ink-muted)] px-3.5 text-[0.9375rem]"
              />
              {kind === 'event' ? (
                <p className="text-[0.82rem] text-[var(--ink-muted)] m-0">
                  Link to the event page or registration form.
                </p>
              ) : null}
            </div>

            {kind === 'event' ? (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div className="grid gap-1.5">
                  <label
                    htmlFor="sub-when"
                    className="text-[0.9rem] font-semibold text-[var(--ink)]"
                  >
                    Date &amp; time
                  </label>
                  <input
                    id="sub-when"
                    type="text"
                    value={whenLabel}
                    onChange={(e) => setWhenLabel(e.target.value)}
                    placeholder="e.g. Dec 19, 6:00 PM PHT"
                    className="h-[2.65rem] rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] placeholder:text-[var(--ink-muted)] px-3.5 text-[0.9375rem]"
                  />
                </div>
                <div className="grid gap-1.5">
                  <label
                    htmlFor="sub-location"
                    className="text-[0.9rem] font-semibold text-[var(--ink)]"
                  >
                    Location
                  </label>
                  <input
                    id="sub-location"
                    type="text"
                    value={locationLabel}
                    onChange={(e) => setLocationLabel(e.target.value)}
                    placeholder="e.g. Davao City / Online"
                    className="h-[2.65rem] rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] placeholder:text-[var(--ink-muted)] px-3.5 text-[0.9375rem]"
                  />
                </div>
              </div>
            ) : null}

            <div className="grid gap-1.5">
              <label htmlFor="sub-desc" className="text-[0.9rem] font-semibold text-[var(--ink)]">
                {kind === 'idea' ? 'Tell us about your idea' : 'Short description'}
              </label>
              <textarea
                id="sub-desc"
                required
                rows={4}
                value={description}
                onChange={(e) => updateDraft('description', e.target.value)}
                placeholder={descriptionHint}
                className="rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] placeholder:text-[var(--ink-muted)] p-3.5 text-[0.9375rem] resize-y"
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="grid gap-1.5">
                <label
                  htmlFor="sub-name"
                  className="text-[0.9rem] font-semibold text-[var(--ink)]"
                >
                  Your name <span className="font-normal text-[var(--ink-muted)]">(optional)</span>
                </label>
                <input
                  id="sub-name"
                  type="text"
                  value={submitterName}
                  onChange={(e) => setSubmitterName(e.target.value)}
                  className="h-[2.65rem] rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] px-3.5 text-[0.9375rem]"
                />
              </div>
              <div className="grid gap-1.5">
                <label
                  htmlFor="sub-email"
                  className="text-[0.9rem] font-semibold text-[var(--ink)]"
                >
                  Your email <span className="font-normal text-[var(--ink-muted)]">(optional)</span>
                </label>
                <input
                  id="sub-email"
                  type="email"
                  value={submitterEmail}
                  onChange={(e) => setSubmitterEmail(e.target.value)}
                  placeholder="In case we have questions"
                  className="h-[2.65rem] rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] placeholder:text-[var(--ink-muted)] px-3.5 text-[0.9375rem]"
                />
              </div>
            </div>

            <input
              type="text"
              name="website"
              value={website}
              onChange={(e) => setWebsite(e.target.value)}
              tabIndex={-1}
              autoComplete="off"
              aria-hidden="true"
              className="hidden"
            />

            {status === 'error' ? (
              <p className="text-[0.9rem] font-medium text-[var(--danger)] m-0" role="alert">
                {feedback}
              </p>
            ) : null}

            <div>
              <button
                type="submit"
                disabled={status === 'submitting'}
                className="h-[2.7rem] px-5 rounded-[0.5rem] bg-[var(--gold)] text-[var(--gold-ink)] font-semibold text-[0.9375rem] border border-[rgba(22,50,29,0.14)] cursor-pointer hover:brightness-95 disabled:opacity-60 transition-all"
              >
                {status === 'submitting' ? 'Sending…' : 'Send submission'}
              </button>
            </div>
          </form>
        )}
      </main>

      <SiteFooter />
    </>
  );
}
