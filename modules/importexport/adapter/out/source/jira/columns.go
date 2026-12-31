package jira

import (
	"strings"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
)

// columnsNamed returns the positions of every column whose header is name, ignoring case and surrounding spaces.
// Jira repeats the header of multi-value fields such as Labels, Comment and Attachment.
func columnsNamed(header []string, name string) []int {
	var out []int
	for i, h := range header {
		if strings.EqualFold(strings.TrimSpace(h), name) {
			out = append(out, i)
		}
	}
	return out
}

// clean removes control characters and surrounding spaces from a cell.
func clean(s string) string {
	return strings.TrimSpace(domain.Sanitize(s))
}

// firstAt returns the first non-empty cell found at the given columns, or "" when there is none.
func firstAt(rec []string, idx []int) string {
	for _, i := range idx {
		if i < len(rec) {
			if v := clean(rec[i]); v != "" {
				return v
			}
		}
	}
	return ""
}

// valuesAt returns the non-empty cells found at the given columns, in column order.
func valuesAt(rec []string, idx []int) []string {
	var out []string
	for _, i := range idx {
		if i < len(rec) {
			if v := clean(rec[i]); v != "" {
				out = append(out, v)
			}
		}
	}
	return out
}

// dedupe drops repeated values and keeps the first occurrence of each.
func dedupe(values []string) []string {
	seen := make(map[string]bool, len(values))
	var out []string
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
