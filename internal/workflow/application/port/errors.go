package port

import "github.com/jhonsferg/corelog/internal/platform/apperror"

// Typed errors of the workflow module. Messages are Spanish because they reach the user.
var (
	ErrWorkflowNotFound  = apperror.WithCode(apperror.KindNotFound, "workflow.not_found", "the project has no workflow")
	ErrVersionConflict   = apperror.WithCode(apperror.KindConflict, "workflow.version_conflict", "the workflow changed; reload it and try again")
	ErrStatusNameTaken   = apperror.WithCode(apperror.KindConflict, "workflow.status_name_taken", "a status with that name already exists")
	ErrStatusInUse       = apperror.WithCode(apperror.KindConflict, "workflow.status_in_use", "the status is in use by issues or workflows")
	ErrStatusNotFound    = apperror.WithCode(apperror.KindNotFound, "workflow.status_not_found", "the status does not exist")
	ErrStatusNameInvalid = apperror.WithCode(apperror.KindValidation, "workflow.status_name_invalid", "the status name is required and allows up to 60 characters")
	ErrStatusCategory    = apperror.WithCode(apperror.KindValidation, "workflow.invalid_category", "the status category is not valid")
)
