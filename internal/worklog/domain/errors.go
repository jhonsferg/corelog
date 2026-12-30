package domain

import "github.com/jhonsferg/corelog/internal/platform/apperror"

// Stable error codes of the worklog and estimate endpoints.
const (
	CodeWorklogNotFound  = "worklog.not_found"
	CodeIssueNotFound    = "issue.not_found"
	CodeRangeInvalid     = "worklog.range_invalid"
	CodeGroupByInvalid   = "worklog.group_by_invalid"
	CodeModeInvalid      = "worklog.remaining_mode_invalid"
	CodeDurationRequired = "worklog.duration_required"
)

// Errors returned by the worklog use cases. Messages are shown to people, so they are Spanish.
var (
	ErrWorklogNotFound  = apperror.WithCode(apperror.KindNotFound, CodeWorklogNotFound, "The time entry does not exist")
	ErrIssueNotFound    = apperror.WithCode(apperror.KindNotFound, CodeIssueNotFound, "The issue does not exist")
	ErrRangeInvalid     = apperror.WithCode(apperror.KindValidation, CodeRangeInvalid, "The date range is not valid. Use YYYY-MM-DD and at most 366 days")
	ErrGroupByInvalid   = apperror.WithCode(apperror.KindValidation, CodeGroupByInvalid, "group_by must be user, issue or day")
	ErrDurationRequired = apperror.WithCode(apperror.KindValidation, CodeDurationRequired, "Give the time as text (time_spent) or in seconds (time_spent_seconds), not both")
)
