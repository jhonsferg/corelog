package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/platform/apperror"
)

// Table is the content a template is filled with: an optional title, the column headers and the rows.
// Every cell is text; callers format numbers and dates themselves.
type Table struct {
	Title   string
	Columns []string
	Rows    [][]string
}

// Validate checks the table against the limits. All invalid fields are reported together.
func (t Table) Validate(l Limits) error {
	var problems []apperror.FieldError
	add := func(field, message string) {
		problems = append(problems, apperror.FieldError{Field: field, Message: message})
	}

	if utf8.RuneCountInString(t.Title) > l.MaxCellRunes {
		add("title", fmt.Sprintf("no puede tener más de %d caracteres", l.MaxCellRunes))
	}

	switch {
	case len(t.Columns) == 0:
		add("columns", "debe tener al menos una columna")
	case len(t.Columns) > l.MaxColumns:
		add("columns", fmt.Sprintf("no puede tener más de %d columnas", l.MaxColumns))
	}
	for i, c := range t.Columns {
		field := fmt.Sprintf("columns[%d]", i)
		switch {
		case strings.TrimSpace(c) == "":
			add(field, "es obligatorio")
		case utf8.RuneCountInString(c) > l.MaxCellRunes:
			add(field, fmt.Sprintf("no puede tener más de %d caracteres", l.MaxCellRunes))
		}
	}

	if len(t.Rows) > l.MaxRows {
		add("rows", fmt.Sprintf("no puede tener más de %d filas", l.MaxRows))
	}
	for i, row := range t.Rows {
		if len(row) != len(t.Columns) {
			add(fmt.Sprintf("rows[%d]", i), fmt.Sprintf("debe tener %d celdas, una por columna", len(t.Columns)))
			continue
		}
		for j, cell := range row {
			if utf8.RuneCountInString(cell) > l.MaxCellRunes {
				add(fmt.Sprintf("rows[%d][%d]", i, j), fmt.Sprintf("no puede tener más de %d caracteres", l.MaxCellRunes))
			}
		}
	}

	if len(problems) == 0 {
		return nil
	}
	return apperror.WithCode(apperror.KindValidation, "document.validation", "Revisa los datos enviados").
		WithDetails(problems...)
}
