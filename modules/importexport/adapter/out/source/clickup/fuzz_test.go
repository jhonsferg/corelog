package clickup

import (
	"bytes"
	"os"
	"testing"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// FuzzParse checks that arbitrary input never panics, that a successful parse keeps the limits of the domain,
// and that the warnings stay capped.
func FuzzParse(f *testing.F) {
	for _, name := range []string{"testdata/tasks.csv", "testdata/legacy_columns.csv"} {
		data, err := os.ReadFile(name)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Add([]byte("Task ID,Task Name,List Name\n1,x,L\n"))
	f.Add([]byte("Task ID,Task Name,List Name,Comments,Attachments\n1,x,L,\"[{\",\"[\"\n"))
	f.Add([]byte("Task ID,Task Name,List Name,Date Created\n1,x,L,99999999999999999999\n"))
	f.Add([]byte("\xEF\xBB\xBFTask ID;Task Name;List Name\n\"1\";\"x\";\"L\"\n"))
	f.Add([]byte(""))

	f.Fuzz(func(t *testing.T, data []byte) {
		ws, err := Parse(bytes.NewReader(data))
		if err != nil {
			return
		}
		if ws.Source != external.SourceClickUp {
			t.Fatalf("source = %q", ws.Source)
		}
		if len(ws.Warnings) > domain.MaxErrorReports+1 {
			t.Fatalf("%d warnings, cap is %d", len(ws.Warnings), domain.MaxErrorReports+1)
		}
		issues := 0
		for _, p := range ws.Projects {
			for _, is := range p.Issues {
				issues++
				if n := utf8.RuneCountInString(is.Title); n > domain.MaxSummary {
					t.Fatalf("title has %d runes", n)
				}
				if len(is.Labels) > domain.MaxListItems || len(is.AssigneeRefs) > domain.MaxListItems {
					t.Fatalf("lists over the item limit: %d labels, %d assignees", len(is.Labels), len(is.AssigneeRefs))
				}
				for _, l := range is.Labels {
					if n := utf8.RuneCountInString(l); n > domain.MaxListItemLen {
						t.Fatalf("label has %d runes", n)
					}
				}
			}
		}
		if issues > domain.MaxRows {
			t.Fatalf("%d issues, limit is %d", issues, domain.MaxRows)
		}
	})
}
