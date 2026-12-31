import { describe, expect, it } from 'vitest';
import { suggestEmailCorrection } from './emailTypo';

describe('suggestEmailCorrection', () => {
  it.each([
    ['you@gmial.com', 'you@gmail.com'],
    ['you@gamil.com', 'you@gmail.com'],
    ['you@gnail.com', 'you@gmail.com'],
    ['you@gmail.con', 'you@gmail.com'],
    ['dev@GMAIL.CO', 'dev@gmail.com'],
    ['reader@yaho.com', 'reader@yahoo.com'],
    ['reader@yahoo.con', 'reader@yahoo.com'],
    ['builder@hotmal.com', 'builder@hotmail.com'],
    ['builder@outlok.com', 'builder@outlook.com'],
    ['builder@iclod.com', 'builder@icloud.com'],
    ['builder@protonmial.com', 'builder@protonmail.com'],
    ['  user@gmaill.com  ', 'user@gmail.com'],
  ])('suggests %s -> %s', (input, expected) => {
    expect(suggestEmailCorrection(input)).toBe(expected);
  });

  it.each([
    '',
    'not-an-email',
    '@gmial.com',
    'you@',
    'you@gmail.com',
    'you@yahoo.com',
    'you@outlook.com',
    'you@icloud.com',
    'you@webdavao.org',
    'you@company.co.ph',
  ])('returns null for %s', (input) => {
    expect(suggestEmailCorrection(input)).toBeNull();
  });
});
