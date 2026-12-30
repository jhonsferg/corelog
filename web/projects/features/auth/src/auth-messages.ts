import { asApiError, isRateLimited, rateLimitMessage, toastCopyOf } from '@corelog/core';

export type AuthContext = 'login' | 'register';

const FALLBACKS: Readonly<Record<AuthContext, string>> = {
  login: 'Sign-in failed. Check your data and try again.',
  register: 'The account could not be created. Try again in a few minutes.',
};

const BAD_CREDENTIALS = 'The email or password is incorrect. Check them and try again.';
const CODE_INVALID = 'The code is not valid or was already used. Check it and try again.';
const CHALLENGE_EXPIRED = 'The verification expired. Sign in again.';
const EMAIL_TAKEN = 'An account with this email already exists. Sign in or use another email.';
const ACCOUNT_DISABLED =
  'Your account is deactivated. Ask an administrator of your organization to reactivate it.';
const WEAK_PASSWORD = 'The password is too weak. Use at least 8 characters.';
const EMAIL_NOT_VERIFIED =
  'Your email is not verified yet. Open the link in the message we sent you and sign in again.';

function capitalized(text: string): string {
  const trimmed = text.trim();
  return trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
}

/**
 * The single place that turns a sign-in or sign-up failure into copy for the error banner.
 * It maps API codes first, then the wording the server sends; only client errors show that wording.
 */
export function authErrorMessage(error: unknown, context: AuthContext): string {
  const api = asApiError(error);
  const message = api.message.trim();

  if (api.code === 'auth.invalid_credentials') return BAD_CREDENTIALS;
  if (api.code === 'auth.two_factor_invalid') return CODE_INVALID;
  if (api.code === 'auth.challenge_expired') return CHALLENGE_EXPIRED;
  if (api.code === 'auth.email_taken') return EMAIL_TAKEN;
  if (api.code === 'auth.email_not_verified') return EMAIL_NOT_VERIFIED;
  if (isRateLimited(api)) return rateLimitMessage(api);

  if (
    /invalid (email|credentials|password)|incorrect|wrong password|bad credentials/i.test(message)
  )
    return BAD_CREDENTIALS;
  if (/already (registered|exists|in use|taken)|duplicate/i.test(message)) return EMAIL_TAKEN;
  if (/disabled|deactivated|inactive|suspended|blocked/i.test(message)) return ACCOUNT_DISABLED;
  if (/password/i.test(message) && /(short|least|weak|characters|length)/i.test(message))
    return WEAK_PASSWORD;

  if (api.status === 401 && context === 'login') return BAD_CREDENTIALS;
  if (api.status === 409 && context === 'register') return EMAIL_TAKEN;

  if (api.status === 0 || api.status === 403 || api.status === 404) {
    return toastCopyOf(api, FALLBACKS[context]).detail;
  }
  if (message && api.status >= 400 && api.status < 500) return capitalized(message);
  return FALLBACKS[context];
}
