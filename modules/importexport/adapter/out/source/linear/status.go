package linear

import (
	"sort"
	"strings"

	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// stateCategories maps the lowercased names of workflow states to a category. The CSV export carries state names
// only, not the state types of the Linear API, so the names of the default workflow and their common Spanish
// equivalents are listed. Closed states (canceled, duplicate) count as done because they leave the active work.
var stateCategories = map[string]external.StatusCategory{
	"triage":      external.CategoryTodo,
	"backlog":     external.CategoryTodo,
	"todo":        external.CategoryTodo,
	"to do":       external.CategoryTodo,
	"unstarted":   external.CategoryTodo,
	"pendiente":   external.CategoryTodo,
	"por hacer":   external.CategoryTodo,
	"in progress": external.CategoryInProgress,
	"started":     external.CategoryInProgress,
	"in review":   external.CategoryInProgress,
	"en progreso": external.CategoryInProgress,
	"en curso":    external.CategoryInProgress,
	"done":        external.CategoryDone,
	"completed":   external.CategoryDone,
	"hecho":       external.CategoryDone,
	"completado":  external.CategoryDone,
	"canceled":    external.CategoryDone,
	"cancelled":   external.CategoryDone,
	"cancelado":   external.CategoryDone,
	"duplicate":   external.CategoryDone,
}

// categoryRank orders the categories along the workflow.
var categoryRank = map[external.StatusCategory]int{
	external.CategoryTodo:       0,
	external.CategoryInProgress: 1,
	external.CategoryDone:       2,
}

// categoryOf returns the category of a state name. An unknown name counts as todo and known is false.
func categoryOf(name string) (category external.StatusCategory, known bool) {
	category, known = stateCategories[strings.ToLower(strings.TrimSpace(name))]
	if !known {
		category = external.CategoryTodo
	}
	return category, known
}

// orderStatuses sorts the statuses by category along the workflow. Inside one category the first-seen order is kept.
func orderStatuses(statuses []external.Status) []external.Status {
	sort.SliceStable(statuses, func(i, j int) bool {
		return categoryRank[statuses[i].Category] < categoryRank[statuses[j].Category]
	})
	return statuses
}
