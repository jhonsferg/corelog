import { defineMessages } from '../i18n/language.service';
import { asApiError } from './api-error';

export type IdentityField =
  'firstName' | 'lastName' | 'phone' | 'passwordConfirmation' | 'password' | 'email';

export interface IdentityErrorTexts {
  readonly invalidName: string;
  readonly invalidPhone: string;
  readonly phoneTaken: string;
  readonly passwordMismatch: string;
  readonly emailTaken: string;
}

export const IDENTITY_ERROR_MESSAGES = defineMessages<IdentityErrorTexts>(
  {
    invalidName: 'El nombre solo admite letras, espacios, guiones y apóstrofes.',
    invalidPhone: 'El teléfono no es válido para el país elegido.',
    phoneTaken: 'Este teléfono ya está en uso en otra cuenta.',
    passwordMismatch: 'Las contraseñas no coinciden',
    emailTaken: 'Ya existe una cuenta con este correo.',
  },
  {
    invalidName: 'The name only accepts letters, spaces, hyphens and apostrophes.',
    invalidPhone: 'The phone number is not valid for the chosen country.',
    phoneTaken: 'This phone number is already used by another account.',
    passwordMismatch: 'The passwords do not match',
    emailTaken: 'An account with this email already exists.',
  },
);

const FIELD_BY_API_NAME: Readonly<Record<string, IdentityField>> = {
  first_name: 'firstName',
  last_name: 'lastName',
  phone: 'phone',
  'phone.number': 'phone',
  password_confirmation: 'passwordConfirmation',
  password: 'password',
  email: 'email',
};

const FIELD_BY_CODE: Readonly<
  Record<string, { field: IdentityField; text: keyof IdentityErrorTexts }>
> = {
  'user.invalid_name': { field: 'firstName', text: 'invalidName' },
  'user.invalid_phone': { field: 'phone', text: 'invalidPhone' },
  'user.phone_taken': { field: 'phone', text: 'phoneTaken' },
  'user.password_mismatch': { field: 'passwordConfirmation', text: 'passwordMismatch' },
  'auth.email_taken': { field: 'email', text: 'emailTaken' },
};

/**
 * Maps a failed identity request (register, profile save, password change) to form fields, by the
 * details of the error first and by stable code after. Empty when no error belongs to a field.
 * Spanish by default.
 */
export function identityFieldErrors(
  error: unknown,
  texts: IdentityErrorTexts = IDENTITY_ERROR_MESSAGES.es,
): Partial<Record<IdentityField, string>> {
  const api = asApiError(error);
  const result: Partial<Record<IdentityField, string>> = {};
  for (const detail of api.details) {
    const field = FIELD_BY_API_NAME[detail.field];
    if (field && !result[field]) result[field] = detail.message;
  }
  const byCode = FIELD_BY_CODE[api.code];
  if (byCode && !result[byCode.field]) result[byCode.field] = texts[byCode.text];
  return result;
}

/** Slugs the server reports as missing when the registration lacks a required document. */
export function missingConsentSlugs(error: unknown): string[] {
  const api = asApiError(error);
  return api.code === 'legal.consent_required' ? api.details.map((d) => d.field) : [];
}
