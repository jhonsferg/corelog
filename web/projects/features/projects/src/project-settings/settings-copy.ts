import { ApiError, ProjectMemberRole, asApiError } from '@corelog/core';

/** Spanish name of each project role. */
export const ROLE_LABELS: Record<ProjectMemberRole, string> = {
  lead: 'Lead',
  contributor: 'Contributor',
  viewer: 'Viewer',
};

/** Short explanation of each project role, for the pickers and the roles page. */
export const ROLE_SUMMARIES: Record<ProjectMemberRole, string> = {
  lead: 'Leads the project: configures it and manages people.',
  contributor: 'Works on the issues of the project.',
  viewer: 'Looks at the project and follows issues, without editing.',
};

export const ROLE_ORDER: readonly ProjectMemberRole[] = ['lead', 'contributor', 'viewer'];

export const ROLE_OPTIONS = ROLE_ORDER.map((role) => ({ value: role, label: ROLE_LABELS[role] }));

/** Spanish copy of the errors that the project settings endpoints answer with a stable code. */
const MESSAGES_BY_CODE: Readonly<Record<string, string>> = {
  'project.last_lead':
    'The project must keep at least one lead. Name another lead before changing or removing this person.',
  'project.archived': 'The project is archived. Restore it to make changes.',
  'project.user_not_in_org': 'That person does not belong to the organization of the project.',
  'project.user_not_found': 'That person was not found.',
  'project.team_not_in_org': 'That team does not belong to the organization of the project.',
  'project.team_grant_not_found': 'That team no longer has access to the project.',
  'project.confirmation_mismatch': 'The typed name does not match the project name.',
  'project.already_archived': 'The project was already archived.',
  'project.not_archived': 'The project was not archived.',
  'project.not_found': 'The project does not exist or you do not have access to it.',
};

/** Message for the person: the copy of the code when known, otherwise the server text, otherwise the fallback. */
export function settingsErrorMessage(error: unknown, fallback: string): string {
  const apiError: ApiError = asApiError(error);
  if (apiError.status === 403)
    return 'You do not have permission to make this change in the project.';
  return MESSAGES_BY_CODE[apiError.code] ?? (apiError.message.trim() || fallback);
}
