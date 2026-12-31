import { useState } from 'react';
import { useSuspenseQuery } from '@tanstack/react-query';
import { Link, createFileRoute } from '@tanstack/react-router';
import { CheckCircle2 } from 'lucide-react';
import { SecondaryHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';
import { SubscribeWell } from '@/components/SubscribeWell';
import { postConfirmSubscription, siteInfoQueryOptions } from '@/lib/api';
import type { ConfirmLatestIssue } from '@/lib/types';

export const Route = createFileRoute('/subscribe/confirm')({
  validateSearch: (search: Record<string, unknown>): { token?: string } => ({
    token: typeof search.token === 'string' && search.token.trim() ? search.token.trim() : undefined,
  }),
  head: () => ({
    meta: [
      { title: 'Confirm subscription · webDavao Newsletter' },
      { name: 'robots', content: 'noindex, nofollow' },
    ],
  }),
  component: SubscribeConfirmPage,
});

type ConfirmState = 'ready' | 'confirming' | 'confirmed' | 'error';

function SubscribeConfirmPage() {
  const { token } = Route.useSearch();
  const { data: site } = useSuspenseQuery(siteInfoQueryOptions);
  const [state, setState] = useState<ConfirmState>('ready');
  const [errorMessage, setErrorMessage] = useState('');
  const [latestIssue, setLatestIssue] = useState<ConfirmLatestIssue | null>(null);

  async function handleConfirm() {
    if (!token) return;
    setState('confirming');
    setErrorMessage('');
    try {
      const res = await postConfirmSubscription(token);
      setLatestIssue(res.latestIssue ?? null);
      setState('confirmed');
    } catch (err) {
      setState('error');
      setErrorMessage(
        err instanceof Error ? err.message : 'This confirmation link is invalid or has expired.',
      );
    }
  }

  return (
    <>
      <SecondaryHeader />

      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-10 pb-14 grid gap-7">
        {!token ? (
          <>
            <header className="grid gap-2.5">
              <h1 className="text-[clamp(1.65rem,3.5vw,2.15rem)] leading-[1.2] font-bold">
                Confirmation link missing
              </h1>
              <p className="text-[var(--ink-muted)] max-w-[60ch]">
                This page needs the confirmation link from your email. Request a fresh link below
                and check your inbox.
              </p>
            </header>
            <SubscribeWell
              buttonLabel="Send confirmation link"
              scheduleSentence={site.scheduleSentence}
              source="web:confirm"
            />
          </>
        ) : state === 'confirmed' ? (
          <section
            aria-labelledby="confirmed-heading"
            className="bg-[var(--secondary)] border border-[var(--border)] rounded-[0.85rem] p-6 sm:p-7 grid gap-5"
            role="status"
          >
            <div className="grid gap-2">
              <div className="inline-flex items-center gap-2 text-[var(--accent-strong)] font-semibold text-[0.9rem]">
                <CheckCircle2 size={18} strokeWidth={2} aria-hidden="true" />
                Subscription confirmed
              </div>
              <h1
                id="confirmed-heading"
                className="text-[clamp(1.55rem,3.4vw,2rem)] leading-[1.2] font-bold text-[var(--ink)]"
              >
                You’re subscribed.
              </h1>
              <p className="m-0 text-[var(--ink-muted)] max-w-[56ch]">
                {site.scheduleSentence} We’ve sent a welcome email with the latest details.
              </p>
            </div>

            {latestIssue ? (
              <div className="bg-[var(--surface)] border border-[var(--border)] rounded-[0.65rem] p-4 grid gap-1">
                <span className="text-[0.82rem] font-semibold text-[var(--accent-strong)]">
                  Latest issue
                </span>
                <Link
                  to="/newsletter/$slug"
                  params={{ slug: latestIssue.slug }}
                  className="text-[1rem] font-bold text-[var(--ink)] hover:text-[var(--accent-strong)]"
                  style={{ fontFamily: "'Alan Sans Variable', 'Alan Sans', sans-serif" }}
                >
                  {latestIssue.issueNumber && latestIssue.issueNumber > 0
                    ? `Issue #${String(latestIssue.issueNumber).padStart(2, '0')}: ${latestIssue.title}`
                    : latestIssue.title}
                </Link>
              </div>
            ) : null}

            <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-[0.9375rem] font-medium">
              <Link to="/newsletter">Browse past issues</Link>
              <Link to="/events">Upcoming events</Link>
              <Link to="/submit">Submit a project or event</Link>
            </div>
          </section>
        ) : state === 'error' ? (
          <>
            <header className="grid gap-2.5">
              <h1 className="text-[clamp(1.65rem,3.5vw,2.15rem)] leading-[1.2] font-bold">
                Link invalid or expired
              </h1>
              <p className="text-[var(--danger)] font-medium m-0" role="alert">
                {errorMessage}
              </p>
              <p className="text-[var(--ink-muted)] m-0 max-w-[60ch]">
                Confirmation links expire after 48 hours and can only be used once. Enter your email
                below to request a fresh link.
              </p>
            </header>
            <SubscribeWell
              buttonLabel="Send a fresh link"
              scheduleSentence={site.scheduleSentence}
              source="web:confirm"
            />
          </>
        ) : (
          <section
            aria-labelledby="confirm-heading"
            className="bg-[var(--secondary)] border border-[var(--border)] rounded-[0.85rem] p-6 sm:p-7 grid gap-4"
          >
            <h1
              id="confirm-heading"
              className="text-[clamp(1.55rem,3.4vw,2rem)] leading-[1.2] font-bold text-[var(--ink)]"
            >
              Confirm your subscription
            </h1>
            <p className="m-0 text-[var(--ink-muted)] max-w-[56ch]">
              Click the button below to confirm your subscription to webDavao Newsletter.{' '}
              {site.scheduleSentence}
            </p>
            <div>
              <button
                type="button"
                onClick={handleConfirm}
                disabled={state === 'confirming'}
                className="inline-flex items-center justify-center h-[2.75rem] px-5 rounded-[0.5rem] bg-[var(--gold)] text-[var(--gold-ink)] font-semibold text-[0.9375rem] border border-[rgba(22,50,29,0.14)] cursor-pointer hover:brightness-95 disabled:opacity-60 transition-all"
              >
                {state === 'confirming' ? 'Confirming…' : 'Confirm my subscription'}
              </button>
            </div>
            {state === 'confirming' ? (
              <p className="m-0 text-[0.84rem] text-[var(--ink-muted)]" role="status">
                Confirming your subscription…
              </p>
            ) : (
              <p className="m-0 text-[0.84rem] text-[var(--ink-muted)]">
                Nothing happens until you click the button above.
              </p>
            )}
          </section>
        )}
      </main>

      <SiteFooter site={site} />
    </>
  );
}
