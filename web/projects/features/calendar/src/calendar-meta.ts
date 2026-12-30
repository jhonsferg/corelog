import type {
  CalendarItem,
  CalendarItemKind,
  CalendarKindGroup,
  RsvpResponse,
} from '@corelog/core';

export interface KindMeta {
  readonly label: string;
  readonly icon: string;
}

export const KIND_META: Readonly<Record<CalendarItemKind, KindMeta>> = {
  event: { label: 'Event', icon: 'pi pi-calendar' },
  issue_due: { label: 'An issue is due', icon: 'pi pi-clock' },
  issue_start: { label: 'An issue starts', icon: 'pi pi-play' },
  sprint_start: { label: 'Sprint start', icon: 'pi pi-play-circle' },
  sprint_end: { label: 'Sprint end', icon: 'pi pi-flag' },
  version_release: { label: 'Version release', icon: 'pi pi-box' },
};

export const GROUP_META: Readonly<
  Record<CalendarKindGroup, { readonly label: string; readonly color: string }>
> = {
  events: { label: 'Events', color: 'var(--cl-chart-1)' },
  issues: { label: 'Issues', color: 'var(--cl-chart-2)' },
  sprints: { label: 'Sprints', color: 'var(--cl-chart-4)' },
  versions: { label: 'Versions', color: 'var(--cl-chart-3)' },
};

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

export const COLOR_OPTIONS: readonly { readonly value: string; readonly label: string }[] = [
  { value: 'blue', label: 'Blue' },
  { value: 'indigo', label: 'Indigo' },
  { value: 'purple', label: 'Purple' },
  { value: 'pink', label: 'Pink' },
  { value: 'red', label: 'Red' },
  { value: 'orange', label: 'Orange' },
  { value: 'amber', label: 'Amber' },
  { value: 'green', label: 'Green' },
  { value: 'teal', label: 'Teal' },
  { value: 'gray', label: 'Gray' },
];

export const RSVP_LABEL: Readonly<Record<RsvpResponse, string>> = {
  needs_action: 'No answer',
  accepted: 'Going',
  declined: 'Not going',
  tentative: 'Maybe',
};

export const VISIBILITY_LABEL = {
  private: 'Only me and the guests',
  project: 'Project members',
  organization: 'The whole organization',
} as const;

/** Time range for an accessible name or a chip: "10:00 - 11:00", or "All day". */
export function timeLabel(item: CalendarItem): string {
  if (item.allDay) return 'All day';
  const format = (iso: string): string =>
    new Date(iso).toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' });
  return `${format(item.startsAt)} - ${format(item.endsAt)}`;
}

/** Name read by a screen reader for one item. */
export function itemAriaLabel(item: CalendarItem): string {
  const kind = KIND_META[item.kind].label;
  const project = item.projectKey ? `, project ${item.projectKey}` : '';
  return `${kind}: ${item.title}, ${timeLabel(item)}${project}`;
}
