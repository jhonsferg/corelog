import { Language } from '@corelog/core';

import { relativeTime } from '../issue-list/relative-time';

const EXACT: Readonly<Record<Language, Intl.DateTimeFormat>> = {
  es: new Intl.DateTimeFormat('es', { dateStyle: 'long', timeStyle: 'short' }),
  en: new Intl.DateTimeFormat('en', { dateStyle: 'long', timeStyle: 'short' }),
};
const SHORT: Readonly<Record<Language, Intl.DateTimeFormat>> = {
  es: new Intl.DateTimeFormat('es', { dateStyle: 'short', timeStyle: 'short' }),
  en: new Intl.DateTimeFormat('en', { dateStyle: 'short', timeStyle: 'short' }),
};

/** Relative text ("hace 3 horas") for recent dates, the short date for older ones. */
export function timeAgo(iso: string, language: Language = 'es'): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return relativeTime(iso, new Date(), language) ?? SHORT[language].format(date);
}

/** Full date and time, for tooltips next to a relative time. */
export function exactDate(iso: string, language: Language = 'es'): string {
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? iso : EXACT[language].format(date);
}
