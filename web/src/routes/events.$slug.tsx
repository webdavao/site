import { useSuspenseQuery } from '@tanstack/react-query';
import { Link, createFileRoute } from '@tanstack/react-router';
import {
  ArrowLeft,
  Braces,
  CalendarPlus,
  ExternalLink,
  MapPin,
  Video,
} from 'lucide-react';
import { SecondaryHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';
import { eventDetailQueryOptions } from '@/lib/api';
import { pageHead } from '@/lib/seo';
import {
  formatCalendarTile,
  formatEventDateLine,
  formatEventTimeRange,
} from '@/lib/dates';
import { formatStatusLabel, splitParagraphs } from '@/lib/format';

export const Route = createFileRoute('/events/$slug')({
  loader: ({ context, params }) =>
    context.queryClient.ensureQueryData(eventDetailQueryOptions(params.slug)),
  head: ({ loaderData, match }) => {
    const ev = loaderData?.event;
    if (!ev) {
      return {};
    }
    const { origin } = match.context.site;
    const page = pageHead(
      origin,
      ev.pageUrl,
      `${ev.title} · webDavao Events`,
      ev.summary || 'Find the date, location, and details for this webDavao event.',
      ev.coverImageUrl ? { url: ev.coverImageUrl, alt: `Poster for ${ev.title}` } : 'event-fallback',
    );

    const links = [
      ...page.links,
      {
        rel: 'alternate',
        type: 'application/vnd.openajang+json',
        title: `${ev.title} (OpenAjang JSON)`,
        href: ev.openajangJsonUrl,
      },
    ];
    if (ev.icsUrl) {
      links.push({
        rel: 'alternate',
        type: 'text/calendar',
        title: `${ev.title} (iCalendar)`,
        href: ev.icsUrl,
      });
    }

    return {
      meta: [
        ...page.meta,
        ...(ev.isSample ? [{ name: 'robots', content: 'noindex' }] : []),
      ],
      links,
    };
  },
  component: EventDetailPage,
});

function EventDetailPage() {
  const { slug } = Route.useParams();
  const { data } = useSuspenseQuery(eventDetailQueryOptions(slug));
  const ev = data.event;

  const tile = formatCalendarTile(ev.startsAt, ev.timeZone);
  const dateLine = formatEventDateLine(ev.startsAt, ev.timeZone);
  const timeRange = formatEventTimeRange(ev.startsAt, ev.endsAt, ev.timeZone);
  const statusLabel = formatStatusLabel(ev.status);
  const isOnline = ev.locationType === 'virtual' || ev.locationType === 'online';
  const hasVenue = Boolean(ev.venueName || ev.venueAddress || ev.venueLocality);
  const openajangHref = ev.openajangJsonUrl || `/events/${ev.slug}/event.openajang.json`;
  const icsHref = ev.icsUrl;

  return (
    <>
      <SecondaryHeader />

      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-8 pb-14 grid gap-7">
        <div>
          <Link
            to="/events"
            className="inline-flex items-center gap-1.5 text-[0.875rem] font-medium"
          >
            <ArrowLeft size={14} strokeWidth={1.75} aria-hidden="true" />
            All events
          </Link>
        </div>

        <article className="grid gap-6">
          <div
            className={
              ev.coverImageUrl
                ? 'grid grid-cols-1 sm:grid-cols-[1fr_13rem] gap-6 items-start'
                : 'grid gap-4'
            }
          >
            <div className="grid gap-3.5 min-w-0">
              <h1 className="text-[clamp(1.65rem,3.5vw,2.15rem)] leading-[1.18] font-bold">
                {ev.title}
              </h1>

              {(statusLabel || ev.isSample) ? (
                <div className="flex flex-wrap items-center gap-2">
                  {statusLabel ? (
                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[0.76rem] font-semibold bg-[rgba(249,199,92,0.24)] text-[var(--ink)] border border-[rgba(249,199,92,0.55)]">
                      {statusLabel}
                    </span>
                  ) : null}
                  {ev.isSample ? (
                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[0.76rem] font-semibold bg-[var(--secondary)] text-[var(--ink-muted)] border border-[var(--border)]">
                      Sample
                    </span>
                  ) : null}
                </div>
              ) : null}

              {ev.statusNote ? (
                <p className="text-[0.9rem] text-[var(--ink-muted)] bg-[var(--secondary)] border border-[var(--border)] rounded-[0.6rem] px-3.5 py-2.5 m-0">
                  {ev.statusNote}
                </p>
              ) : null}

              <div className="grid gap-3 pt-1">
                <div className="flex items-start gap-3 text-[0.9375rem] text-[var(--ink-muted)]">
                  <span
                    className="flex-none w-[2.6rem] border border-[var(--border)] rounded-[0.5rem] overflow-hidden text-center bg-[var(--surface)] tabular-nums"
                    aria-hidden="true"
                  >
                    <span className="block text-[0.66rem] font-bold tracking-[0.06em] uppercase bg-[var(--secondary)] text-[var(--accent-strong)] py-[0.12rem] border-b border-[var(--border)]">
                      {tile.month}
                    </span>
                    <span
                      className="block text-[1rem] font-bold text-[var(--ink)] py-[0.16rem]"
                      style={{ fontFamily: "'Alan Sans Variable', 'Alan Sans', sans-serif" }}
                    >
                      {tile.day}
                    </span>
                  </span>
                  <div>
                    <span className="block text-[var(--ink)] font-semibold">{dateLine}</span>
                    <span>{timeRange}</span>
                    {ev.previousStartsAt ? (
                      <span className="block text-[0.82rem] text-[var(--ink-muted)] mt-0.5">
                        Original date: {formatEventDateLine(ev.previousStartsAt, ev.timeZone)}
                      </span>
                    ) : null}
                  </div>
                </div>

                {(hasVenue || isOnline || ev.locationType === 'hybrid') ? (
                  <div className="flex items-start gap-3 text-[0.9375rem] text-[var(--ink-muted)]">
                    <span
                      className="flex-none w-[2.6rem] h-[2.2rem] border border-[var(--border)] rounded-[0.5rem] inline-flex items-center justify-center text-[var(--accent-strong)] bg-[var(--surface)]"
                      aria-hidden="true"
                    >
                      {isOnline ? <Video size={17} strokeWidth={1.75} /> : <MapPin size={17} strokeWidth={1.75} />}
                    </span>
                    <div className="grid gap-0.5">
                      {hasVenue ? (
                        <>
                          <span className="text-[var(--ink)] font-semibold">
                            {ev.venueUrl ? (
                              <a href={ev.venueUrl} target="_blank" rel="noreferrer">
                                {ev.venueName || ev.venueLocality}
                              </a>
                            ) : (
                              ev.venueName || ev.venueLocality
                            )}
                          </span>
                          {(ev.venueAddress || ev.venueLocality) ? (
                            <span>
                              {[ev.venueAddress, ev.venueLocality, ev.venueRegion]
                                .filter(Boolean)
                                .join(', ')}
                            </span>
                          ) : null}
                          {ev.venueInstructions ? (
                            <span className="text-[0.86rem]">{ev.venueInstructions}</span>
                          ) : null}
                        </>
                      ) : null}

                      {(isOnline || ev.locationType === 'hybrid') ? (
                        <>
                          <span className="text-[var(--ink)] font-semibold">
                            {ev.onlinePlatform || 'Online stream'}
                          </span>
                          {ev.onlineUrl ? (
                            <span>
                              <a href={ev.onlineUrl} target="_blank" rel="noreferrer">
                                Join online
                              </a>
                            </span>
                          ) : null}
                          {ev.onlineInstructions ? (
                            <span className="text-[0.86rem]">{ev.onlineInstructions}</span>
                          ) : null}
                        </>
                      ) : null}
                    </div>
                  </div>
                ) : null}
              </div>

              {ev.registrationUrl ? (
                <div className="pt-2 grid gap-1.5 justify-items-start">
                  <a
                    href={ev.registrationUrl}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-2 h-[2.65rem] px-5 rounded-[0.5rem] bg-[var(--gold)] text-[var(--gold-ink)] font-semibold text-[0.9375rem] no-underline border border-[rgba(22,50,29,0.14)] hover:brightness-95 transition-all"
                  >
                    {ev.registrationLabel || 'Register for this event'}
                    <ExternalLink size={14} strokeWidth={1.75} aria-hidden="true" />
                  </a>
                  {ev.registrationInstructions ? (
                    <p className="text-[0.84rem] text-[var(--ink-muted)] m-0">
                      {ev.registrationInstructions}
                    </p>
                  ) : null}
                </div>
              ) : null}
            </div>

            {ev.coverImageUrl ? (
              <div className="order-first sm:order-none max-w-[14rem] sm:max-w-none rounded-[0.75rem] overflow-hidden border border-[var(--border)] aspect-square bg-[var(--surface)]">
                <img
                  src={ev.coverImageUrl}
                  alt={`Poster for ${ev.title}`}
                  className="w-full h-full object-cover block"
                />
              </div>
            ) : null}
          </div>

          {(ev.description || ev.summary) ? (
            <section className="pt-5 border-t border-[var(--border)] grid gap-3">
              <h2 className="text-[1.15rem] font-bold">About this event</h2>
              {splitParagraphs(ev.description || ev.summary).map((para, i) => (
                  <p key={i} className="text-[var(--ink-muted)] m-0">
                    {para}
                  </p>
                ))}
            </section>
          ) : null}

          <footer className="pt-5 border-t border-[var(--border)] flex flex-wrap items-center justify-between gap-4 text-[0.875rem] text-[var(--ink-muted)]">
            <div>
              Hosted by{' '}
              {ev.organizerUrl ? (
                <a href={ev.organizerUrl} target="_blank" rel="noreferrer">
                  {ev.organizerName || 'webDavao'}
                </a>
              ) : (
                ev.organizerName || 'webDavao'
              )}
            </div>

            <div className="flex flex-wrap items-center gap-4">
              {ev.sourceUrl ? (
                <a href={ev.sourceUrl} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1.5">
                  <ExternalLink size={14} strokeWidth={1.75} aria-hidden="true" />
                  View original event
                </a>
              ) : null}
              {icsHref ? (
                <a href={icsHref} className="inline-flex items-center gap-1.5">
                  <CalendarPlus size={14} strokeWidth={1.75} aria-hidden="true" />
                  Add to calendar
                </a>
              ) : null}
              <a href={openajangHref} className="inline-flex items-center gap-1.5">
                <Braces size={14} strokeWidth={1.75} aria-hidden="true" />
                OpenAjang JSON
              </a>
            </div>
          </footer>
        </article>
      </main>

      <SiteFooter />
    </>
  );
}
