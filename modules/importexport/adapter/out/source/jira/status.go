package jira

import (
	"strings"

	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// Keywords that guess a status category from the status name when the export has no usable category. Matching is
// case-insensitive and by substring. The to-do words are checked first so that "Reopened" and "Unresolved" are not
// read as done.
var (
	todoWords     = []string{"open", "backlog", "to do", "to-do", "todo", "new", "pending", "pendiente", "nuevo", "abierto", "por hacer", "triage", "unresolved"}
	doneWords     = []string{"done", "closed", "resolved", "cancel", "complet", "finish", "released", "cerrad", "resuelt", "finaliz", "hecho", "listo"}
	progressWords = []string{"progres", "review", "revis", "test", "qa", "doing", "en curso", "desarrollo", "develop", "working", "in dev"}
)

// categoryFromJira reads the "Status Category" values Jira exports, in English and Spanish.
func categoryFromJira(category string) (external.StatusCategory, bool) {
	switch normalize(category) {
	case "to do", "por hacer":
		return external.CategoryTodo, true
	case "in progress", "en curso":
		return external.CategoryInProgress, true
	case "done", "listo", "hecho", "finalizado":
		return external.CategoryDone, true
	}
	return "", false
}

// categoryFromName guesses the category from the status name.
func categoryFromName(name string) (external.StatusCategory, bool) {
	n := normalize(name)
	switch {
	case containsAny(n, todoWords):
		return external.CategoryTodo, true
	case containsAny(n, doneWords):
		return external.CategoryDone, true
	case containsAny(n, progressWords):
		return external.CategoryInProgress, true
	}
	return "", false
}

// mapStatus returns the neutral category of a status: the export's own category first, then the name heuristics.
// The bool is false when neither says anything; the caller then treats the status as to do and reports it.
func mapStatus(name, category string) (external.StatusCategory, bool) {
	if c, ok := categoryFromJira(category); ok {
		return c, true
	}
	if c, ok := categoryFromName(name); ok {
		return c, true
	}
	return external.CategoryTodo, false
}

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func containsAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}
