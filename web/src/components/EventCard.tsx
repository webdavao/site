import { Link } from '@tanstack/react-router';
import { CalendarPlus, Braces, MapPin, Video } from 'lucide-react';
import {
  formatCalendarTile,
  formatEventDateLine,
  formatEventTimeRange,
} from '@/lib/dates';
import { formatStatusLabel } from '@/lib/format';
import type { EventSummary } from '@/lib/types';

export function EventCard({ event }: { event: EventSummary }) {
  const tile = formatCalendarTile(event.startsAt, event.timeZone);
  const dateLine = formatEventDateLine(event.startsAt, event.timeZone);
  const timeRange = formatEventTimeRange(event.startsAt, event.endsAt, event.timeZone);
  const statusLabel = formatStatusLabel(event.status);
  const isOnline = event.locationType === 'virtual' || event.locationType === 'online';
  const locationPrimary = isOnline
    ? event.onlinePlatform || 'Online'
    : event.venueName || event.venueLocality || 'Davao City';
  const locationSecondary = isOnline
    ? 'Online event'
    : [event.venueLocality, event.locationType === 'hybrid' ? 'Hybrid' : 'In-person']
        .filter(Boolean)
        .join(' · ');

  const hasCover = Boolean(event.coverImageUrl);

  return (
    <article
      className={
        hasCover
          ? 'bg-[var(--surface)] border border-[var(--border)] rounded-[0.85rem] p-4 sm:p-5 grid grid-cols-1 sm:grid-cols-[1fr_7.75rem] gap-5 items-start'
          : 'bg-[var(--surface)] border border-[var(--border)] rounded-[0.85rem] p-4 sm:p-5 grid gap-3'
      }
    >
      <div className="min-w-0 grid gap-2.5">
        <div className="flex flex-wrap items-center gap-2">
          <Link
            to="/events/$slug"
            params={{ slug: event.slug }}
            className="text-[1.125rem] leading-[1.28] font-bold text-[var(--ink)] no-underline hover:text-[var(--accent-strong)] hover:underline"
            style={{ fontFamily: "'Alan Sans Variable', 'Alan Sans', sans-serif" }}
          >
            {event.title}
          </Link>
          {statusLabel ? (
            <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[0.75rem] font-semibold bg-[rgba(249,199,92,0.24)] text-[var(--ink)] border border-[rgba(249,199,92,0.55)]">
              {statusLabel}
            </span>
          ) : null}
          {event.isSample ? (
            <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[0.75rem] font-semibold bg-[var(--secondary)] text-[var(--ink-muted)] border border-[var(--border)]">
              Sample
            </span>
          ) : null}
        </div>

        <div className="grid gap-2">
          <div className="flex items-center gap-2.5 text-[0.875rem] text-[var(--ink-muted)] leading-[1.35]">
            <span
              className="flex-none w-[2.35rem] border border-[var(--border)] rounded-[0.45rem] overflow-hidden text-center bg-[var(--bg)] tabular-nums"
              aria-hidden="true"
            >
              <span className="block text-[0.62rem] font-bold tracking-[0.06em] uppercase bg-[var(--secondary)] text-[var(--accent-strong)] py-[0.1rem] border-b border-[var(--border)]">
                {tile.month}
              </span>
              <span
                className="block text-[0.92rem] font-bold text-[var(--ink)] py-[0.12rem]"
                style={{ fontFamily: "'Alan Sans Variable', 'Alan Sans', sans-serif" }}
              >
                {tile.day}
              </span>
            </span>
            <div>
              <span className="block text-[var(--ink)] font-medium tabular-nums">
                {dateLine}
              </span>
              <span>{timeRange}</span>
            </div>
          </div>

          <div className="flex items-center gap-2.5 text-[0.875rem] text-[var(--ink-muted)] leading-[1.35]">
            <span
              className="flex-none w-[2.35rem] h-[1.9rem] border border-[var(--border)] rounded-[0.45rem] inline-flex items-center justify-center text-[var(--accent-strong)] bg-[var(--bg)]"
              aria-hidden="true"
            >
              {isOnline ? <Video size={15} strokeWidth={1.75} /> : <MapPin size={15} strokeWidth={1.75} />}
            </span>
            <div>
              <span className="block text-[var(--ink)] font-medium">{locationPrimary}</span>
              {locationSecondary ? <span>{locationSecondary}</span> : null}
            </div>
          </div>
        </div>

        {event.summary ? (
          <p className="text-[0.915rem] text-[var(--ink-muted)] leading-[1.52] m-0">
            {event.summary}
          </p>
        ) : null}

        <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-[0.84rem] text-[var(--ink-muted)] pt-0.5">
          <Link to="/events/$slug" params={{ slug: event.slug }}>
            Event details
          </Link>
          {event.icsUrl ? (
            <a href={event.icsUrl} className="inline-flex items-center gap-1">
              <CalendarPlus size={14} strokeWidth={1.75} aria-hidden="true" />
              Add to calendar
            </a>
          ) : null}
          <a
            href={event.openajangJsonUrl || `/events/${event.slug}/event.openajang.json`}
            className="inline-flex items-center gap-1"
          >
            <Braces size={14} strokeWidth={1.75} aria-hidden="true" />
            OpenAjang JSON
          </a>
        </div>
      </div>

      {hasCover ? (
        <Link
          to="/events/$slug"
          params={{ slug: event.slug }}
          aria-label={`View ${event.title} event details`}
          className="order-first sm:order-none max-w-[11rem] sm:max-w-none block rounded-[0.65rem] overflow-hidden border border-[var(--border)] aspect-square no-underline"
        >
          <img
            src={event.coverImageUrl}
            alt={`Poster for ${event.title}`}
            className="w-full h-full object-cover block transition-transform duration-200 hover:scale-[1.02]"
          />
        </Link>
      ) : null}
    </article>
  );
}
