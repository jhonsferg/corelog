package jira

import (
	"testing"

	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

func TestMapStatus(t *testing.T) {
	cases := []struct {
		name, category string
		want           external.StatusCategory
		known          bool
	}{
		{"Whatever", "Done", external.CategoryDone, true},
		{"Whatever", " In Progress ", external.CategoryInProgress, true},
		{"Whatever", "To Do", external.CategoryTodo, true},
		{"Whatever", "Listo", external.CategoryDone, true},
		{"Whatever", "En curso", external.CategoryInProgress, true},
		{"Whatever", "Por hacer", external.CategoryTodo, true},
		{"Done", "No Category", external.CategoryDone, true},
		{"Reopened", "", external.CategoryTodo, true},
		{"Unresolved", "", external.CategoryTodo, true},
		{"Backlog", "", external.CategoryTodo, true},
		{"Cancelled", "", external.CategoryDone, true},
		{"Resuelto", "", external.CategoryDone, true},
		{"In Review", "", external.CategoryInProgress, true},
		{"En progreso", "", external.CategoryInProgress, true},
		{"Testing", "", external.CategoryInProgress, true},
		{"Ready for release", "", external.CategoryTodo, false},
		{"Blocked", "", external.CategoryTodo, false},
	}
	for _, c := range cases {
		got, known := mapStatus(c.name, c.category)
		if got != c.want || known != c.known {
			t.Errorf("mapStatus(%q, %q) = %q, %v; want %q, %v", c.name, c.category, got, known, c.want, c.known)
		}
	}
}
