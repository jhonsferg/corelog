import { ApiError, ProjectMemberRole, asApiError } from '@corelog/core';

import { SETTINGS_COPY_MESSAGES, SettingsCopy } from './settings-copy.messages';

export const ROLE_ORDER: readonly ProjectMemberRole[] = ['lead', 'contributor', 'viewer'];

/**
 * Message for the person: the copy of the code when known, otherwise the server text, otherwise the
 * fallback. `copy` is the screen texts in the language in use; Spanish by default.
 */
export function settingsErrorMessage(
  error: unknown,
  fallback: string,
  copy: SettingsCopy = SETTINGS_COPY_MESSAGES.es,
): string {
  const apiError: ApiError = asApiError(error);
  if (apiError.status === 403) return copy.forbidden;
  const known: string | undefined = Object.hasOwn(copy.errors, apiError.code)
    ? copy.errors[apiError.code as keyof SettingsCopy['errors']]
    : undefined;
  return known ?? (apiError.message.trim() || fallback);
}
