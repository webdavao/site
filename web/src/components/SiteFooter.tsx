import { Link } from '@tanstack/react-router';
import { DEFAULT_SITE_INFO } from '@/lib/api';
import type { SiteInfo } from '@/lib/types';

export function SiteFooter({ site = DEFAULT_SITE_INFO }: { site?: SiteInfo }) {
  return (
    <footer className="border-t border-[var(--border)] mt-6">
      <div className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-7 pb-12 grid gap-3.5 text-[0.85rem] text-[var(--ink-muted)]">
        <div className="flex flex-wrap items-center justify-between gap-x-5 gap-y-2.5">
          <span>
            webDavao · A{' '}
            <a
              href={site.pwaPilipinasUrl}
              target="_blank"
              rel="noreferrer"
              className="text-[var(--ink)]"
            >
              PWAPilipinas
            </a>{' '}
            Community
          </span>

          <div
            className="inline-flex items-center gap-2 font-semibold text-[0.9rem]"
            style={{ fontFamily: "'Alan Sans Variable', 'Alan Sans', sans-serif" }}
            aria-label="Connect, Learn, Grow"
          >
            <span className="text-[var(--accent)]">Connect</span>
            <span className="triad-diamond" aria-hidden="true" />
            <span className="text-[var(--ink)]">Learn</span>
            <span className="triad-diamond" aria-hidden="true" />
            <span className="text-[#b87414] dark:text-[var(--gold-warm)]">Grow</span>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5">
          <Link
            to="/newsletter"
            className="text-[var(--ink-muted)] hover:text-[var(--ink)]"
          >
            Newsletter
          </Link>
          <Link
            to="/events"
            className="text-[var(--ink-muted)] hover:text-[var(--ink)]"
          >
            Events
          </Link>
          <Link
            to="/submit"
            className="text-[var(--ink-muted)] hover:text-[var(--ink)]"
          >
            Submit
          </Link>
          <Link
            to="/tools/patterns"
            className="text-[var(--ink-muted)] hover:text-[var(--ink)]"
          >
            Pattern tool
          </Link>
          <a
            href={site.stateOfWebUrl}
            target="_blank"
            rel="noreferrer"
            className="text-[var(--ink-muted)] hover:text-[var(--ink)]"
          >
            State of Davao Web
          </a>
          <a
            href={site.facebookUrl}
            target="_blank"
            rel="noreferrer"
            className="text-[var(--ink-muted)] hover:text-[var(--ink)]"
          >
            Facebook
          </a>
        </div>

        <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5">
          <a href="/newsletter.atom" className="text-[var(--ink-muted)] hover:text-[var(--ink)]">
            Newsletter feed
          </a>
          <a href="/events.atom" className="text-[var(--ink-muted)] hover:text-[var(--ink)]">
            Event feed
          </a>
          <a href="/events.ics" className="text-[var(--ink-muted)] hover:text-[var(--ink)]">
            Event calendar
          </a>
        </div>
      </div>
    </footer>
  );
}
