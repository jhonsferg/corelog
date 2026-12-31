import type { ActivityGadgetItem } from '@corelog/core';

import { GADGET_FORMAT_MESSAGES, GadgetFormatTexts } from './gadget-format.messages';

const DEFAULT_TEXTS = GADGET_FORMAT_MESSAGES.es;

function pad(value: number): string {
  return String(value).padStart(2, '0');
}

/** "3 dic, 14:05" for an ISO timestamp; the text itself when it is not a date. */
export function formatDateTime(
  value: string,
  allDay = false,
  texts: GadgetFormatTexts = DEFAULT_TEXTS,
): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  const day = `${date.getDate()} ${texts.months[date.getMonth()]}`;
  return allDay ? day : `${day}, ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** "3 dic" for an ISO day or timestamp. */
export function formatShortDay(
  value: string | null,
  texts: GadgetFormatTexts = DEFAULT_TEXTS,
): string {
  if (!value) return '';
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(value);
  if (!match) return value;
  return `${Number(match[3])} ${texts.months[Number(match[2]) - 1]}`;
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
export function activityVerb(
  item: ActivityGadgetItem,
  texts: GadgetFormatTexts = DEFAULT_TEXTS,
): string {
  const verbs = texts.verbs;
  switch (item.action) {
    case 'created':
      return verbs.created;
    case 'status_changed':
      return item.newValue ? verbs.movedTo(item.newValue) : verbs.changedStatus;
    case 'assignee_changed':
      return item.newValue ? verbs.assignedTo(item.newValue) : verbs.changedAssignee;
    case 'comment':
    case 'commented':
      return verbs.commented;
    case 'field_changed':
      return item.field ? verbs.changedField(item.field) : verbs.updated;
    default:
      return verbs.updated;
  }
}

/** Name of a favorite type ("Proyecto", "Filtro"); the type itself when it is unknown. */
export function favoriteTypeLabel(type: string, texts: GadgetFormatTexts = DEFAULT_TEXTS): string {
  return (texts.favoriteTypes as Readonly<Record<string, string>>)[type] ?? type;
}

/** Name of an issue column of the list gadget; the key itself when it is unknown. */
export function columnLabel(key: string, texts: GadgetFormatTexts = DEFAULT_TEXTS): string {
  return (texts.columns as Readonly<Record<string, string>>)[key] ?? key;
}

/** Spanish names of the favorite types, until every gadget reads them from its texts. */
export const FAVORITE_TYPE_LABELS: Readonly<Record<string, string>> =
  GADGET_FORMAT_MESSAGES.es.favoriteTypes;

/** Spanish names of the list columns, until every gadget reads them from its texts. */
export const COLUMN_LABELS: Readonly<Record<string, string>> = GADGET_FORMAT_MESSAGES.es.columns;

/** Label of a statistics group that has no value ("Sin valor" and similar). */
export function groupLabel(label: string, texts: GadgetFormatTexts = DEFAULT_TEXTS): string {
  return label.trim() === '' ? texts.noValue : label;
}
