import { ApiError, isApiError } from '@corelog/core';

import { AdminErrorTexts } from './admin-error.messages';

/** Message for an organization admin failure, keyed by the API code. Falls back to the server text. */
export function adminErrorMessage(
  error: unknown,
  fallback: string,
  texts: AdminErrorTexts,
): string {
  if (!isApiError(error)) return fallback;
  const messages: Readonly<Record<string, string>> = texts;
  const known = messages[error.code];
  if (known) return known;
  return error.message || fallback;
}

/** True when the failure is the last-owner protection, so pages can explain it inline. */
export function isLastOwnerError(error: unknown): boolean {
  return isApiError(error) && (error as ApiError).code === 'org.last_owner';
}
