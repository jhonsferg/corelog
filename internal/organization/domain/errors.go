package domain

import "github.com/jhonsferg/corelog/internal/platform/apperror"

// Typed errors of the organization hexagon. Codes live in the org.* namespace.
// Shared values must not be mutated; use apperror.WithCode to build variants.
var (
	// ErrNotFound is returned for organizations that do not exist, are deleted, or are not visible to the actor.
	ErrNotFound = apperror.WithCode(apperror.KindNotFound, "org.not_found", "Organization not found")
	// ErrMemberNotFound is returned when the user is not a member of the organization.
	ErrMemberNotFound = apperror.WithCode(apperror.KindNotFound, "org.member_not_found", "The member does not exist in the organization")
	// ErrMemberExists is returned when adding a user who is already a member.
	ErrMemberExists = apperror.WithCode(apperror.KindConflict, "org.member_exists", "The user is already a member of the organization")
	// ErrSlugTaken is returned when another organization already uses the slug (deleted ones included).
	ErrSlugTaken = apperror.WithCode(apperror.KindConflict, "org.slug_taken", "The identifier is already in use")
	// ErrSlugInvalid is returned when the slug does not match the slug pattern.
	ErrSlugInvalid = apperror.WithCode(apperror.KindValidation, "org.slug_invalid", "The identifier must be between 3 and 40 characters: lowercase letters, numbers and hyphens, without a hyphen at the start or end")
	// ErrSlugReserved is returned for slugs reserved by the platform.
	ErrSlugReserved = apperror.WithCode(apperror.KindValidation, "org.slug_reserved", "This identifier is reserved")
	// ErrLastOwner is returned when an operation would leave the organization without owners.
	ErrLastOwner = apperror.WithCode(apperror.KindConflict, "org.last_owner", "The organization must have at least one owner")
	// ErrForbidden is returned when the actor can see the organization but may not perform the action.
	ErrForbidden = apperror.WithCode(apperror.KindForbidden, "org.forbidden", "You do not have permission to perform this action")
	// ErrNameRequired is returned when the organization name is empty after trimming.
	ErrNameRequired = apperror.WithCode(apperror.KindValidation, "org.name_required", "The organization name is required")
	// ErrSettingsInvalid is the code and message used by Settings.Validate; the returned error carries field details.
	ErrSettingsInvalid = apperror.WithCode(apperror.KindValidation, "org.settings_invalid", "The organization settings are not valid")
	// ErrConfirmationMismatch is returned when the typed slug does not match the organization slug.
	ErrConfirmationMismatch = apperror.WithCode(apperror.KindValidation, "org.confirmation_mismatch", "The typed identifier does not match the organization's")
	// ErrRoleInvalid is returned for unknown organization roles.
	ErrRoleInvalid = apperror.WithCode(apperror.KindValidation, "org.role_invalid", "The given role is not valid")
	// ErrLimitReached is returned when the actor already owns MaxOwnedOrganizations organizations.
	ErrLimitReached = apperror.WithCode(apperror.KindConflict, "org.limit_reached", "You have reached the maximum of 5 organizations of your own")
	// ErrTransferSelf is returned when ownership is transferred to the actor.
	ErrTransferSelf = apperror.WithCode(apperror.KindValidation, "org.transfer_self", "You cannot transfer ownership to yourself")

	// ErrInvitationNotFound is returned for unknown tokens and unknown invitation IDs. It is the same
	// for every unknown token, so lookups never reveal whether an email has an account.
	ErrInvitationNotFound = apperror.WithCode(apperror.KindNotFound, "org.invitation_not_found", "The invitation does not exist")
	// ErrInvitationExpired is returned when an invitation is past its expiry.
	ErrInvitationExpired = apperror.WithCode(apperror.KindConflict, "org.invitation_expired", "The invitation has expired")
	// ErrInvitationRevoked is returned when an invitation was revoked by an administrator.
	ErrInvitationRevoked = apperror.WithCode(apperror.KindConflict, "org.invitation_revoked", "The invitation was revoked")
	// ErrInvitationUsed is returned when an invitation was already accepted.
	ErrInvitationUsed = apperror.WithCode(apperror.KindConflict, "org.invitation_used", "The invitation was already used")
	// ErrInvitationExists is returned when a pending invitation already exists for the email.
	ErrInvitationExists = apperror.WithCode(apperror.KindConflict, "org.invitation_exists", "There is already a pending invitation for this email")
	// ErrAlreadyMember is returned when inviting or accepting for a user who already belongs to the organization.
	ErrAlreadyMember = apperror.WithCode(apperror.KindConflict, "org.already_member", "The user is already a member of the organization")
	// ErrEmailMismatch is returned when the signed-in account email differs from the invited email.
	ErrEmailMismatch = apperror.WithCode(apperror.KindForbidden, "org.email_mismatch", "The invitation does not match your email address")
	// ErrSelfRoleChange is returned when an actor tries to change its own role.
	ErrSelfRoleChange = apperror.WithCode(apperror.KindValidation, "org.self_role_change", "You cannot change your own role")
	// ErrCannotRemoveOwner is returned when a non-owner tries to remove an owner.
	ErrCannotRemoveOwner = apperror.WithCode(apperror.KindForbidden, "org.cannot_remove_owner", "Only an owner can remove another owner")
	// ErrInvitationEmailInvalid is returned when an invitation email is malformed or too long.
	ErrInvitationEmailInvalid = apperror.WithCode(apperror.KindValidation, "org.invitation_email_invalid", "The invitation email address is not valid")
	// ErrInvitationBatchInvalid is returned when a batch of invitations is empty or exceeds the batch limit.
	ErrInvitationBatchInvalid = apperror.WithCode(apperror.KindValidation, "org.invitation_batch_invalid", "You must give between 1 and 50 invitations")
)
