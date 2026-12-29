import { describe, expect, it } from 'vitest';
import {
  DEFAULT_ORIGIN,
  formatStatusLabel,
  pickKindLabel,
  scopeLabel,
  splitParagraphs,
} from './format';

describe('format helpers', () => {
  it('exposes the default canonical origin', () => {
    expect(DEFAULT_ORIGIN).toBe('https://webdavao.org');
  });

  it('maps newsletter pick kinds with Link fallback', () => {
    expect(pickKindLabel('demo')).toBe('Demo');
    expect(pickKindLabel('article')).toBe('Article');
    expect(pickKindLabel('launch')).toBe('Launch');
    expect(pickKindLabel('other')).toBe('Link');
  });

  it('maps event scopes and preserves unknown values', () => {
    expect(scopeLabel('davao')).toBe('Davao');
    expect(scopeLabel('ph')).toBe('PH');
    expect(scopeLabel('online')).toBe('Online');
    expect(scopeLabel('mindanao')).toBe('mindanao');
  });

  it('maps event statuses and hides unknown or scheduled values', () => {
    expect(formatStatusLabel('rescheduled')).toBe('Rescheduled');
    expect(formatStatusLabel('cancelled')).toBe('Cancelled');
    expect(formatStatusLabel('postponed')).toBe('Postponed');
    expect(formatStatusLabel('moved_online')).toBe('Moved online');
    expect(formatStatusLabel('scheduled')).toBe('');
  });

  it('splits multi-paragraph text while trimming and skipping blanks', () => {
    expect(splitParagraphs('')).toEqual([]);
    expect(splitParagraphs('  First paragraph.  \n\n\n  Second paragraph.\nLine two.  \n\n  ')).toEqual([
      'First paragraph.',
      'Second paragraph.\nLine two.',
    ]);
  });
});
