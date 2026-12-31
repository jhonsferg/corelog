import {
  asApiError,
  type MeetingKind,
  type MeetingRole,
  type MeetingStatus,
  type MeetingTrackSource,
} from '@corelog/core';

/** Error code of a 503 when the server has no media provider configured. */
export const MEDIA_UNAVAILABLE_CODE = 'meeting.media_unavailable';

export const MEDIA_UNAVAILABLE_MESSAGE =
  'Las videollamadas no están disponibles en este servidor en este momento. Pide a un administrador que configure el servicio de video.';

const FALLBACK_MESSAGE = 'No se pudo completar la acción. Inténtalo de nuevo.';

export const MEETING_KIND_LABELS: Readonly<Record<MeetingKind, string>> = {
  instant: 'Instantánea',
  scheduled: 'Programada',
  persistent: 'Permanente',
};

export const MEETING_STATUS_LABELS: Readonly<Record<MeetingStatus, string>> = {
  open: 'Abierta',
  locked: 'Bloqueada',
  ended: 'Finalizada',
  expired: 'Caducada',
};

export const MEETING_ROLE_LABELS: Readonly<Record<MeetingRole, string>> = {
  host: 'Anfitrión',
  cohost: 'Coanfitrión',
  member: 'Miembro',
  guest: 'Invitado',
};

/** Label of the button that mutes a participant's track, by source. */
export const MEETING_TRACK_LABELS: Readonly<Record<MeetingTrackSource, string>> = {
  camera: 'Silenciar cámara',
  microphone: 'Silenciar micrófono',
  screen_share: 'Detener pantalla compartida',
  screen_share_audio: 'Silenciar audio de la pantalla',
};

/** Spanish text for a failed meeting call. A missing media provider gets its own clear message. */
export function meetingErrorMessage(error: unknown): string {
  const api = asApiError(error);
  if (api.code === MEDIA_UNAVAILABLE_CODE) {
    return MEDIA_UNAVAILABLE_MESSAGE;
  }
  return api.message.trim() ? api.message : FALLBACK_MESSAGE;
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

const DATE_TIME = new Intl.DateTimeFormat('es', { dateStyle: 'medium', timeStyle: 'short' });

/** Date and time of a room, in the reader's time zone. Empty when the room has no date. */
export function formatMeetingDate(iso: string | null): string {
  if (!iso) return '';
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? '' : DATE_TIME.format(date);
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
export function meetingTimeLabel(kind: MeetingKind, startsAt: string | null): string {
  if (kind === 'persistent') return 'Sala fija';
  const formatted = formatMeetingDate(startsAt);
  return formatted ? `Inicio: ${formatted}` : 'Sin fecha de inicio';
}
