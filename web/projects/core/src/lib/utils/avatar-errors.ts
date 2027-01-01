import { AVATAR_MAX_BYTES, AVATAR_MIME_TYPES } from '../models/people.model';
import { defineMessages } from '../i18n/language.service';
import { asApiError } from './api-error';

export interface AvatarErrorTexts {
  readonly type: string;
  readonly size: string;
  readonly invalid: string;
}

export const AVATAR_ERROR_MESSAGES = defineMessages<AvatarErrorTexts>(
  {
    type: 'Formato no válido. Usa una imagen PNG, JPEG o WebP.',
    size: 'La imagen supera los 2 MB. Elige una más ligera.',
    invalid: 'La imagen no es válida. Usa un PNG, JPEG o WebP.',
  },
  {
    type: 'Unsupported format. Use a PNG, JPEG or WebP image.',
    size: 'The image is larger than 2 MB. Choose a lighter one.',
    invalid: 'The image is not valid. Use a PNG, JPEG or WebP image.',
  },
);

export const AVATAR_TYPE_MESSAGE = AVATAR_ERROR_MESSAGES.es.type;
export const AVATAR_SIZE_MESSAGE = AVATAR_ERROR_MESSAGES.es.size;
export const AVATAR_INVALID_MESSAGE = AVATAR_ERROR_MESSAGES.es.invalid;

/**
 * Client-side check before uploading. Returns a message, or null when the file is acceptable.
 * Spanish by default.
 */
export function validateAvatarFile(
  file: {
    readonly type: string;
    readonly size: number;
  },
  texts: AvatarErrorTexts = AVATAR_ERROR_MESSAGES.es,
): string | null {
  if (!AVATAR_MIME_TYPES.includes(file.type)) return texts.type;
  if (file.size > AVATAR_MAX_BYTES) return texts.size;
  return null;
}

/**
 * Message for the stable avatar error codes returned by the API, or null for any other failure.
 * Spanish by default.
 */
export function avatarErrorMessage(
  error: unknown,
  texts: AvatarErrorTexts = AVATAR_ERROR_MESSAGES.es,
): string | null {
  const apiError = asApiError(error);
  if (apiError.code === 'user.avatar_too_large' || apiError.status === 413) return texts.size;
  if (apiError.code === 'user.avatar_invalid') return texts.invalid;
  return null;
}
