import { useId, useState, type FormEvent } from 'react';
import { Link } from '@tanstack/react-router';
import { postSubscribe } from '@/lib/api';
import { suggestEmailCorrection } from '@/lib/emailTypo';

export interface SubscribeLatestIssue {
  slug: string;
  issueNumber: number;
  title: string;
  isSample?: boolean;
}

interface SubscribeWellProps {
  buttonLabel?: string;
  scheduleSentence?: string;
  source?: string;
  latestIssue?: SubscribeLatestIssue | null;
}

export function SubscribeWell({
  buttonLabel = 'Subscribe',
  scheduleSentence = 'We send one email a week.',
  source = 'web',
  latestIssue = null,
}: SubscribeWellProps) {
  const inputId = useId();
  const helperId = useId();
  const errorId = useId();
  const typoId = useId();
  const [email, setEmail] = useState('');
  const [submittedEmail, setSubmittedEmail] = useState('');
  const [website, setWebsite] = useState('');
  const [status, setStatus] = useState<'idle' | 'submitting' | 'success' | 'error'>('idle');
  const [message, setMessage] = useState('');
  const [resendStatus, setResendStatus] = useState<'idle' | 'sending' | 'sent' | 'error'>('idle');
  const [resendMessage, setResendMessage] = useState('');

  const typoSuggestion = status === 'success' ? null : suggestEmailCorrection(email);
  const nonSampleIssue = latestIssue && !latestIssue.isSample ? latestIssue : null;

  const describedBy =
    [
      status === 'error' ? errorId : helperId,
      typoSuggestion ? typoId : null,
    ]
      .filter(Boolean)
      .join(' ') || undefined;

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmed = email.trim();
    if (!trimmed) return;

    setStatus('submitting');
    setMessage('');
    setResendStatus('idle');
    setResendMessage('');
    try {
      const res = await postSubscribe({ email: trimmed, website, source });
      setStatus('success');
      setSubmittedEmail(trimmed);
      setMessage(
        res.message
          ? `${res.message} The link expires in 48 hours.`
          : 'Check your email to confirm your subscription. The link expires in 48 hours.',
      );
      setEmail('');
    } catch (err) {
      setStatus('error');
      setMessage(err instanceof Error ? err.message : 'We couldn’t subscribe you. Please try again.');
    }
  }

  async function handleResend() {
    if (!submittedEmail || resendStatus === 'sending') return;
    setResendStatus('sending');
    setResendMessage('');
    try {
      await postSubscribe({ email: submittedEmail, source });
      setResendStatus('sent');
      setResendMessage('If eligible, we sent another confirmation link.');
    } catch (err) {
      setResendStatus('error');
      setResendMessage(
        err instanceof Error ? err.message : 'Please wait a few minutes before requesting another link.',
      );
    }
  }

  return (
    <div className="bg-[var(--secondary)] border border-[var(--border)] rounded-[0.8rem] p-4 sm:p-5">
      <form onSubmit={handleSubmit} className="flex flex-wrap gap-2.5 mb-2.5">
        <label htmlFor={inputId} className="sr-only">
          Email address
        </label>
        <input
          id={inputId}
          type="email"
          name="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          placeholder="you@domain.com"
          autoComplete="email"
          aria-describedby={describedBy}
          aria-invalid={status === 'error' ? true : undefined}
          required
          disabled={status === 'submitting'}
          className="flex-1 min-w-[14rem] h-[2.65rem] rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] placeholder:text-[var(--ink-muted)] px-3.5 text-[0.9375rem]"
        />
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
        <button
          type="submit"
          disabled={status === 'submitting'}
          className="h-[2.65rem] px-4 rounded-[0.5rem] bg-[var(--accent-strong)] text-[#FBFFF8] dark:bg-[var(--gold)] dark:text-[var(--gold-ink)] font-semibold text-[0.9375rem] cursor-pointer hover:brightness-105 disabled:opacity-60 whitespace-nowrap transition-all"
        >
          {status === 'submitting' ? 'Sending…' : buttonLabel}
        </button>
      </form>

      {typoSuggestion ? (
        <p id={typoId} className="mb-2 mt-0 text-[0.84rem] text-[var(--ink-muted)]">
          Did you mean{' '}
          <button
            type="button"
            onClick={() => setEmail(typoSuggestion)}
            className="font-semibold text-[var(--accent-strong)] underline cursor-pointer bg-transparent border-0 p-0"
          >
            {typoSuggestion}
          </button>
          ?
        </p>
      ) : null}

      {status === 'success' ? (
        <div id={helperId} className="grid gap-2 text-[0.85rem]" role="status">
          <p className="m-0 font-medium text-[var(--accent-strong)]">{message}</p>
          {nonSampleIssue ? (
            <p className="m-0 text-[var(--ink-muted)]">
              While you wait, read{' '}
              <Link
                to="/newsletter/$slug"
                params={{ slug: nonSampleIssue.slug }}
                className="font-medium"
              >
                Issue #{String(nonSampleIssue.issueNumber).padStart(2, '0')}: {nonSampleIssue.title}
              </Link>
              .
            </p>
          ) : null}
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-[0.82rem] text-[var(--ink-muted)]">
            <button
              type="button"
              onClick={handleResend}
              disabled={resendStatus === 'sending'}
              className="underline font-medium text-[var(--ink)] hover:text-[var(--accent-strong)] cursor-pointer bg-transparent border-0 p-0 disabled:opacity-60"
            >
              {resendStatus === 'sending' ? 'Sending…' : 'Didn’t get it? Send another link'}
            </button>
            {resendMessage ? (
              <span
                className={resendStatus === 'error' ? 'text-[var(--danger)]' : 'text-[var(--accent-strong)]'}
                role={resendStatus === 'error' ? 'alert' : undefined}
              >
                {resendMessage}
              </span>
            ) : null}
          </div>
        </div>
      ) : status === 'error' ? (
        <p id={errorId} className="m-0 text-[0.85rem] font-medium text-[var(--danger)]" role="alert">
          {message}
        </p>
      ) : (
        <p id={helperId} className="m-0 text-[0.84rem] text-[var(--ink-muted)] leading-[1.5]">
          {scheduleSentence} Sent from newsletter@webdavao.org. We never sell or share your address
          (processed via Resend). Unsubscribe anytime, or{' '}
          <a href="/newsletter.atom">follow the Atom feed</a>.
        </p>
      )}
    </div>
  );
}
