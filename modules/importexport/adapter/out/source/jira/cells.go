package jira

import (
	"strings"

	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// parseComment reads a Comment cell: "date;author;body". The body may contain semicolons. A cell without the date and
// the author keeps its text as the body. The string is a note about what could not be read, empty when all was read.
func parseComment(cell string) (external.Comment, string) {
	parts := strings.SplitN(cell, ";", 3)
	if len(parts) < 3 {
		return external.Comment{Body: strings.TrimSpace(cell)}, "comment without date and author kept as plain text"
	}
	c := external.Comment{AuthorRef: strings.TrimSpace(parts[1]), Body: strings.TrimSpace(parts[2])}
	if t, ok := parseDateTime(parts[0]); ok {
		c.Created = &t
		return c, ""
	}
	return c, "comment date not recognised, left empty"
}

// parseAttachment reads an Attachment cell: "date;author;name;url". Only the name and the URL are kept. The URL must
// be http or https so that it can be shown as a link safely. The bool is false when the cell is not usable.
func parseAttachment(cell string) (external.Attachment, bool) {
	parts := strings.SplitN(cell, ";", 4)
	if len(parts) != 4 {
		return external.Attachment{}, false
	}
	a := external.Attachment{Name: strings.TrimSpace(parts[2]), URL: strings.TrimSpace(parts[3])}
	if a.Name == "" || !isHTTP(a.URL) {
		return external.Attachment{}, false
	}
	return a, true
}

func isHTTP(u string) bool {
	low := strings.ToLower(u)
	return strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "http://")
}
