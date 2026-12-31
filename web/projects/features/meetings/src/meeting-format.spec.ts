import {
  MEDIA_UNAVAILABLE_MESSAGE,
  isHost,
  isMediaUnavailable,
  isModerator,
  localDateTimeToIso,
  meetingErrorMessage,
  meetingTimeLabel,
} from './meeting-format';

describe('meeting-format', () => {
  it('explains a missing media provider in Spanish', () => {
    const error = {
      status: 503,
      code: 'meeting.media_unavailable',
      message: 'El servicio de videollamadas no está configurado en este servidor',
      details: [],
    };
    expect(meetingErrorMessage(error)).toBe(MEDIA_UNAVAILABLE_MESSAGE);
    expect(isMediaUnavailable(error)).toBe(true);
  });

  it('keeps a Spanish message from the server and falls back when there is none', () => {
    expect(
      meetingErrorMessage({
        status: 409,
        code: 'meeting.locked',
        message: 'La reunión está bloqueada',
        details: [],
      }),
    ).toBe('La reunión está bloqueada');
    expect(
      isMediaUnavailable({ status: 409, code: 'meeting.locked', message: '', details: [] }),
    ).toBe(false);
    expect(
      meetingErrorMessage({ status: 500, code: 'http.500', message: ' ', details: [] }),
    ).toContain('Inténtalo de nuevo');
  });

  it('gives moderation to hosts and co-hosts, and ending to the host only', () => {
    expect(isModerator('host')).toBe(true);
    expect(isModerator('cohost')).toBe(true);
    expect(isModerator('member')).toBe(false);
    expect(isModerator(null)).toBe(false);
    expect(isHost('host')).toBe(true);
    expect(isHost('cohost')).toBe(false);
  });

  it('converts a datetime-local value to an ISO instant and rejects empty input', () => {
    expect(localDateTimeToIso('')).toBeNull();
    expect(localDateTimeToIso('no es fecha')).toBeNull();
    const iso = localDateTimeToIso('2026-03-10T09:30');
    expect(iso).not.toBeNull();
    expect(new Date(iso!).getTime()).toBe(new Date(2026, 2, 10, 9, 30).getTime());
  });

  it('labels persistent rooms without a date and empty scheduled starts clearly', () => {
    expect(meetingTimeLabel('persistent', null)).toBe('Sala fija');
    expect(meetingTimeLabel('scheduled', null)).toBe('Sin fecha de inicio');
    expect(meetingTimeLabel('scheduled', '2026-03-10T09:30:00Z')).toContain('Inicio: ');
  });
});
