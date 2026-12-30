import { HttpErrorResponse } from '@angular/common/http';

import { ApiError } from '../models/api-error.model';
import { invitationErrorMessage, orgCreateErrorMessage, ROLE_LABELS } from './org-copy';

function apiError(code: string, message = 'Server message.'): ApiError {
  return { status: 409, code, message, details: [] };
}

describe('org copy', () => {
  it('labels every role in Spanish', () => {
    expect(ROLE_LABELS).toEqual({
      owner: 'Owner',
      admin: 'Administrator',
      member: 'Member',
      guest: 'Guest',
    });
  });

  it('maps invitation failures by code and names the invited email when known', () => {
    expect(invitationErrorMessage(apiError('org.email_mismatch'), 'ana@acme.test')).toBe(
      'This invitation is for ana@acme.test. Sign in with that account to accept it.',
    );
    expect(invitationErrorMessage(apiError('org.email_mismatch'))).toMatch(/another account/);
    expect(invitationErrorMessage(apiError('org.invitation_used'))).toBe(
      'This invitation has already been used.',
    );
    expect(invitationErrorMessage(apiError('org.invitation_expired'))).toMatch(/expired/);
    expect(invitationErrorMessage(apiError('org.invitation_not_found'))).toBe(
      'This link is not valid.',
    );
  });

  it('keeps the server message for unknown invitation codes and uses a generic one for non-API errors', () => {
    expect(invitationErrorMessage(apiError('org.other', 'Another reason.'))).toBe(
      'Another reason.',
    );
    expect(invitationErrorMessage(new Error('boom'))).toBe(
      'The operation could not be completed. Try again.',
    );
  });

  it('maps organization create failures by code', () => {
    expect(orgCreateErrorMessage(apiError('org.limit_reached'))).toMatch(/\(5\)/);
    expect(orgCreateErrorMessage(apiError('org.slug_taken'))).toBe(
      'That identifier is already in use. Choose another one.',
    );
    expect(orgCreateErrorMessage(apiError('org.slug_reserved'))).toMatch(/reserved/);
    expect(orgCreateErrorMessage(new HttpErrorResponse({ status: 0 }))).toBe(
      'Could not connect to the server. Check your connection and try again.',
    );
  });
});
