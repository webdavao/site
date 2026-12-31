import { useCallback, useEffect, useRef, useState } from 'react';
import { useSuspenseQuery } from '@tanstack/react-query';
import { Link, createFileRoute } from '@tanstack/react-router';
import { Globe, Mail, Send } from 'lucide-react';
import { EventCard } from '@/components/EventCard';
import { PipeSidePanel } from '@/components/PipeSidePanel';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteNavBar } from '@/components/SiteHeader';
import { SubscribeWell } from '@/components/SubscribeWell';
import { homeQueryOptions } from '@/lib/api';
import { formatIssueDate } from '@/lib/dates';
import { pageHead } from '@/lib/seo';

const ROLES = [
  'community',
  'developers',
  'designers',
  'QAs',
  'students',
  'enthusiasts',
] as const;

export const Route = createFileRoute('/')({
  loader: ({ context }) => context.queryClient.ensureQueryData(homeQueryOptions),
  head: ({ match }) => {
    const title = 'webDavao · Web community in Davao City';
    const description =
      'Find web meetups and workshops in Davao City. webDavao Newsletter shares tech links, events around the Philippines, and projects built in Davao.';
    const { origin } = match.context.site;
    const { url, links, meta } = pageHead(origin, '/', title, description);
    return {
      links,
      meta,
      scripts: [{
        type: 'application/ld+json',
        children: JSON.stringify({
          '@context': 'https://schema.org',
          '@type': 'WebSite',
          name: 'webDavao',
          url,
        }).replace(/</g, '\\u003c'),
      }],
    };
  },
  component: HomePage,
});

function RoleCycleWord() {
  const [index, setIndex] = useState(0);
  const [phase, setPhase] = useState<'idle' | 'out' | 'in'>('idle');
  const [paused, setPaused] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);
  const timeoutRef = useRef<number | null>(null);
  const rafRef = useRef<number[]>([]);

  const clearTransitionTimers = useCallback(() => {
    if (timeoutRef.current !== null) {
      window.clearTimeout(timeoutRef.current);
      timeoutRef.current = null;
    }
    for (const id of rafRef.current) {
      window.cancelAnimationFrame(id);
    }
    rafRef.current = [];
  }, []);

  useEffect(() => {
    const mq = window.matchMedia('(prefers-reduced-motion: reduce)');
    setReducedMotion(mq.matches);
    const onChange = (e: MediaQueryListEvent) => setReducedMotion(e.matches);
    mq.addEventListener('change', onChange);
    return () => mq.removeEventListener('change', onChange);
  }, []);

  const advance = useCallback(() => {
    clearTransitionTimers();
    if (reducedMotion) {
      setIndex((prev) => (prev + 1) % ROLES.length);
      return;
    }
    setPhase('out');
    timeoutRef.current = window.setTimeout(() => {
      timeoutRef.current = null;
      setIndex((prev) => (prev + 1) % ROLES.length);
      setPhase('in');
      const outer = window.requestAnimationFrame(() => {
        const inner = window.requestAnimationFrame(() => {
          setPhase('idle');
          rafRef.current = [];
        });
        rafRef.current = [inner];
      });
      rafRef.current = [outer];
    }, 180);
  }, [clearTransitionTimers, reducedMotion]);

  useEffect(() => {
    if (reducedMotion) {
      clearTransitionTimers();
      setPhase('idle');
      return;
    }
    if (paused) return;
    const id = window.setInterval(advance, 2800);
    return () => window.clearInterval(id);
  }, [advance, clearTransitionTimers, paused, reducedMotion]);

  useEffect(() => clearTransitionTimers, [clearTransitionTimers]);

  const wordClass =
    phase === 'out'
      ? 'role-word is-out'
      : phase === 'in'
        ? 'role-word is-in'
        : 'role-word';

  return (
    <button
      type="button"
      onClick={advance}
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocus={() => setPaused(true)}
      onBlur={() => setPaused(false)}
      title="Show the next role"
      aria-live="off"
      className="role-slot"
    >
      <span className={wordClass}>{ROLES[index]}</span>
    </button>
  );
}

function HomePage() {
  const { data } = useSuspenseQuery(homeQueryOptions);
  const { site, nextEvent, latestIssue } = data;

  return (
    <>
      <section className="hero-band" aria-labelledby="about-heading">
        <div className="hero-shell">
          <PipeSidePanel seed={2026} side="left" />

          <div className="w-full px-5 sm:px-6 pt-[1.15rem] pb-[2.35rem] grid gap-7">
            <SiteNavBar inHero />

            <div className="grid gap-3.5">
              <h1
                id="about-heading"
                className="text-[clamp(1.7rem,3.8vw,2.3rem)] leading-[1.18] font-bold tracking-[-0.025em] text-[var(--ink)]"
              >
                A hub for{' '}
                <span className="text-[var(--accent)]">
                  Davao
                  <svg
                    className="inline-block w-[0.34em] h-[0.4em] align-[0.38em] mx-[-0.02em]"
                    viewBox="0 0 28 32"
                    fill="none"
                    aria-hidden="true"
                  >
                    <path
                      d="M16.4 2.2C17.4 0.8 19.4 0.6 20.7 1.7L26.8 7.0C28.1 8.1 28.1 10.1 26.9 11.3L12.5 25.0C11.4 26.1 9.3 25.6 8.4 24.4C7.5 23.1 6.2 21.5 4.2 19.8C2.2 18.1 0.5 17.0 0.2 16.3C-0.5 15.6 0.1 13.6 1.0 12.3L16.4 2.2Z"
                      fill="#F9C75C"
                    />
                  </svg>
                  s web
                </span>{' '}
                <RoleCycleWord />.
              </h1>

              <p className="text-[0.98rem] leading-[1.6] text-[var(--ink-muted)] max-w-[58ch]">
                For developers, designers, QAs, students, and enthusiasts in Davao City and the
                wider region. We host meetups and build nights and publish a {site.cadenceAdjective}{' '}
                newsletter.
              </p>

              <div className="flex flex-wrap items-center gap-x-5 gap-y-3 pt-1">
                <a
                  href="#newsletter"
                  className="inline-flex items-center h-[2.6rem] px-[1.15rem] rounded-[0.5rem] bg-[var(--gold)] text-[var(--gold-ink)] font-semibold text-[0.9375rem] no-underline border border-[rgba(22,50,29,0.14)] hover:brightness-95 transition-all"
                >
                  Get the newsletter
                </a>
                <Link
                  to="/events"
                  className="text-[var(--accent-strong)] text-[0.9375rem] font-semibold"
                >
                  Browse events
                </Link>
              </div>
            </div>
          </div>

          <PipeSidePanel seed={8000} side="right" />
        </div>
      </section>

      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-9 pb-14">
        <section id="events" aria-labelledby="events-heading">
          <div className="flex items-baseline justify-between gap-4 mb-4">
            <h2 id="events-heading" className="text-[1.2rem] font-bold leading-[1.3]">
              Next event
            </h2>
            <Link to="/events" className="text-[0.875rem] font-medium whitespace-nowrap">
              All events
            </Link>
          </div>

          {nextEvent ? (
            <EventCard event={nextEvent} />
          ) : (
            <div className="bg-[var(--surface)] border border-[var(--border)] rounded-[0.85rem] p-5 text-[0.9375rem] text-[var(--ink-muted)]">
              <p className="m-0">
                We haven’t announced our next event yet.{' '}
                <Link to="/events">Browse past events</Link>.
              </p>
            </div>
          )}
        </section>

        <section
          id="newsletter"
          aria-labelledby="newsletter-heading"
          className="pt-8 mt-8 border-t border-[var(--border)]"
        >
          <div className="flex items-baseline justify-between gap-4 mb-4">
            <h2 id="newsletter-heading" className="text-[1.2rem] font-bold leading-[1.3]">
              webDavao Newsletter
            </h2>
            <Link to="/newsletter" className="text-[0.875rem] font-medium whitespace-nowrap">
              All issues
            </Link>
          </div>

          <p className="text-[var(--ink-muted)] mb-4 max-w-[62ch]">
            Our {site.cadenceAdjective} newsletter shares links to web demos, articles, and new
            releases. We also cover projects built in Davao and tech events across the Philippines.
          </p>

          <SubscribeWell
            buttonLabel="Subscribe"
            scheduleSentence={site.scheduleSentence}
            source="web:home"
            latestIssue={latestIssue && !latestIssue.isSample ? latestIssue : null}
          />

          {latestIssue ? (
            <div className="pt-3.5 pb-1">
              <Link
                to="/newsletter/$slug"
                params={{ slug: latestIssue.slug }}
                className="flex flex-wrap justify-between items-baseline gap-x-4 gap-y-1 no-underline text-[var(--ink)] group"
              >
                <span
                  className="text-[1rem] font-semibold underline decoration-[color-mix(in_srgb,var(--accent-strong)_35%,transparent)] underline-offset-[3px] group-hover:text-[var(--accent-strong)]"
                  style={{ fontFamily: "'Alan Sans Variable', 'Alan Sans', sans-serif" }}
                >
                  Issue #{String(latestIssue.issueNumber).padStart(2, '0')}: {latestIssue.title}
                </span>
                <span className="text-[0.84rem] text-[var(--ink-muted)] tabular-nums">
                  {formatIssueDate(latestIssue.publishedAt)}
                  {latestIssue.isSample ? ' · Sample' : ''}
                </span>
              </Link>
              {latestIssue.summary ? (
                <p className="text-[0.9rem] text-[var(--ink-muted)] mt-1 mb-0">
                  {latestIssue.summary}
                </p>
              ) : null}
            </div>
          ) : null}
        </section>

        <section
          id="state-of-davao-web"
          aria-labelledby="state-of-davao-web-heading"
          className="pt-8 mt-8 border-t border-[var(--border)]"
        >
          <h2 id="state-of-davao-web-heading" className="text-[1.2rem] font-bold leading-[1.3] mb-3">
            State of Davao Web
          </h2>
          <p className="text-[var(--ink-muted)] mb-3 max-w-[62ch]">
            We host an annual survey for people who build for the web in Davao City and the wider
            region. We ask how they got started, what tools they use, what the work pays, and
            what gets in their way.
          </p>
          <a href={site.stateOfWebUrl} className="inline-flex min-h-11 items-center text-[0.9375rem] font-semibold">
            Explore the survey
          </a>
        </section>

        <section
          id="contact"
          aria-labelledby="contact-heading"
          className="pt-8 mt-8 border-t border-[var(--border)]"
        >
          <div className="flex items-baseline justify-between gap-4 mb-4">
            <h2 id="contact-heading" className="text-[1.2rem] font-bold leading-[1.3]">
              Contact
            </h2>
          </div>

          <div className="grid gap-2.5 text-[0.95rem]">
            <div className="grid grid-cols-1 sm:grid-cols-[7.5rem_1fr] gap-1 sm:gap-3 items-baseline">
              <span className="inline-flex items-center gap-1.5 text-[0.875rem] text-[var(--ink-muted)]">
                <Mail size={15} strokeWidth={1.75} className="text-[var(--accent-strong)] shrink-0" aria-hidden="true" />
                Email
              </span>
              <span>
                <a href={`mailto:${site.contactEmail}`}>{site.contactEmail}</a>
              </span>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-[7.5rem_1fr] gap-1 sm:gap-3 items-baseline">
              <span className="inline-flex items-center gap-1.5 text-[0.875rem] text-[var(--ink-muted)]">
                <Globe size={15} strokeWidth={1.75} className="text-[var(--accent-strong)] shrink-0" aria-hidden="true" />
                Facebook
              </span>
              <span>
                <a href={site.facebookUrl} target="_blank" rel="noreferrer">
                  facebook.com/webdavao
                </a>
              </span>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-[7.5rem_1fr] gap-1 sm:gap-3 items-baseline">
              <span className="inline-flex items-center gap-1.5 text-[0.875rem] text-[var(--ink-muted)]">
                <Send size={15} strokeWidth={1.75} className="text-[var(--accent-strong)] shrink-0" aria-hidden="true" />
                Submissions
              </span>
              <span>
                <Link to="/submit">Share a project, event, or idea</Link>
              </span>
            </div>
          </div>
        </section>
      </main>

      <SiteFooter site={site} />
    </>
  );
}
