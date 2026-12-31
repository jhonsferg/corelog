import { computed, inject, type Signal } from '@angular/core';
import {
  injectMessages,
  LanguageService,
  weekDays,
  type CalendarItem,
  type CalendarItemKind,
  type CalendarKindGroup,
  type CalendarViewMode,
  type EventVisibility,
  type Language,
  type RsvpResponse,
} from '@corelog/core';

import { CALENDAR_LABEL_MESSAGES } from './calendar-labels.messages';

export type CalendarLabelTexts = typeof CALENDAR_LABEL_MESSAGES.es;

export interface KindMeta {
  readonly label: string;
  readonly icon: string;
}

export interface GroupMeta {
  readonly label: string;
  readonly color: string;
}

export interface ColorOption {
  readonly value: string;
  readonly label: string;
}

/** The calendar labels in one language; built from the texts of the current language. */
export interface CalendarLabels {
  /** Locale of the dates and times in the current language. */
  readonly locale: string;
  readonly kinds: Readonly<Record<CalendarItemKind, KindMeta>>;
  readonly groups: Readonly<Record<CalendarKindGroup, GroupMeta>>;
  readonly colorOptions: readonly ColorOption[];
  readonly rsvp: Readonly<Record<RsvpResponse, string>>;
  readonly visibility: Readonly<Record<EventVisibility, string>>;
  /** Time range for a chip: "10:00 - 11:00", or "All day" for all-day items. */
  timeLabel(item: CalendarItem): string;
  /** Name read by a screen reader for one item. */
  ariaLabel(item: CalendarItem): string;
  /** A day in words, such as "viernes, 27 de noviembre de 2026". */
  fullDate(date: Date): string;
  /** Heading of a view, such as "noviembre de 2026" or "23 - 29 nov 2026". */
  title(view: CalendarViewMode, anchor: Date): string;
}

function capitalized(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

function viewHeading(view: CalendarViewMode, anchor: Date, locale: string): string {
  if (view === 'day') {
    return capitalized(
      anchor.toLocaleDateString(locale, {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        year: 'numeric',
      }),
    );
  }
  if (view === 'week') {
    const days = weekDays(anchor);
    const first = days[0];
    const last = days[6];
    const sameMonth = first.getMonth() === last.getMonth();
    const start = first.toLocaleDateString(locale, {
      day: 'numeric',
      ...(sameMonth ? {} : { month: 'short' }),
    });
    const end = last.toLocaleDateString(locale, {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
    });
    return `${start} - ${end}`;
  }
  return capitalized(anchor.toLocaleDateString(locale, { month: 'long', year: 'numeric' }));
}

const KIND_ICONS: Readonly<Record<CalendarItemKind, string>> = {
  event: 'pi pi-calendar',
  issue_due: 'pi pi-clock',
  issue_start: 'pi pi-play',
  sprint_start: 'pi pi-play-circle',
  sprint_end: 'pi pi-flag',
  version_release: 'pi pi-box',
};

const GROUP_COLORS: Readonly<Record<CalendarKindGroup, string>> = {
  events: 'var(--cl-chart-1)',
  issues: 'var(--cl-chart-2)',
  sprints: 'var(--cl-chart-4)',
  versions: 'var(--cl-chart-3)',
};

const COLOR_KEYS = [
  'blue',
  'indigo',
  'purple',
  'pink',
  'red',
  'orange',
  'amber',
  'green',
  'teal',
  'gray',
] as const;

/** Chart token of each event color key. Derived dates are colored by their kind. */
const EVENT_COLORS: Readonly<Record<string, string>> = {
  gray: 'var(--cl-chart-6)',
  red: 'var(--cl-chart-5)',
  orange: 'var(--cl-chart-2)',
  amber: 'var(--cl-chart-7)',
  green: 'var(--cl-chart-3)',
  teal: 'var(--cl-chart-8)',
  blue: 'var(--cl-chart-1)',
  indigo: 'var(--cl-chart-1)',
  purple: 'var(--cl-chart-4)',
  pink: 'var(--cl-chart-5)',
};

const KIND_COLORS: Readonly<Record<Exclude<CalendarItemKind, 'event'>, string>> = {
  issue_due: 'var(--cl-chart-2)',
  issue_start: 'var(--cl-chart-8)',
  sprint_start: 'var(--cl-chart-4)',
  sprint_end: 'var(--cl-chart-4)',
  version_release: 'var(--cl-chart-3)',
};

/** CSS color (a token reference) of an item, fed to the chip as a custom property. */
export function itemColor(item: Pick<CalendarItem, 'kind' | 'color'>): string {
  if (item.kind === 'event') return EVENT_COLORS[item.color] ?? 'var(--cl-chart-1)';
  return KIND_COLORS[item.kind];
}

/** Locale used to format the times and dates of the calendar. */
export function calendarLocale(language: Language): string {
  return language === 'en' ? 'en-US' : 'es-ES';
}

/** The calendar labels built from the texts of one language. */
export function calendarLabels(texts: CalendarLabelTexts, language: Language): CalendarLabels {
  const locale = calendarLocale(language);
  const clock = (iso: string): string =>
    new Date(iso).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' });
  const timeLabel = (item: CalendarItem): string => {
    if (item.allDay) return texts.allDay;
    return `${clock(item.startsAt)} - ${clock(item.endsAt)}`;
  };
  const kinds = Object.fromEntries(
    (Object.keys(KIND_ICONS) as CalendarItemKind[]).map((kind) => [
      kind,
      { label: texts.kinds[kind], icon: KIND_ICONS[kind] },
    ]),
  ) as Record<CalendarItemKind, KindMeta>;
  const groups = Object.fromEntries(
    (Object.keys(GROUP_COLORS) as CalendarKindGroup[]).map((group) => [
      group,
      { label: texts.groups[group], color: GROUP_COLORS[group] },
    ]),
  ) as Record<CalendarKindGroup, GroupMeta>;

  return {
    locale,
    kinds,
    groups,
    colorOptions: COLOR_KEYS.map((value) => ({ value, label: texts.colors[value] })),
    rsvp: texts.rsvp,
    visibility: texts.visibility,
    timeLabel,
    title: (view, anchor) => viewHeading(view, anchor, locale),
    fullDate: (date) =>
      date.toLocaleDateString(locale, {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        year: 'numeric',
      }),
    ariaLabel: (item) =>
      texts.itemAria(
        kinds[item.kind].label,
        item.title,
        timeLabel(item),
        item.projectKey || null,
      ),
  };
}

/** The calendar labels in the current language; call it in an injection context. */
export function injectCalendarLabels(): Signal<CalendarLabels> {
  const texts = injectMessages(CALENDAR_LABEL_MESSAGES);
  const language = inject(LanguageService).language;
  return computed(() => calendarLabels(texts(), language()));
}
