import { ApiError } from '@corelog/core';

import { authErrorMessage } from './auth-messages';

function api(patch: Partial<ApiError>): ApiError {
  return { status: 500, code: 'unknown', message: '', details: [], ...patch };
}

describe('authErrorMessage', () => {
  it('maps the credentials code and its server message to the same copy', () => {
    const byCode = api({ status: 401, code: 'auth.invalid_credentials', message: 'x' });
    const byText = api({ status: 401, message: 'invalid email or password' });
    expect(authErrorMessage(byCode, 'login')).toContain('incorrect');
    expect(authErrorMessage(byText, 'login')).toContain('incorrect');
  });

  it('maps an email already registered on sign-up', () => {
    expect(
      authErrorMessage(api({ status: 409, message: 'email is already registered' }), 'register'),
    ).toContain('An account with this email already exists');
    expect(authErrorMessage(api({ status: 409, code: 'auth.email_taken' }), 'register')).toContain(
      'An account with this email already exists',
    );
  });

  it('keeps client error messages and capitalizes them', () => {
    expect(authErrorMessage(api({ status: 400, message: 'the email is not valid' }), 'login')).toBe(
      'The email is not valid',
    );
  });

  it('never returns technical messages', () => {
    const text = authErrorMessage(api({ status: 500, message: 'database exploded' }), 'login');
    expect(text).toContain('Sign-in failed');
    expect(authErrorMessage(api({ status: 0, message: 'Network down' }), 'register')).toContain(
      'connection',
    );
  });

  it('explains throttling and disabled accounts', () => {
    expect(authErrorMessage(api({ status: 429, message: 'slow down' }), 'login')).toContain(
      'Too many attempts',
    );
    expect(authErrorMessage(api({ status: 403, message: 'user is disabled' }), 'login')).toContain(
      'deactivated',
    );
  });

  it('tells the wait of a rate limit, a lockout and an unverified email', () => {
    const limited = api({ status: 429, code: 'auth.rate_limited', retryAfterSeconds: 90 });
    expect(authErrorMessage(limited, 'login')).toContain('2 minutes');
    const locked = api({ status: 423, code: 'auth.account_locked', retryAfterSeconds: 30 });
    expect(authErrorMessage(locked, 'login')).toContain('locked');
    const unverified = api({ status: 403, code: 'auth.email_not_verified', message: 'x' });
    expect(authErrorMessage(unverified, 'login')).toContain('is not verified');
  });
});
