package domain

import "github.com/jhonsferg/corelog/internal/platform/apperror"

// Stable error codes of the report module.
var (
	ErrKindUnknown     = apperror.WithCode(apperror.KindNotFound, "report.kind_unknown", "The report does not exist")
	ErrRangeInvalid    = apperror.WithCode(apperror.KindValidation, "report.range_invalid", "The date range is not valid: use from and to in YYYY-MM-DD format with from not after to")
	ErrRangeTooLarge   = apperror.WithCode(apperror.KindValidation, "report.range_too_large", "The date range cannot exceed 366 days")
	ErrParamInvalid    = apperror.WithCode(apperror.KindValidation, "report.param_invalid", "A report parameter is not valid")
	ErrSprintNotFound  = apperror.WithCode(apperror.KindNotFound, "report.sprint_not_found", "The sprint does not exist in the project")
	ErrVersionRequired = apperror.WithCode(apperror.KindValidation, "report.version_required", "Give the version with the version parameter")
	ErrVersionNotFound = apperror.WithCode(apperror.KindNotFound, "report.version_not_found", "The version does not exist in the project")
	ErrFilterInvalid   = apperror.WithCode(apperror.KindValidation, "report.filter_invalid", "The filter is not valid")
	ErrFilterTooBroad  = apperror.WithCode(apperror.KindValidation, "report.filter_too_broad", "The filter returns too many issues; narrow it down")
	ErrTooManyRows     = apperror.WithCode(apperror.KindValidation, "report.too_many_issues", "The report covers too many issues; narrow the range or add a filter")
)
