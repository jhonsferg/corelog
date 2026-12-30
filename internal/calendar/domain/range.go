package domain

import (
	"time"

	"github.com/jhonsferg/corelog/internal/platform/apperror"
)

// MaxRangeDays limits the calendar query so that one request does not read the whole history.
const MaxRangeDays = 366

var (
	ErrInvalidRange = apperror.WithCode(apperror.KindValidation, "calendar.invalid_range", "invalid calendar range: from must not be after to, and the range is at most one year")
)

// ValidateRange checks that the range is consistent and does not exceed the maximum.
func ValidateRange(from, to time.Time) error {
	if from.After(to) {
		return ErrInvalidRange
	}
	if to.Sub(from).Hours()/24 > MaxRangeDays {
		return ErrInvalidRange
	}
	return nil
}
