import {
  asApiError,
  type Language,
  type MeetingKind,
  type MeetingRole,
  type MeetingStatus,
  type MeetingTrackSource,
} from '@corelog/core';

import { MEETING_FORMAT_MESSAGES } from './meeting-format.messages';

/** Error code of a 503 when the server has no media provider configured. */
export const MEDIA_UNAVAILABLE_CODE = 'meeting.media_unavailable';

/** The message for a server without a media provider, in the given language. */
export function mediaUnavailableMessage(language: Language = 'es'): string {
  return MEETING_FORMAT_MESSAGES[language].mediaUnavailable;
}

/** Name of a room kind in the given language. */
export function meetingKindLabel(kind: MeetingKind, language: Language = 'es'): string {
  return MEETING_FORMAT_MESSAGES[language].kinds[kind];
}

/** Name of a room status in the given language. */
export function meetingStatusLabel(status: MeetingStatus, language: Language = 'es'): string {
  return MEETING_FORMAT_MESSAGES[language].statuses[status];
}

/** Name of a role in the given language. */
export function meetingRoleLabel(role: MeetingRole, language: Language = 'es'): string {
  return MEETING_FORMAT_MESSAGES[language].roles[role];
}

/** Label of the button that mutes a participant's track, by source, in the given language. */
export function meetingTrackLabel(source: MeetingTrackSource, language: Language = 'es'): string {
  return MEETING_FORMAT_MESSAGES[language].tracks[source];
}

/**
 * Text for a failed meeting call, in the given language. A missing media provider gets its own
 * clear message; a server message is shown as the server sent it.
 */
export function meetingErrorMessage(error: unknown, language: Language = 'es'): string {
  const api = asApiError(error);
  if (api.code === MEDIA_UNAVAILABLE_CODE) {
    return mediaUnavailableMessage(language);
  }
  return api.message.trim() ? api.message : MEETING_FORMAT_MESSAGES[language].fallbackError;
}

/** True for the failures of a meeting that is not reachable with the media server. */
export function isMediaUnavailable(error: unknown): boolean {
  return asApiError(error).code === MEDIA_UNAVAILABLE_CODE;
}

/** Hosts and co-hosts moderate the room: they see the controls that mute, remove and lock. */
export function isModerator(role: MeetingRole | null): boolean {
  return role === 'host' || role === 'cohost';
}

/** Only the host ends the meeting for everyone. */
export function isHost(role: MeetingRole | null): boolean {
  return role === 'host';
}

/** Date and time of a room, in the reader's time zone. Empty when the room has no date. */
export function formatMeetingDate(iso: string | null, language: Language = 'es'): string {
  if (!iso) return '';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  return new Intl.DateTimeFormat(language, { dateStyle: 'medium', timeStyle: 'short' }).format(
    date,
  );
}

/**
 * Converts the value of a datetime-local field (read as local time) to an ISO 8601 instant.
 * Returns null for an empty or invalid value.
 */
export function localDateTimeToIso(value: string): string | null {
  if (!value) return null;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : date.toISOString();
}

/** Time line of a room in the list: its start when it has one, otherwise what kind of room it is. */
export function meetingTimeLabel(
  kind: MeetingKind,
  startsAt: string | null,
  language: Language = 'es',
): string {
  const texts = MEETING_FORMAT_MESSAGES[language];
  if (kind === 'persistent') return texts.persistentRoom;
  const formatted = formatMeetingDate(startsAt, language);
  return formatted ? texts.startsAt(formatted) : texts.noStartDate;
}
