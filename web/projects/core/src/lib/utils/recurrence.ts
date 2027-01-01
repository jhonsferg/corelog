import { defineMessages } from '../i18n/language.service';
/** Repetition of a calendar event, in the subset of RFC 5545 the API accepts. */
export type RecurrenceFreq = 'NONE' | 'DAILY' | 'WEEKLY' | 'MONTHLY' | 'YEARLY';
export type WeekdayCode = 'MO' | 'TU' | 'WE' | 'TH' | 'FR' | 'SA' | 'SU';

export type RecurrenceEnd =
  | { readonly kind: 'never' }
  | { readonly kind: 'count'; readonly count: number }
  | { readonly kind: 'until'; readonly date: string };

export interface RecurrenceSpec {
  readonly freq: RecurrenceFreq;
  readonly interval: number;
  /** Only used by weekly rules. */
  readonly weekdays: readonly WeekdayCode[];
  readonly end: RecurrenceEnd;
}

export const WEEKDAY_CODES: readonly WeekdayCode[] = ['MO', 'TU', 'WE', 'TH', 'FR', 'SA', 'SU'];

export interface RecurrenceTexts {
  /** Locale of the dates written in the summary. */
  readonly locale: string;
  /** Plural names, for "los lunes y miércoles" (Spanish) or "on Mondays" (English). */
  readonly weekdayPlural: Readonly<Record<WeekdayCode, string>>;
  /** Singular names, for "el lunes" or "on Monday". */
  readonly weekdaySingular: Readonly<Record<WeekdayCode, string>>;
  readonly weekdayShort: Readonly<Record<WeekdayCode, string>>;
  readonly weekdayLabel: Readonly<Record<WeekdayCode, string>>;
  readonly and: string;
  readonly never: string;
  readonly unit: Readonly<
    Record<'DAILY' | 'WEEKLY' | 'MONTHLY' | 'YEARLY', { one: string; many: (n: number) => string }>
  >;
  /** Days introduced by a single weekday (" el lunes", " on Monday"). */
  readonly dayOne: (day: string) => string;
  /** Days after a list of weekdays (" los lunes y miércoles", " on Monday and Wednesday"). */
  readonly dayMany: (days: string) => string;
  readonly countOne: string;
  readonly countMany: (n: number) => string;
  readonly until: (date: string) => string;
}

export const RECURRENCE_MESSAGES = defineMessages<RecurrenceTexts>(
  {
    locale: 'es-ES',
    weekdayPlural: {
      MO: 'lunes',
      TU: 'martes',
      WE: 'miércoles',
      TH: 'jueves',
      FR: 'viernes',
      SA: 'sábados',
      SU: 'domingos',
    },
    weekdaySingular: {
      MO: 'lunes',
      TU: 'martes',
      WE: 'miércoles',
      TH: 'jueves',
      FR: 'viernes',
      SA: 'sábado',
      SU: 'domingo',
    },
    weekdayShort: {
      MO: 'L',
      TU: 'M',
      WE: 'X',
      TH: 'J',
      FR: 'V',
      SA: 'S',
      SU: 'D',
    },
    weekdayLabel: {
      MO: 'Lunes',
      TU: 'Martes',
      WE: 'Miércoles',
      TH: 'Jueves',
      FR: 'Viernes',
      SA: 'Sábado',
      SU: 'Domingo',
    },
    and: 'y',
    never: 'No se repite',
    unit: {
      DAILY: { one: 'Cada día', many: (n) => `Cada ${n} días` },
      WEEKLY: { one: 'Cada semana', many: (n) => `Cada ${n} semanas` },
      MONTHLY: { one: 'Cada mes', many: (n) => `Cada ${n} meses` },
      YEARLY: { one: 'Cada año', many: (n) => `Cada ${n} años` },
    },
    dayOne: (day) => ` el ${day}`,
    dayMany: (days) => ` los ${days}`,
    countOne: ', 1 vez',
    countMany: (n) => `, ${n} veces`,
    until: (date) => `, hasta el ${date}`,
  },
  {
    locale: 'en-US',
    weekdayPlural: {
      MO: 'Mondays',
      TU: 'Tuesdays',
      WE: 'Wednesdays',
      TH: 'Thursdays',
      FR: 'Fridays',
      SA: 'Saturdays',
      SU: 'Sundays',
    },
    weekdaySingular: {
      MO: 'Monday',
      TU: 'Tuesday',
      WE: 'Wednesday',
      TH: 'Thursday',
      FR: 'Friday',
      SA: 'Saturday',
      SU: 'Sunday',
    },
    weekdayShort: {
      MO: 'M',
      TU: 'T',
      WE: 'W',
      TH: 'T',
      FR: 'F',
      SA: 'S',
      SU: 'S',
    },
    weekdayLabel: {
      MO: 'Monday',
      TU: 'Tuesday',
      WE: 'Wednesday',
      TH: 'Thursday',
      FR: 'Friday',
      SA: 'Saturday',
      SU: 'Sunday',
    },
    and: 'and',
    never: 'Does not repeat',
    unit: {
      DAILY: { one: 'Every day', many: (n) => `Every ${n} days` },
      WEEKLY: { one: 'Every week', many: (n) => `Every ${n} weeks` },
      MONTHLY: { one: 'Every month', many: (n) => `Every ${n} months` },
      YEARLY: { one: 'Every year', many: (n) => `Every ${n} years` },
    },
    dayOne: (day) => ` on ${day}`,
    dayMany: (days) => ` on ${days}`,
    countOne: ', 1 time',
    countMany: (n) => `, ${n} times`,
    until: (date) => `, until ${date}`,
  },
);

/** Spanish names of the weekdays, kept for callers that render outside a language context. */
export const WEEKDAY_SHORT: Readonly<Record<WeekdayCode, string>> =
  RECURRENCE_MESSAGES.es.weekdayShort;
export const WEEKDAY_LABEL: Readonly<Record<WeekdayCode, string>> =
  RECURRENCE_MESSAGES.es.weekdayLabel;

export const NO_RECURRENCE: RecurrenceSpec = {
  freq: 'NONE',
  interval: 1,
  weekdays: [],
  end: { kind: 'never' },
};

export const MAX_RECURRENCE_COUNT = 999;
export const MAX_RECURRENCE_INTERVAL = 99;

/** Weekday code of a local date (getDay 0 is Sunday). */
export function weekdayCodeOf(date: Date): WeekdayCode {
  return WEEKDAY_CODES[(date.getDay() + 6) % 7];
}

function isWeekday(value: string): value is WeekdayCode {
  return (WEEKDAY_CODES as readonly string[]).includes(value);
}

function untilToIso(value: string): string | null {
  const match = /^(\d{4})(\d{2})(\d{2})/.exec(value);
  return match ? `${match[1]}-${match[2]}-${match[3]}` : null;
}

/** Reads a rule such as `FREQ=WEEKLY;BYDAY=MO,WE;COUNT=10`. Anything unreadable is "no repetition". */
export function parseRecurrence(rule: string | null | undefined): RecurrenceSpec {
  if (!rule) return NO_RECURRENCE;
  const parts = new Map<string, string>();
  for (const piece of rule.replace(/^RRULE:/i, '').split(';')) {
    const [key, value] = piece.split('=');
    if (key && value !== undefined) parts.set(key.trim().toUpperCase(), value.trim());
  }
  const freq = parts.get('FREQ');
  if (freq !== 'DAILY' && freq !== 'WEEKLY' && freq !== 'MONTHLY' && freq !== 'YEARLY') {
    return NO_RECURRENCE;
  }
  const interval = Math.min(
    Math.max(Number.parseInt(parts.get('INTERVAL') ?? '1', 10) || 1, 1),
    MAX_RECURRENCE_INTERVAL,
  );
  const weekdays = (parts.get('BYDAY') ?? '')
    .split(',')
    .map((code) => code.trim().toUpperCase())
    .filter(isWeekday);
  const count = Number.parseInt(parts.get('COUNT') ?? '', 10);
  const until = untilToIso(parts.get('UNTIL') ?? '');
  const end: RecurrenceEnd =
    Number.isFinite(count) && count > 0
      ? { kind: 'count', count }
      : until
        ? { kind: 'until', date: until }
        : { kind: 'never' };
  return { freq, interval, weekdays: freq === 'WEEKLY' ? weekdays : [], end };
}

/** Rule text for the API, or null when the event does not repeat. */
export function buildRecurrence(spec: RecurrenceSpec): string | null {
  if (spec.freq === 'NONE') return null;
  const parts = [`FREQ=${spec.freq}`];
  if (spec.interval > 1) parts.push(`INTERVAL=${spec.interval}`);
  if (spec.freq === 'WEEKLY' && spec.weekdays.length > 0) {
    const ordered = WEEKDAY_CODES.filter((code) => spec.weekdays.includes(code));
    parts.push(`BYDAY=${ordered.join(',')}`);
  }
  if (spec.end.kind === 'count') parts.push(`COUNT=${spec.end.count}`);
  if (spec.end.kind === 'until') parts.push(`UNTIL=${spec.end.date.replaceAll('-', '')}`);
  return parts.join(';');
}

function joinList(items: readonly string[], and: string): string {
  if (items.length <= 1) return items.join('');
  return `${items.slice(0, -1).join(', ')} ${and} ${items[items.length - 1]}`;
}

function longDate(iso: string, locale: string): string {
  const [year, month, day] = iso.split('-').map(Number);
  return new Date(year, month - 1, day).toLocaleDateString(locale, {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  });
}

/**
 * Human summary of a rule, in Spanish by default, for example "Cada semana los lunes y miércoles,
 * 10 veces".
 */
export function summarizeRecurrence(
  spec: RecurrenceSpec,
  texts: RecurrenceTexts = RECURRENCE_MESSAGES.es,
): string {
  if (spec.freq === 'NONE') return texts.never;
  const n = spec.interval;
  const unit = texts.unit[spec.freq];
  let text = n === 1 ? unit.one : unit.many(n);
  if (spec.freq === 'WEEKLY') {
    const days = WEEKDAY_CODES.filter((code) => spec.weekdays.includes(code));
    if (days.length === 1) text += texts.dayOne(texts.weekdaySingular[days[0]]);
    else if (days.length > 1) {
      text += texts.dayMany(
        joinList(
          days.map((code) => texts.weekdayPlural[code]),
          texts.and,
        ),
      );
    }
  }
  if (spec.end.kind === 'count') {
    text += spec.end.count === 1 ? texts.countOne : texts.countMany(spec.end.count);
  } else if (spec.end.kind === 'until') {
    text += texts.until(longDate(spec.end.date, texts.locale));
  }
  return text;
}
