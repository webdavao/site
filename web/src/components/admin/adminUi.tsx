import type { ReactNode } from 'react';

export const BTN_PRIMARY =
  'inline-flex items-center justify-center gap-1.5 h-[2.45rem] px-3.5 rounded-[0.5rem] bg-[var(--gold)] text-[var(--gold-ink)] border border-[rgba(22,50,29,0.16)] text-[0.86rem] font-semibold cursor-pointer hover:opacity-92 disabled:opacity-50 disabled:cursor-not-allowed transition-opacity';

export const BTN_SECONDARY =
  'inline-flex items-center justify-center gap-1.5 h-[2.45rem] px-3.5 rounded-[0.5rem] bg-[var(--surface)] text-[var(--ink)] border border-[var(--border)] text-[0.86rem] font-semibold cursor-pointer hover:bg-[var(--secondary)] disabled:opacity-50 disabled:cursor-not-allowed transition-colors';

export const BTN_DANGER =
  'inline-flex items-center justify-center gap-1.5 h-[2.45rem] px-3.5 rounded-[0.5rem] bg-[var(--surface)] text-[var(--danger)] border border-[var(--danger)] text-[0.86rem] font-semibold cursor-pointer hover:opacity-85 disabled:opacity-50 disabled:cursor-not-allowed transition-opacity';

export const BTN_ICON =
  'inline-flex items-center justify-center w-8 h-8 rounded-[0.45rem] bg-[var(--surface)] text-[var(--ink-muted)] border border-[var(--border)] cursor-pointer hover:text-[var(--ink)] hover:bg-[var(--secondary)] disabled:opacity-35 disabled:cursor-not-allowed transition-colors';

export const INPUT_CLS =
  'w-full h-[2.5rem] px-3 rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] text-[0.9rem] placeholder:text-[var(--ink-muted)]/70';

export const TEXTAREA_CLS =
  'w-full px-3 py-2 rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] text-[0.9rem] leading-[1.55] placeholder:text-[var(--ink-muted)]/70 resize-y';

export const SELECT_CLS =
  'h-[2.5rem] min-w-0 max-w-full px-2.5 rounded-[0.5rem] border border-[var(--input-border)] bg-[var(--surface)] text-[var(--ink)] text-[0.88rem]';

export const LABEL_CLS = 'block text-[0.8rem] font-semibold text-[var(--ink)] mb-1';

export function formatBytesKB(bytes: number): string {
  return `${(bytes / 1024).toFixed(1)} KB`;
}

export function formatShortTimestamp(raw?: string): string {
  if (!raw) return '—';
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return raw;
  return d.toLocaleString('en-PH', {
    timeZone: 'Asia/Manila',
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  });
}

/** Converts an `<input type="datetime-local">` value interpreted as Asia/Manila (UTC+8) to UTC RFC3339. */
export function manilaLocalToUtcIso(localValue: string): string {
  const trimmed = localValue.trim();
  if (!trimmed) return '';
  const withSeconds = trimmed.length === 16 ? `${trimmed}:00` : trimmed;
  const d = new Date(`${withSeconds}+08:00`);
  if (Number.isNaN(d.getTime())) return '';
  return d.toISOString();
}

export function generateBlockId(prefix = 'b'): string {
  return `${prefix}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 7)}`;
}

export function StatusPill({
  tone = 'neutral',
  children,
}: {
  tone?: 'neutral' | 'good' | 'warn' | 'danger';
  children: ReactNode;
}) {
  const styles =
    tone === 'good'
      ? 'bg-[var(--secondary)] text-[var(--accent-strong)] border-[var(--accent-strong)]/40'
      : tone === 'danger'
        ? 'bg-[var(--surface)] text-[var(--danger)] border-[var(--danger)]/50'
        : tone === 'warn'
          ? 'bg-[var(--surface)] text-[var(--ink)] border-[var(--gold-warm)]'
          : 'bg-[var(--secondary)] text-[var(--ink-muted)] border-[var(--border)]';

  return (
    <span
      className={`inline-flex items-center px-2 py-0.5 rounded-full border text-[0.74rem] font-semibold whitespace-nowrap ${styles}`}
    >
      {children}
    </span>
  );
}
