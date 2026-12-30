import { ApiError } from '@corelog/core';
import { describe, expect, it } from 'vitest';

import { memberCountText, memberErrorMessage, messageOf } from './team-messages';

function apiError(code: string, message = 'server text'): ApiError {
  return { status: 400, code, message, details: [] };
}

describe('team messages', () => {
  it('uses the API message when present and the fallback otherwise', () => {
    expect(messageOf(apiError('x', 'Detail'), 'Fallback')).toBe('Detail');
    expect(messageOf(new Error('boom'), 'Fallback')).toBe('Fallback');
    expect(messageOf(apiError('x', ''), 'Fallback')).toBe('Fallback');
  });

  it('maps membership error codes to copy', () => {
    expect(memberErrorMessage(apiError('team.member_exists'), 'f')).toBe(
      'That person is already a member of the team.',
    );
    expect(memberErrorMessage(apiError('team.user_not_in_org'), 'f')).toBe(
      'That person does not belong to the organization.',
    );
    expect(memberErrorMessage(apiError('team.forbidden'), 'f')).toBe(
      'You do not have permission to manage the members of this team.',
    );
    expect(memberErrorMessage(apiError('team.other', 'Other'), 'f')).toBe('Other');
  });

  it('pluralizes the member count', () => {
    expect(memberCountText(1)).toBe('1 member');
    expect(memberCountText(4)).toBe('4 members');
    expect(memberCountText(undefined)).toBe('0 members');
  });
});
