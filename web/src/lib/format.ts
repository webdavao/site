export const DEFAULT_ORIGIN = 'https://webdavao.org';

export function pickKindLabel(kind: string): string {
  switch (kind) {
    case 'demo':
      return 'Demo';
    case 'article':
      return 'Article';
    case 'launch':
      return 'Launch';
    default:
      return 'Link';
  }
}

export function scopeLabel(scope: string): string {
  switch (scope) {
    case 'davao':
      return 'Davao';
    case 'ph':
      return 'PH';
    case 'online':
      return 'Online';
    default:
      return scope;
  }
}

export function formatStatusLabel(status: string): string {
  switch (status) {
    case 'rescheduled':
      return 'Rescheduled';
    case 'cancelled':
      return 'Cancelled';
    case 'postponed':
      return 'Postponed';
    case 'moved_online':
      return 'Moved online';
    default:
      return '';
  }
}

export function splitParagraphs(text: string): string[] {
  return (text || '')
    .split(/\n{2,}/)
    .map((p) => p.trim())
    .filter(Boolean);
}
