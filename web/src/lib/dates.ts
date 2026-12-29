const DEFAULT_TZ = 'Asia/Manila';

const DATE_ONLY_RE = /^\d{4}-\d{2}-\d{2}$/;

export function isDateOnlyString(raw: string): boolean {
  return DATE_ONLY_RE.test(raw.trim());
}

function parseDateValue(iso: string): Date {
  const trimmed = iso.trim();
  if (isDateOnlyString(trimmed)) {
    return new Date(`${trimmed}T12:00:00Z`);
  }
  return new Date(trimmed);
}

export function formatCalendarTile(iso: string, timeZone = DEFAULT_TZ): { month: string; day: string } {
  const date = parseDateValue(iso);
  if (Number.isNaN(date.getTime())) {
    return { month: 'TBD', day: '—' };
  }
  const tz = isDateOnlyString(iso) ? 'UTC' : timeZone || DEFAULT_TZ;
  const month = new Intl.DateTimeFormat('en-US', { month: 'short', timeZone: tz }).format(date);
  const day = new Intl.DateTimeFormat('en-US', { day: 'numeric', timeZone: tz }).format(date);
  return { month, day };
}

export function formatEventDateLine(iso: string, timeZone = DEFAULT_TZ): string {
  const date = parseDateValue(iso);
  if (Number.isNaN(date.getTime())) return '';
  return new Intl.DateTimeFormat('en-US', {
    weekday: 'long',
    month: 'long',
    day: 'numeric',
    year: 'numeric',
    timeZone: isDateOnlyString(iso) ? 'UTC' : timeZone || DEFAULT_TZ,
  }).format(date);
}

export function formatEventTimeRange(
  startsAt: string,
  endsAt?: string,
  timeZone = DEFAULT_TZ,
): string {
  if (isDateOnlyString(startsAt)) return 'Date only · time TBA';
  const start = new Date(startsAt);
  if (Number.isNaN(start.getTime())) return '';
  const tz = timeZone || DEFAULT_TZ;
  const fmt = new Intl.DateTimeFormat('en-US', {
    hour: 'numeric',
    minute: '2-digit',
    timeZone: tz,
  });
  const startStr = fmt.format(start);
  const tzLabel = tz === 'Asia/Manila' ? 'PHT' : tz;

  if (!endsAt || isDateOnlyString(endsAt)) return `${startStr} ${tzLabel}`;
  const end = new Date(endsAt);
  if (Number.isNaN(end.getTime())) return `${startStr} ${tzLabel}`;
  return `${startStr} – ${fmt.format(end)} ${tzLabel}`;
}

export function formatIssueDate(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return new Intl.DateTimeFormat('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    timeZone: DEFAULT_TZ,
  }).format(date);
}

export type EventTimeGroup = 'happening' | 'upcoming' | 'past';

export function classifyEventTiming(
  startsAt: string,
  endsAt: string,
  nowMs: number,
): EventTimeGroup {
  const startMs = Date.parse(startsAt);
  if (Number.isNaN(startMs)) return 'upcoming';
  const endMs = endsAt ? Date.parse(endsAt) : startMs + 3 * 60 * 60 * 1000;
  if (nowMs >= startMs && nowMs <= endMs) return 'happening';
  if (nowMs > endMs) return 'past';
  return 'upcoming';
}

export function extractDomain(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, '');
  } catch {
    return url;
  }
}
