import { asApiError } from './api-error';

export type IdentityField =
  'firstName' | 'lastName' | 'phone' | 'passwordConfirmation' | 'password' | 'email';

const FIELD_BY_API_NAME: Readonly<Record<string, IdentityField>> = {
  first_name: 'firstName',
  last_name: 'lastName',
  phone: 'phone',
  'phone.number': 'phone',
  password_confirmation: 'passwordConfirmation',
  password: 'password',
  email: 'email',
};

const FIELD_BY_CODE: Readonly<Record<string, { field: IdentityField; message: string }>> = {
  'user.invalid_name': {
    field: 'firstName',
    message: 'The name only allows letters, spaces, hyphens and apostrophes.',
  },
  'user.invalid_phone': {
    field: 'phone',
    message: 'The phone number is not valid for the chosen country.',
  },
  'user.phone_taken': {
    field: 'phone',
    message: 'This phone number is already used by another account.',
  },
  'user.password_mismatch': {
    field: 'passwordConfirmation',
    message: 'The passwords do not match',
  },
  'auth.email_taken': { field: 'email', message: 'An account with this email already exists.' },
};

/**
 * Maps a failed identity request (register, profile save, password change) to form fields, by the
 * details of the error first and by stable code after. Empty when no error belongs to a field.
 */
export function identityFieldErrors(error: unknown): Partial<Record<IdentityField, string>> {
  const api = asApiError(error);
  const result: Partial<Record<IdentityField, string>> = {};
  for (const detail of api.details) {
    const field = FIELD_BY_API_NAME[detail.field];
    if (field && !result[field]) result[field] = detail.message;
  }
  const byCode = FIELD_BY_CODE[api.code];
  if (byCode && !result[byCode.field]) result[byCode.field] = byCode.message;
  return result;
}

/** Slugs the server reports as missing when the registration lacks a required document. */
export function missingConsentSlugs(error: unknown): string[] {
  const api = asApiError(error);
  return api.code === 'legal.consent_required' ? api.details.map((d) => d.field) : [];
}
