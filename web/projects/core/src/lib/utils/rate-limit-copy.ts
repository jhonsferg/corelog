import type { ApiError } from '../models';
import { defineMessages } from '../i18n/language.service';

export interface WaitTexts {
  readonly second: string;
  readonly seconds: (count: number) => string;
  readonly minute: string;
  readonly minutes: (count: number) => string;
  readonly hour: string;
  readonly hours: (count: number) => string;
}

export interface RateLimitTexts {
  readonly wait: WaitTexts;
  readonly lockedOut: string;
  readonly tooMany: string;
  readonly retryIn: (wait: string) => string;
  readonly waitAMoment: string;
}

export const RATE_LIMIT_MESSAGES = defineMessages<RateLimitTexts>(
  {
    wait: {
      second: '1 segundo',
      seconds: (count) => `${count} segundos`,
      minute: '1 minuto',
      minutes: (count) => `${count} minutos`,
      hour: '1 hora',
      hours: (count) => `${count} horas`,
    },
    lockedOut: 'Tu cuenta está bloqueada temporalmente por demasiados intentos fallidos.',
    tooMany: 'Demasiados intentos seguidos.',
    retryIn: (wait) => ` Inténtalo de nuevo en ${wait}.`,
    waitAMoment: ' Espera un momento e inténtalo de nuevo.',
  },
  {
    wait: {
      second: '1 second',
      seconds: (count) => `${count} seconds`,
      minute: '1 minute',
      minutes: (count) => `${count} minutes`,
      hour: '1 hour',
      hours: (count) => `${count} hours`,
    },
    lockedOut: 'Your account is temporarily locked after too many failed attempts.',
    tooMany: 'Too many attempts in a row.',
    retryIn: (wait) => ` Try again in ${wait}.`,
    waitAMoment: ' Wait a moment and try again.',
  },
);

/** "1 minuto", "45 segundos", "2 horas": a wait written for a person. Spanish by default. */
export function waitText(
  seconds: number,
  texts: WaitTexts = RATE_LIMIT_MESSAGES.es.wait,
): string {
  const total = Math.max(1, Math.ceil(seconds));
  if (total < 60) return total === 1 ? texts.second : texts.seconds(total);
  const minutes = Math.ceil(total / 60);
  if (minutes < 60) return minutes === 1 ? texts.minute : texts.minutes(minutes);
  const hours = Math.ceil(minutes / 60);
  return hours === 1 ? texts.hour : texts.hours(hours);
}

/** True for the answers that ask the person to wait: too many requests and a locked account. */
export function isRateLimited(error: ApiError): boolean {
  return (
    error.status === 429 ||
    error.code === 'auth.rate_limited' ||
    error.code === 'auth.account_locked'
  );
}

/**
 * Message for a rate limit or a lockout, with the wait when the server sent one. Spanish by default.
 */
export function rateLimitMessage(
  error: ApiError,
  texts: RateLimitTexts = RATE_LIMIT_MESSAGES.es,
): string {
  const wait = error.retryAfterSeconds;
  const suffix =
    wait !== undefined && wait > 0
      ? texts.retryIn(waitText(wait, texts.wait))
      : texts.waitAMoment;
  if (error.code === 'auth.account_locked') {
    return `${texts.lockedOut}${suffix}`;
  }
  return `${texts.tooMany}${suffix}`;
}
