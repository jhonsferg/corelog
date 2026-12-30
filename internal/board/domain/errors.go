package domain

import "github.com/jhonsferg/corelog/internal/platform/apperror"

var ErrInvalidBoard = apperror.WithCode(apperror.KindValidation, "board.invalid", "invalid board")
var ErrBoardNotFound = apperror.WithCode(apperror.KindNotFound, "board.not_found", "board not found")

var ErrColumnNotFound = apperror.WithCode(apperror.KindNotFound, "board.column_not_found", "column not found")
var ErrCardNotFound = apperror.WithCode(apperror.KindNotFound, "board.card_not_found", "card not found")
var ErrWIPLimitExceeded = apperror.WithCode(apperror.KindConflict, "board.wip_limit_reached", "wip limit exceeded")
var ErrInvalidWIPLimit = apperror.WithCode(apperror.KindValidation, "board.invalid_wip_limit", "invalid wip limit")

var ErrBoardNameTaken = apperror.WithCode(apperror.KindConflict, "board.name_taken", "a board with that name already exists in the project")
var ErrTooManyBoards = apperror.WithCode(apperror.KindConflict, "board.too_many", "the project reached the maximum number of boards")
var ErrDefaultBoardNotDeletable = apperror.WithCode(apperror.KindConflict, "board.default_not_deletable", "the main board of the project cannot be deleted")
var ErrInvalidQuery = apperror.WithCode(apperror.KindValidation, "board.invalid_query", "the filter query is not valid")
var ErrInvalidSettings = apperror.WithCode(apperror.KindValidation, "board.invalid_settings", "the board configuration is not valid")
var ErrInvalidColumns = apperror.WithCode(apperror.KindValidation, "board.invalid_columns", "the board columns are not valid")
var ErrInvalidMove = apperror.WithCode(apperror.KindValidation, "board.invalid_move", "the card move is not valid")
var ErrRankConflict = apperror.WithCode(apperror.KindConflict, "board.rank_conflict", "the card position could not be computed, reload the board")

// NewAmbiguousTransition is returned when several transitions lead from the card status into the target
// column. Its details list the candidates: field is the transition id and message its name.
func NewAmbiguousTransition(candidates ...apperror.FieldError) error {
	return apperror.WithCode(apperror.KindConflict, "board.ambiguous_transition", "several transitions lead to that column, choose one").WithDetails(candidates...)
}

// NewRequiredFieldMissing is returned when the transition into the target column needs input. The first detail
// has field "transition_id" and the transition id as message; the next ones have field "fields.<name>" (or
// "comment", "resolution", "assignee") and a Spanish message. The client opens the transition dialog.
func NewRequiredFieldMissing(transitionID string, fields ...apperror.FieldError) error {
	details := append([]apperror.FieldError{{Field: "transition_id", Message: transitionID}}, fields...)
	return apperror.WithCode(apperror.KindValidation, "issue.required_field_missing", "the transition needs more data").WithDetails(details...)
}
