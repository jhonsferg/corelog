import { PLATFORM_FORMAT_MESSAGES } from './platform-format.messages';
import {
  OUTBOX_STATUS_TONES,
  durationLabel,
  relativeTimeLabel,
  scheduleLabel,
} from './platform-format';

const NOW = new Date('2026-11-27T12:00:00Z');

describe('platform format', () => {
  it('words past and future times in the interface language', () => {
    expect(relativeTimeLabel('2026-11-27T11:55:00Z', 'es', NOW)).toBe('hace 5 minutos');
    expect(relativeTimeLabel('2026-11-27T10:00:00Z', 'es', NOW)).toBe('hace 2 horas');
    expect(relativeTimeLabel('2026-11-27T12:00:30Z', 'es', NOW)).toBe('dentro de 30 segundos');
  });

  it('shows a dash for a missing or invalid date', () => {
    expect(relativeTimeLabel(null, 'es', NOW)).toBe('-');
    expect(relativeTimeLabel('nope', 'es', NOW)).toBe('-');
  });

  it('reads durations and schedules', () => {
    const es = PLATFORM_FORMAT_MESSAGES.es;
    expect(durationLabel(120, 'es')).toBe('120 ms');
    expect(durationLabel(3200, 'es')).toBe('3,2 s');
    expect(durationLabel(null, 'es')).toBe('-');
    expect(scheduleLabel('every 10s', es)).toBe('Cada 10 segundos');
    expect(scheduleLabel('every 1h', es)).toBe('Cada hora');
    expect(scheduleLabel('daily at 08:00 UTC', es)).toBe('Cada día a las 08:00 UTC');
    expect(scheduleLabel('0 8 * * *', es)).toBe('0 8 * * *');
  });

  it('colors sent green, pending neutral and dead red', () => {
    expect(OUTBOX_STATUS_TONES).toEqual({ pending: 'neutral', sent: 'green', dead: 'red' });
  });
});
