package domain

import (
	"strings"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/internal/platform/apperror"
)

const (
	minQueryRunes = 2
	maxQueryRunes = 100
	// DefaultLimit and MaxLimit bound how many results each type returns.
	DefaultLimit = 10
	MaxLimit     = 25
)

var (
	ErrQueryTooShort = apperror.WithCode(apperror.KindValidation, "search.query_too_short", "the search needs at least 2 characters")
	ErrQueryTooLong  = apperror.WithCode(apperror.KindValidation, "search.query_too_long", "the search is at most 100 characters")
)

// Kind is the result type: project or issue.
type Kind string

const (
	KindProject Kind = "project"
	KindIssue   Kind = "issue"
)

// Hit is a search result with what is needed to link to it.
type Hit struct {
	Kind     Kind
	ID       string
	Title    string
	Subtitle string
	Link     string
}

// NormalizeQuery trims the query and validates its length in characters (not bytes).
func NormalizeQuery(raw string) (string, error) {
	query := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(query)
	if length < minQueryRunes {
		return "", ErrQueryTooShort
	}
	if length > maxQueryRunes {
		return "", ErrQueryTooLong
	}
	return query, nil
}

// ClampLimit returns a limit between 1 and MaxLimit, or the default value if not given.
func ClampLimit(limit int) int {
	if limit <= 0 {
		return DefaultLimit
	}
	if limit > MaxLimit {
		return MaxLimit
	}
	return limit
}
