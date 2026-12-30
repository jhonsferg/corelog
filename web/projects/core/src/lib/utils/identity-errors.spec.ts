import { identityFieldErrors, missingConsentSlugs } from './identity-errors';

function apiError(code: string, details: { field: string; message: string }[] = []) {
  return { status: 422, code, message: 'x', details };
}

describe('identityFieldErrors', () => {
  it('maps the details of the error to form fields', () => {
    const errors = identityFieldErrors(
      apiError('validation.failed', [
        { field: 'first_name', message: 'is required' },
        { field: 'password_confirmation', message: 'Do not match' },
      ]),
    );
    expect(errors).toEqual({ firstName: 'is required', passwordConfirmation: 'Do not match' });
  });

  it('falls back to the stable code when there are no details', () => {
    expect(identityFieldErrors(apiError('user.invalid_phone')).phone).toContain('phone');
    expect(identityFieldErrors(apiError('user.phone_taken')).phone).toContain('already used');
    expect(identityFieldErrors(apiError('user.invalid_name')).firstName).toBeTruthy();
    expect(identityFieldErrors(apiError('user.password_mismatch')).passwordConfirmation).toBe(
      'The passwords do not match',
    );
  });

  it('returns nothing for an error that belongs to no field', () => {
    expect(identityFieldErrors(apiError('http.500'))).toEqual({});
  });
});

describe('missingConsentSlugs', () => {
  it('lists the slugs the server says are missing', () => {
    const error = apiError('legal.consent_required', [
      { field: 'privacy_policy', message: 'Missing' },
      { field: 'terms_of_use', message: 'Missing' },
    ]);
    expect(missingConsentSlugs(error)).toEqual(['privacy_policy', 'terms_of_use']);
    expect(missingConsentSlugs(apiError('other'))).toEqual([]);
  });
});
