import { ApiError, isApiError } from '@corelog/core';

const MESSAGES: Readonly<Record<string, string>> = {
  'org.last_owner':
    'You are the last owner of the organization. Transfer ownership to another member before continuing.',
  'org.forbidden': 'You do not have permission to perform this action.',
  'org.self_role_change': 'You cannot change your own role.',
  'org.cannot_remove_owner': 'Only an owner can remove another owner.',
  'org.member_not_found': 'That person is no longer a member of the organization.',
  'org.role_invalid': 'The chosen role is not valid.',
  'org.transfer_self': 'You cannot transfer ownership to yourself.',
  'org.confirmation_mismatch': 'The typed text does not match the organization identifier.',
  'org.already_member': 'That person is already a member of the organization.',
  'org.invitation_exists': 'There is already a pending invitation for that email.',
  'org.invitation_not_found': 'The invitation no longer exists.',
  'org.invitation_used': 'The invitation was already accepted.',
  'org.invitation_revoked': 'The invitation was already revoked.',
  'org.logo_too_large': 'The image is larger than the 2 MB maximum.',
  'org.logo_invalid': 'The file is not a valid PNG, JPEG or WebP image.',
};

/** Spanish message for an organization admin failure, keyed by the API code. Falls back to the server text. */
export function adminErrorMessage(error: unknown, fallback: string): string {
  if (!isApiError(error)) return fallback;
  const known = MESSAGES[error.code];
  if (known) return known;
  return error.message || fallback;
}

/** True when the failure is the last-owner protection, so pages can explain it inline. */
export function isLastOwnerError(error: unknown): boolean {
  return isApiError(error) && (error as ApiError).code === 'org.last_owner';
}
