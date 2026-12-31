package linear

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// FuzzParse checks that Parse never panics and that every workspace it returns keeps the invariants the import
// job relies on: unique issue refs, statuses listed in their project, and the field limits.
func FuzzParse(f *testing.F) {
	for _, name := range []string{"export_basic.csv", "export_rejected_rows.csv", "export_missing_status.csv"} {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Add([]byte("\xEF\xBB\xBFID,Team,Title,Status\nENG-1,Eng,T,Todo\n"))
	f.Add([]byte("ID,Team,Title,Status,Labels,Created\n\"ENG-1\",Eng,\"\"\"quoted\"\"\",Done,\",,,\",2026-01-01\n"))
	f.Add([]byte(""))
	f.Add([]byte("\"unterminated"))

	f.Fuzz(func(t *testing.T, data []byte) {
		ws, err := Parse(bytes.NewReader(data))
		if err != nil {
			return
		}
		if ws.Source != external.SourceLinear {
			t.Fatalf("source %q", ws.Source)
		}
		if len(ws.Warnings) > domain.MaxErrorReports+1 {
			t.Fatalf("%d warnings", len(ws.Warnings))
		}
		seen := map[string]bool{}
		for _, p := range ws.Projects {
			statuses := map[string]bool{}
			for _, s := range p.Statuses {
				statuses[s.Name] = true
			}
			for _, issue := range p.Issues {
				if issue.Ref == "" || seen[issue.Ref] {
					t.Fatalf("empty or duplicate ref %q", issue.Ref)
				}
				seen[issue.Ref] = true
				if !statuses[issue.Status] {
					t.Fatalf("status %q of %q is not listed in its project", issue.Status, issue.Ref)
				}
				if n := utf8.RuneCountInString(issue.Title); n == 0 || n > domain.MaxSummary {
					t.Fatalf("title of %q has %d runes", issue.Ref, n)
				}
				if utf8.RuneCountInString(issue.Description) > domain.MaxDescription {
					t.Fatalf("description of %q is too long", issue.Ref)
				}
				if len(issue.Labels) > domain.MaxListItems {
					t.Fatalf("%d labels on %q", len(issue.Labels), issue.Ref)
				}
				for _, l := range issue.Labels {
					if utf8.RuneCountInString(l) > domain.MaxListItemLen {
						t.Fatalf("label %q is too long", l)
					}
				}
			}
		}
	})
}
