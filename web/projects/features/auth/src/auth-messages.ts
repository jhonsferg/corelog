import {
  asApiError,
  isRateLimited,
  rateLimitMessage,
  toastCopyOf,
  type ApiError,
  type Language,
} from '@corelog/core';

import { AUTH_ERROR_MESSAGES, englishWait } from './auth-error.messages';

export type AuthContext = 'login' | 'register';

/** Spanish words and characters only: such a message is already friendly. */
const SPANISH_HINT =
  /[áéíóúñ¿¡]|\b(el|la|los|las|de|del|no|se|un|una|que|por|para|con|tu|tus|correo|contraseña)\b/i;

function capitalized(text: string): string {
  const trimmed = text.trim();
  return trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
}

/** English rate limit or lockout, with the wait when the server sent one. */
function englishRateLimit(error: ApiError): string {
  const wait = error.retryAfterSeconds;
  const suffix =
    wait !== undefined && wait > 0
      ? ` Try again in ${englishWait(wait)}.`
      : ' Wait a moment and try again.';
  if (error.code === 'auth.account_locked') {
    return `Your account is temporarily locked after too many failed attempts.${suffix}`;
  }
  return `Too many attempts in a row.${suffix}`;
}

/** The rate limit or lockout copy in the language of the interface. */
export function rateLimitCopy(error: ApiError, language: Language): string {
  return language === 'en' ? englishRateLimit(error) : rateLimitMessage(error);
}

/**
 * The single place that turns a sign-in or sign-up failure into copy for the error banner, in the
 * language of the interface. It maps API codes first, then the English wording the server sends, and
 * never returns raw English to a Spanish screen.
 */
export function authErrorMessage(
  error: unknown,
  context: AuthContext,
  language: Language = 'es',
): string {
  const api = asApiError(error);
  const message = api.message.trim();
  const texts = AUTH_ERROR_MESSAGES[language];
  const english = language === 'en';

  if (api.code === 'auth.invalid_credentials') return texts.badCredentials;
  if (api.code === 'auth.two_factor_invalid') return texts.codeInvalid;
  if (api.code === 'auth.challenge_expired') return texts.challengeExpired;
  if (api.code === 'auth.email_taken') return texts.emailTaken;
  if (api.code === 'auth.email_not_verified') return texts.emailNotVerified;
  if (isRateLimited(api)) return english ? englishRateLimit(api) : rateLimitMessage(api);

  if (
    /invalid (email|credentials|password)|incorrect|wrong password|bad credentials/i.test(message)
  )
    return texts.badCredentials;
  if (/already (registered|exists|in use|taken)|duplicate/i.test(message)) return texts.emailTaken;
  if (/disabled|deactivated|inactive|suspended|blocked/i.test(message))
    return texts.accountDisabled;
  if (/password/i.test(message) && /(short|least|weak|characters|length)/i.test(message))
    return texts.weakPassword;

  if (api.status === 401 && context === 'login') return texts.badCredentials;
  if (api.status === 409 && context === 'register') return texts.emailTaken;

  if (message && SPANISH_HINT.test(message)) return capitalized(message);

  const fallback = context === 'login' ? texts.fallbackLogin : texts.fallbackRegister;
  if (api.status === 0 || api.status === 403 || api.status === 404) {
    if (english) {
      if (api.status === 0) return texts.network;
      return api.status === 403 ? texts.forbidden : texts.notFound;
    }
    return toastCopyOf(api, fallback).detail;
  }
  return fallback;
}
