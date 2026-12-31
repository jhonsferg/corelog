import { Language } from '@corelog/core';

import { RELATIVE_TIME_MESSAGES } from './relative-time.messages';

const MINUTE_MS = 60_000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;
const WEEK_MS = 7 * DAY_MS;

const FORMATTERS: Readonly<Record<Language, Intl.RelativeTimeFormat>> = {
  es: new Intl.RelativeTimeFormat('es', { numeric: 'auto' }),
  en: new Intl.RelativeTimeFormat('en', { numeric: 'auto' }),
};

/**
 * Short relative time ("hace 3 horas", "3 hours ago") for dates up to four weeks old. Older
 * dates, future dates and invalid input return null, so the caller shows the absolute date.
 */
export function relativeTime(
  iso: string,
  now: Date = new Date(),
  language: Language = 'es',
): string | null {
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) {
    return null;
  }
  const elapsed = now.getTime() - then;
  if (elapsed < 0 || elapsed >= 4 * WEEK_MS) {
    return null;
  }
  const formatter = FORMATTERS[language];
  if (elapsed < MINUTE_MS) {
    return RELATIVE_TIME_MESSAGES[language].justNow;
  }
  if (elapsed < HOUR_MS) {
    return formatter.format(-Math.floor(elapsed / MINUTE_MS), 'minute');
  }
  if (elapsed < DAY_MS) {
    return formatter.format(-Math.floor(elapsed / HOUR_MS), 'hour');
  }
  if (elapsed < WEEK_MS) {
    return formatter.format(-Math.floor(elapsed / DAY_MS), 'day');
  }
  return formatter.format(-Math.floor(elapsed / WEEK_MS), 'week');
}
