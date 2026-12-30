import { describe, expect, it } from 'vitest';

import { relativeTime } from './relative-time';

const NOW = new Date('2026-11-26T12:00:00Z');

describe('relativeTime', () => {
  it('describes recent dates in Spanish', () => {
    expect(relativeTime('2026-11-26T11:59:40Z', NOW)).toBe('just now');
    expect(relativeTime('2026-11-26T11:30:00Z', NOW)).toBe('30 minutes ago');
    expect(relativeTime('2026-11-26T09:00:00Z', NOW)).toBe('3 hours ago');
    expect(relativeTime('2026-11-25T11:00:00Z', NOW)).toBe('yesterday');
    expect(relativeTime('2026-11-12T12:00:00Z', NOW)).toBe('2 weeks ago');
  });

  it('returns null for old, future or invalid dates', () => {
    expect(relativeTime('2026-09-01T00:00:00Z', NOW)).toBeNull();
    expect(relativeTime('2026-12-01T00:00:00Z', NOW)).toBeNull();
    expect(relativeTime('not a date', NOW)).toBeNull();
  });
});
