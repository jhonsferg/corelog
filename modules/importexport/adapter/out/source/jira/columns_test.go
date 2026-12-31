package jira

import (
	"strings"
	"testing"
)

func TestColumnHelpers(t *testing.T) {
	header := []string{" Summary ", "labels", "Labels", "Other"}
	if got := columnsNamed(header, "Summary"); len(got) != 1 || got[0] != 0 {
		t.Errorf("Summary columns %v", got)
	}
	labels := columnsNamed(header, "Labels")
	if len(labels) != 2 || labels[0] != 1 || labels[1] != 2 {
		t.Fatalf("Labels columns %v", labels)
	}
	if got := columnsNamed(header, "Missing"); got != nil {
		t.Errorf("missing header gave %v", got)
	}

	rec := []string{"x", "  bug\x07 ", "", "urgent"}
	if got := firstAt(rec, labels); got != "bug" {
		t.Errorf("firstAt = %q", got)
	}
	if got := strings.Join(valuesAt(rec, []int{1, 2, 3, 9}), ","); got != "bug,urgent" {
		t.Errorf("valuesAt = %q", got)
	}
	if got := firstAt(rec, []int{2, 9}); got != "" {
		t.Errorf("firstAt on empty cells = %q", got)
	}
	if got := strings.Join(dedupe([]string{"a", "b", "a", "c", "b"}), ","); got != "a,b,c" {
		t.Errorf("dedupe = %q", got)
	}
}
