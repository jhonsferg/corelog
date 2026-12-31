package clickup

import (
	"testing"

	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

func TestCategorize(t *testing.T) {
	cases := []struct {
		name string
		want external.StatusCategory
	}{
		{"to do", external.CategoryTodo},
		{"Open", external.CategoryTodo},
		{"waiting on client", external.CategoryTodo},
		{"", external.CategoryTodo},
		{"in progress", external.CategoryInProgress},
		{"  In Review ", external.CategoryInProgress},
		{"doing", external.CategoryInProgress},
		{"complete", external.CategoryDone},
		{"Closed", external.CategoryDone},
		{"Cancelled", external.CategoryDone},
		{"in progress - done soon", external.CategoryDone},
	}
	for _, c := range cases {
		if got := categorize(c.name); got != c.want {
			t.Errorf("categorize(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCategoryRankOrdersWorkflow(t *testing.T) {
	if !(categoryRank(external.CategoryTodo) < categoryRank(external.CategoryInProgress) &&
		categoryRank(external.CategoryInProgress) < categoryRank(external.CategoryDone)) {
		t.Fatal("categories must rank todo < in_progress < done")
	}
	if categoryRank("unknown") != categoryRank(external.CategoryTodo) {
		t.Fatal("unknown categories must rank as to do")
	}
}
