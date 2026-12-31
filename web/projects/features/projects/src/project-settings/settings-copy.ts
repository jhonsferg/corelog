import { ApiError, ProjectMemberRole, asApiError } from '@corelog/core';

import { SETTINGS_COPY_MESSAGES, SettingsCopy } from './settings-copy.messages';

/** Spanish name of each project role. */
export const ROLE_LABELS: Record<ProjectMemberRole, string> = {
  lead: 'Líder',
  contributor: 'Colaborador',
  viewer: 'Observador',
};

/** Short explanation of each project role, for the pickers and the roles page. */
export const ROLE_SUMMARIES: Record<ProjectMemberRole, string> = {
  lead: 'Dirige el proyecto: lo configura y gestiona a las personas.',
  contributor: 'Trabaja en las incidencias del proyecto.',
  viewer: 'Consulta el proyecto y sigue las incidencias, sin editar.',
};

export const ROLE_ORDER: readonly ProjectMemberRole[] = ['lead', 'contributor', 'viewer'];

export const ROLE_OPTIONS = ROLE_ORDER.map((role) => ({ value: role, label: ROLE_LABELS[role] }));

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
