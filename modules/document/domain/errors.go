// Package domain holds the document model: templates, tables and the limits that bound them. It has no
// framework code and no storage.
package domain

import "github.com/jhonsferg/corelog/platform/apperror"

// Invalid returns a validation error that names one invalid field, with a Spanish message for callers.
func Invalid(field, message string) error {
	return apperror.WithCode(apperror.KindValidation, "document.validation", "Revisa los datos enviados").
		WithDetails(apperror.FieldError{Field: field, Message: message})
}
