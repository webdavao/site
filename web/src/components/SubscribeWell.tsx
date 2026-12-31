import { useId, useState, type FormEvent } from 'react';
import { postSubscribe } from '@/lib/api';

interface SubscribeWellProps {
  buttonLabel?: string;
  scheduleSentence?: string;
}

export function SubscribeWell({
  buttonLabel = 'Subscribe',
  scheduleSentence = 'We send one email a week.',
}: SubscribeWellProps) {
  const inputId = useId();
  const [email, setEmail] = useState('');
  const [website, setWebsite] = useState('');
  const [status, setStatus] = useState<'idle' | 'submitting' | 'success' | 'error'>('idle');
  const [message, setMessage] = useState('');

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmed = email.trim();
    if (!trimmed) return;

    setStatus('submitting');
    setMessage('');
    try {
      const res = await postSubscribe({ email: trimmed, website });
      setStatus('success');
      setMessage(res.message || 'You’re on the list.');
      setEmail('');
    } catch (err) {
      setStatus('error');
      setMessage(err instanceof Error ? err.message : 'We couldn’t subscribe you. Please try again.');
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
          {status === 'submitting' ? 'Subscribing…' : buttonLabel}
        </button>
      </form>

      {status === 'success' ? (
        <p className="text-[0.85rem] font-medium text-[var(--accent-strong)]" role="status">
          {message}
        </p>
      ) : status === 'error' ? (
        <p className="text-[0.85rem] font-medium text-[var(--danger)]" role="alert">
          {message}
        </p>
      ) : (
        <p className="text-[0.84rem] text-[var(--ink-muted)]">
          {scheduleSentence} Unsubscribe anytime. You can also{' '}
          <a href="/newsletter.atom">follow the Atom feed</a>.
        </p>
      )}
    </div>
  );
}
