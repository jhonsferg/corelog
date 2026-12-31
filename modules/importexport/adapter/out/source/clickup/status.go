package clickup

import (
	"strings"

	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// doneWords and progressWords are matched inside a lowercased status name. ClickUp status names are free text
// defined by each space, so the category is inferred from the name.
var (
	doneWords     = []string{"complete", "done", "closed", "cancel", "archiv", "resolved", "finished"}
	progressWords = []string{"progress", "review", "doing", "develop", "testing", "active"}
)

// categorize maps a ClickUp status name to a neutral category. Done words win over progress words; any other
// name is a to-do state.
func categorize(name string) external.StatusCategory {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, w := range doneWords {
		if strings.Contains(n, w) {
			return external.CategoryDone
		}
	}
	for _, w := range progressWords {
		if strings.Contains(n, w) {
			return external.CategoryInProgress
		}
	}
	return external.CategoryTodo
}

// categoryRank orders statuses as a workflow: to do, in progress, done.
func categoryRank(c external.StatusCategory) int {
	switch c {
	case external.CategoryInProgress:
		return 1
	case external.CategoryDone:
		return 2
	default:
		return 0
	}
}
