package domain

import "github.com/jhonsferg/corelog/internal/platform/apperror"

var (
	ErrOrganizationRequired = apperror.WithCode(apperror.KindValidation, "team.organization_required", "organization_id is required")
	ErrOrganizationNotFound = apperror.WithCode(apperror.KindNotFound, "team.organization_not_found", "organization not found")
	ErrMemberIDInvalid      = apperror.WithCode(apperror.KindValidation, "team.member_id_invalid", "member_id must be a valid UUID")
	ErrInvalidName          = apperror.WithCode(apperror.KindValidation, "team.name_required", "the name is required and must be between 1 and 120 characters")
	ErrInvalidDescription   = apperror.WithCode(apperror.KindValidation, "team.description_too_long", "the description cannot exceed 500 characters")
	ErrInvalidAvatarColor   = apperror.WithCode(apperror.KindValidation, "team.avatar_color_invalid", "the color must use the format #RRGGBB")
	ErrInvalidRole          = apperror.WithCode(apperror.KindValidation, "team.role_invalid", "the team role must be maintainer or member")
	ErrUserNotInOrg         = apperror.WithCode(apperror.KindValidation, "team.user_not_in_org", "the user does not belong to the organization")
	ErrTeamNotFound         = apperror.WithCode(apperror.KindNotFound, "team.not_found", "team not found")
	ErrTeamNameTaken        = apperror.WithCode(apperror.KindConflict, "team.name_taken", "a team with this name already exists")
	ErrMemberNotFound       = apperror.WithCode(apperror.KindNotFound, "team.member_not_found", "team member not found")
	ErrMemberExists         = apperror.WithCode(apperror.KindConflict, "team.member_exists", "the user is already a member of this team")
	ErrForbidden            = apperror.WithCode(apperror.KindForbidden, "team.forbidden", "you do not have permission to perform this action on the team")
	ErrCreationNotAllowed   = apperror.WithCode(apperror.KindForbidden, "team.creation_not_allowed", "you do not have permission to create teams in this organization")
)
