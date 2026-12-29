import { useEffect, useMemo, useState } from 'react';
import { useSuspenseQuery } from '@tanstack/react-query';
import { Link, createFileRoute } from '@tanstack/react-router';
import { Calendar, Rss } from 'lucide-react';
import { EventCard } from '@/components/EventCard';
import { SecondaryHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';
import { eventsQueryOptions } from '@/lib/api';
import { classifyEventTiming } from '@/lib/dates';
import { pageHead } from '@/lib/seo';

export const Route = createFileRoute('/events/')({
  loader: ({ context }) => context.queryClient.ensureQueryData(eventsQueryOptions),
  head: ({ match }) => {
    const { meta, links } = pageHead(
      match.context.site.origin,
      '/events',
      'Events hosted by webDavao',
      'Browse upcoming and past events hosted by webDavao. Have a tech event to share with the community? Send us the details.',
      'event-fallback',
    );
    return {
      meta,
      links: [
        ...links,
        {
          rel: 'alternate',
          type: 'text/calendar',
          title: 'webDavao Events Calendar',
          href: '/events.ics',
        },
      ],
    };
  },
  component: EventsListPage,
});

function EventsListPage() {
  const { data } = useSuspenseQuery(eventsQueryOptions);
  const [nowMs, setNowMs] = useState<number | null>(null);

  useEffect(() => {
    setNowMs(Date.now());
  }, []);

  const grouped = useMemo(() => {
    // Before client mount, group deterministically as upcoming unless endsAt is clearly in the past
    // relative to a fixed baseline or compute on client without mismatch.
    if (nowMs === null) {
      return {
        happening: [] as typeof data.items,
        upcoming: data.items,
        past: [] as typeof data.items,
      };
    }

    const happening: typeof data.items = [];
    const upcoming: typeof data.items = [];
    const past: typeof data.items = [];

    for (const ev of data.items) {
      const group = classifyEventTiming(ev.startsAt, ev.endsAt, nowMs);
      if (group === 'happening') happening.push(ev);
      else if (group === 'past') past.push(ev);
      else upcoming.push(ev);
    }
    return { happening, upcoming, past };
  }, [data.items, nowMs]);

  return (
    <>
      <SecondaryHeader />

      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-9 pb-14 grid gap-8">
        <header className="grid gap-3">
          <h1 className="text-[clamp(1.65rem,3.5vw,2.15rem)] leading-[1.2] font-bold">
            Events hosted by webDavao
          </h1>
          <p className="text-[var(--ink-muted)] max-w-[60ch]">
            Our meetups, build nights, and workshops for the Davao web community.
          </p>
          <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-[0.875rem]">
            <a href="/events.atom" className="inline-flex items-center gap-1.5 font-medium">
              <Rss size={14} strokeWidth={1.75} aria-hidden="true" />
              Event feed
            </a>
            <a href="/events.ics" className="inline-flex items-center gap-1.5 font-medium">
              <Calendar size={14} strokeWidth={1.75} aria-hidden="true" />
              Event calendar
            </a>
          </div>
        </header>

        <aside className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3 rounded-[0.85rem] border border-[var(--border)] bg-[var(--secondary)] p-4 sm:px-5">
          <p className="m-0 flex-1 min-w-[14rem] text-[0.95rem] text-[var(--ink)]">
            Have a tech event to share with the community?
          </p>
          <Link
            to="/submit"
            search={{ kind: 'event' }}
            className="inline-flex min-h-11 items-center whitespace-nowrap rounded-[0.5rem] border border-[rgba(22,50,29,0.14)] bg-[var(--gold)] px-4 text-[0.9375rem] font-semibold text-[var(--gold-ink)] no-underline transition-[filter] hover:brightness-95"
          >
            Share an event
          </Link>
        </aside>

        {grouped.happening.length > 0 ? (
          <section aria-labelledby="happening-heading" className="grid gap-4">
            <h2 id="happening-heading" className="text-[1.2rem] font-bold">
              Happening now
            </h2>
            <div className="grid gap-4">
              {grouped.happening.map((ev) => (
                <EventCard key={ev.slug} event={ev} />
              ))}
            </div>
          </section>
        ) : null}

        <section aria-labelledby="upcoming-heading" className="grid gap-4">
          <h2 id="upcoming-heading" className="text-[1.2rem] font-bold">
            Upcoming events
          </h2>
          {grouped.upcoming.length === 0 ? (
            <div className="bg-[var(--surface)] border border-[var(--border)] rounded-[0.85rem] p-5 text-[0.9375rem] text-[var(--ink-muted)]">
              <p className="m-0">
                We haven’t announced our next event yet.
              </p>
            </div>
          ) : (
            <div className="grid gap-4">
              {grouped.upcoming.map((ev) => (
                <EventCard key={ev.slug} event={ev} />
              ))}
            </div>
          )}
        </section>

        {grouped.past.length > 0 ? (
          <section aria-labelledby="past-heading" className="grid gap-4 border-t border-[var(--border)] pt-6">
            <h2 id="past-heading" className="text-[1.2rem] font-bold">
              Past events ({grouped.past.length})
            </h2>
            <div className="grid gap-4">
              {grouped.past.map((ev) => (
                <EventCard key={ev.slug} event={ev} />
              ))}
            </div>
          </section>
        ) : null}
      </main>

      <SiteFooter />
    </>
  );
}
