import { OrgRole } from '../models/organization.model';
import { asApiError } from './api-error';

export const ROLE_LABELS: Readonly<Record<OrgRole, string>> = {
  owner: 'Owner',
  admin: 'Administrator',
  member: 'Member',
  guest: 'Guest',
};

/** Role choices for invitations. Owners are granted by transfer, not by invitation. */
export const INVITABLE_ROLE_OPTIONS: readonly {
  readonly value: OrgRole;
  readonly label: string;
}[] = (['admin', 'member', 'guest'] as const).map((role) => ({
  value: role,
  label: ROLE_LABELS[role],
}));

export const ROLE_DESCRIPTIONS: Readonly<Record<OrgRole, string>> = {
  owner: 'Full control of the organization.',
  admin: 'Manages members, invitations and settings.',
  member: 'Works on the projects and teams they are assigned to.',
  guest: 'Limited access to what is shared with them.',
};

/** Spanish message for an invitation-acceptance failure, keyed by the API code. */
export function invitationErrorMessage(error: unknown, invitedEmail?: string): string {
  const apiError = asApiError(error);
  switch (apiError.code) {
    case 'org.email_mismatch':
      return invitedEmail
        ? `This invitation is for ${invitedEmail}. Sign in with that account to accept it.`
        : 'This invitation is for another account. Sign in with the invited account.';
    case 'org.invitation_used':
      return 'This invitation has already been used.';
    case 'org.invitation_revoked':
      return 'This invitation was revoked. Ask an administrator to send you a new one.';
    case 'org.invitation_expired':
      return 'The invitation has expired. Ask an administrator for a new link.';
    case 'org.already_member':
      return 'You are already a member of this organization.';
    case 'org.invitation_not_found':
      return 'This link is not valid.';
    default:
      return apiError.code === 'unknown'
        ? 'The operation could not be completed. Try again.'
        : apiError.message;
  }
}

/** Spanish message for an organization create or slug failure. Field errors are mapped separately. */
export function orgCreateErrorMessage(error: unknown): string {
  const apiError = asApiError(error);
  switch (apiError.code) {
    case 'org.limit_reached':
      return 'You reached the maximum of organizations you can create (5).';
    case 'org.slug_taken':
      return 'That identifier is already in use. Choose another one.';
    case 'org.slug_reserved':
      return 'That identifier is reserved. Choose another one.';
    default:
      return apiError.code === 'unknown'
        ? 'The organization could not be created. Try again.'
        : apiError.message;
  }
}
