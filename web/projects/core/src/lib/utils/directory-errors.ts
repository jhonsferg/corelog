import { defineMessages } from '../i18n/language.service';
import { asApiError } from './api-error';

export interface DirectoryErrorTexts {
  readonly forbidden: string;
}

export const DIRECTORY_ERROR_MESSAGES = defineMessages<DirectoryErrorTexts>(
  {
    forbidden:
      'No tienes permiso para ver el directorio de esta organización. Pide acceso a un administrador.',
  },
  {
    forbidden:
      'You do not have permission to view the directory of this organization. Ask an administrator for access.',
  },
);

export const FORBIDDEN_DIRECTORY_MESSAGE = DIRECTORY_ERROR_MESSAGES.es.forbidden;

/**
 * Message for a failed directory load: guests (403) get the explanation, other failures the API
 * message. Spanish by default.
 */
export function describeDirectoryError(
  error: unknown,
  texts: DirectoryErrorTexts = DIRECTORY_ERROR_MESSAGES.es,
): string {
  const apiError = asApiError(error);
  return apiError.status === 403 ? texts.forbidden : apiError.message;
}
