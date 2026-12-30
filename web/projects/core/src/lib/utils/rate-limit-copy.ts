import type { ApiError } from '../models';

/** "1 minute", "45 seconds", "2 hours": a wait written for a person. */
export function waitText(seconds: number): string {
  const total = Math.max(1, Math.ceil(seconds));
  if (total < 60) return total === 1 ? '1 second' : `${total} seconds`;
  const minutes = Math.ceil(total / 60);
  if (minutes < 60) return minutes === 1 ? '1 minute' : `${minutes} minutes`;
  const hours = Math.ceil(minutes / 60);
  return hours === 1 ? '1 hour' : `${hours} hours`;
}

/** True for the answers that ask the person to wait: too many requests and a locked account. */
export function isRateLimited(error: ApiError): boolean {
  return (
    error.status === 429 ||
    error.code === 'auth.rate_limited' ||
    error.code === 'auth.account_locked'
  );
}

/** Message for a rate limit or a lockout, with the wait when the server sent one. */
export function rateLimitMessage(error: ApiError): string {
  const wait = error.retryAfterSeconds;
  const suffix =
    wait !== undefined && wait > 0
      ? ` Try again in ${waitText(wait)}.`
      : ' Wait a moment and try again.';
  if (error.code === 'auth.account_locked') {
    return `Your account is temporarily locked because of too many failed attempts.${suffix}`;
  }
  return `Too many attempts in a row.${suffix}`;
}
