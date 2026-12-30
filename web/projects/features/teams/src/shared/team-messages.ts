import { isApiError } from '@corelog/core';

/** Spanish message of a failed call: the API message when there is one, otherwise the fallback. */
export function messageOf(error: unknown, fallback: string): string {
  return isApiError(error) && error.message ? error.message : fallback;
}

/** Message for a failed membership change, mapped from the stable error code. */
export function memberErrorMessage(error: unknown, fallback: string): string {
  const code = isApiError(error) ? error.code : null;
  if (code === 'team.member_exists') return 'That person is already a member of the team.';
  if (code === 'team.user_not_in_org') return 'That person does not belong to the organization.';
  if (code === 'team.forbidden')
    return 'You do not have permission to manage the members of this team.';
  return messageOf(error, fallback);
}

/** Long date of the team creation, for example "November 1, 2026". */
export function formatTeamDate(iso: string): string {
  return new Date(iso).toLocaleDateString('en-US', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  });
}

/** Member count text in Spanish; a team without a count from the API shows zero members. */
export function memberCountText(count: number | undefined): string {
  const value = count ?? 0;
  return value === 1 ? '1 member' : `${value} members`;
}
