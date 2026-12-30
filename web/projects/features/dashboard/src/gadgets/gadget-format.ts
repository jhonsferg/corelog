import type { ActivityGadgetItem } from '@corelog/core';

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

function pad(value: number): string {
  return String(value).padStart(2, '0');
}

/** "Dec 3, 14:05" for an ISO timestamp; the text itself when it is not a date. */
export function formatDateTime(value: string, allDay = false): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  const day = `${MONTHS[date.getMonth()]} ${date.getDate()}`;
  return allDay ? day : `${day}, ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** "Dec 3" for an ISO day or timestamp. */
export function formatShortDay(value: string | null): string {
  if (!value) return '';
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(value);
  if (!match) return value;
  return `${MONTHS[Number(match[2]) - 1]} ${Number(match[3])}`;
}

/** "14:05" of an ISO timestamp. */
export function formatClock(value: string): string {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? '' : `${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** Whether an ISO day lies before today (local calendar). */
export function isPastDay(value: string | null, now: Date = new Date()): boolean {
  const match = value ? /^(\d{4})-(\d{2})-(\d{2})/.exec(value) : null;
  if (!match) return false;
  const today = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
  return match[0] < today;
}

/** Tone of a status category as the API names it. */
export function categoryTone(category: string): 'neutral' | 'blue' | 'green' {
  if (category === 'done') return 'green';
  return category === 'in_progress' || category === 'progress' ? 'blue' : 'neutral';
}

/** What the person did in an activity entry, as a short phrase. */
export function activityVerb(item: ActivityGadgetItem): string {
  switch (item.action) {
    case 'created':
      return 'created';
    case 'status_changed':
      return item.newValue ? `moved to "${item.newValue}"` : 'changed the status of';
    case 'assignee_changed':
      return item.newValue ? `assigned ${item.newValue} to` : 'changed the assignee of';
    case 'comment':
    case 'commented':
      return 'commented on';
    case 'field_changed':
      return item.field ? `changed ${item.field} of` : 'updated';
    default:
      return 'updated';
  }
}

/** Names of the favorite types in Spanish. */
export const FAVORITE_TYPE_LABELS: Readonly<Record<string, string>> = {
  project: 'Project',
  filter: 'Filter',
  board: 'Board',
  dashboard: 'Dashboard',
  issue: 'Issue',
};

export const COLUMN_LABELS: Readonly<Record<string, string>> = {
  key: 'Key',
  summary: 'Summary',
  status: 'Status',
  priority: 'Priority',
  type: 'Type',
  assignee: 'Assignee',
  due: 'Due',
  updated: 'Updated',
};

/** Label of a statistics group that has no value ("Unassigned" and similar). */
export function groupLabel(label: string): string {
  return label.trim() === '' ? 'No value' : label;
}
