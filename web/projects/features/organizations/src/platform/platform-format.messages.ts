import { defineMessages } from '@corelog/core';

/** Texts of the platform screens: statuses, durations and schedules. */
export const PLATFORM_FORMAT_MESSAGES = defineMessages(
  {
    outbox: { pending: 'En cola', sent: 'Enviado', dead: 'Fallido' },
    run: { running: 'En curso', ok: 'Correcta', error: 'Con error', abandoned: 'Abandonada' },
    dailyAt: (time: string) => `Cada día a las ${time} UTC`,
    every: (value: number, one: string, many: string) =>
      value === 1 ? `Cada ${one}` : `Cada ${value} ${many}`,
    units: {
      ms: { one: 'milisegundo', many: 'milisegundos' },
      s: { one: 'segundo', many: 'segundos' },
      m: { one: 'minuto', many: 'minutos' },
      h: { one: 'hora', many: 'horas' },
      d: { one: 'día', many: 'días' },
    },
  },
  {
    outbox: { pending: 'Queued', sent: 'Sent', dead: 'Failed' },
    run: { running: 'Running', ok: 'Successful', error: 'With error', abandoned: 'Abandoned' },
    dailyAt: (time: string) => `Every day at ${time} UTC`,
    every: (value: number, one: string, many: string) =>
      value === 1 ? `Every ${one}` : `Every ${value} ${many}`,
    units: {
      ms: { one: 'millisecond', many: 'milliseconds' },
      s: { one: 'second', many: 'seconds' },
      m: { one: 'minute', many: 'minutes' },
      h: { one: 'hour', many: 'hours' },
      d: { one: 'day', many: 'days' },
    },
  },
);

export type PlatformFormatTexts = (typeof PLATFORM_FORMAT_MESSAGES)['es'];
