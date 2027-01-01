import { isApiError, Language } from '@corelog/core';

import { TeamCommonTexts } from './team-common.messages';

/** Message of a failed call: the API message when there is one, otherwise the fallback. */
export function messageOf(error: unknown, fallback: string): string {
  return isApiError(error) && error.message ? error.message : fallback;
}

/** Message for a failed membership change, mapped from the stable error code. */
export function memberErrorMessage(
  error: unknown,
  fallback: string,
  texts: TeamCommonTexts,
): string {
  const code = isApiError(error) ? error.code : null;
  if (code === 'team.member_exists') return texts.memberExists;
  if (code === 'team.user_not_in_org') return texts.userNotInOrg;
  if (code === 'team.forbidden') return texts.memberForbidden;
  return messageOf(error, fallback);
}

/** Long date of the team creation in the interface language, for example "1 de noviembre de 2026". */
export function formatTeamDate(iso: string, language: Language): string {
  return new Date(iso).toLocaleDateString(language, {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  });
}

/** Member count text; a team without a count from the API shows zero members. */
export function memberCountText(count: number | undefined, texts: TeamCommonTexts): string {
  return texts.memberCount(count ?? 0);
}
