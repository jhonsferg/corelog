package jira

import (
	"fmt"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
)

// warnings collects what the parser skipped. It keeps at most domain.MaxErrorReports messages so that a hostile file
// cannot grow the report without bound; the messages left out are counted and reported as one final line.
type warnings struct {
	list    []string
	omitted int
}

func (w *warnings) addf(format string, args ...any) {
	if len(w.list) >= domain.MaxErrorReports {
		w.omitted++
		return
	}
	w.list = append(w.list, fmt.Sprintf(format, args...))
}

// messages returns the collected warnings, ending with a count of the omitted ones when there are any.
func (w *warnings) messages() []string {
	if w.omitted > 0 {
		return append(w.list, fmt.Sprintf("%d more warnings omitted", w.omitted))
	}
	return w.list
}
