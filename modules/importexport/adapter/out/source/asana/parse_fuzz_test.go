package asana

import (
	"bytes"
	"os"
	"testing"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// FuzzParse checks that arbitrary input never panics and that every workspace it returns respects the limits and
// the links between its own records.
func FuzzParse(f *testing.F) {
	fixture, err := os.ReadFile("testdata/project_export.csv")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(fixture)
	f.Add([]byte("Name\n"))
	f.Add([]byte("\xEF\xBB\xBFTask ID,Name,Parent task\n1,A,A\n2,B,A\n"))
	f.Add([]byte("Task ID,Name,Completed At,Section/Column\n1,A,2026-01-01T00:00:00Z,\n"))
	f.Add([]byte("Name,Due Date,Tags\nA,\"\",\"a,,b\"\n"))

	f.Fuzz(func(t *testing.T, data []byte) {
		ws, err := Parse(bytes.NewReader(data))
		if err != nil {
			return
		}
		checkWorkspace(t, ws)
	})
}

func checkWorkspace(t *testing.T, ws external.Workspace) {
	t.Helper()
	if ws.Source != external.SourceAsana {
		t.Fatalf("source = %q", ws.Source)
	}
	if len(ws.Projects) != 1 {
		t.Fatalf("projects = %d, want 1", len(ws.Projects))
	}
	p := ws.Projects[0]
	statuses := map[string]bool{}
	for _, s := range p.Statuses {
		if s.Name == "" {
			t.Fatal("empty status name")
		}
		statuses[s.Name] = true
	}
	refs := map[string]bool{}
	for _, is := range p.Issues {
		if is.Ref == "" || refs[is.Ref] {
			t.Fatalf("ref %q is empty or repeated", is.Ref)
		}
		refs[is.Ref] = true
	}
	users := map[string]bool{}
	for _, u := range ws.Users {
		if u.Ref == "" || users[u.Ref] {
			t.Fatalf("user ref %q is empty or repeated", u.Ref)
		}
		users[u.Ref] = true
	}
	if len(p.Issues) > domain.MaxRows || len(p.Issues) == 0 {
		t.Fatalf("issues = %d", len(p.Issues))
	}
	if len(ws.Warnings) > domain.MaxErrorReports+1 {
		t.Fatalf("warnings = %d", len(ws.Warnings))
	}
	for _, is := range p.Issues {
		if !statuses[is.Status] {
			t.Fatalf("issue %q has status %q that is not in the project", is.Ref, is.Status)
		}
		if is.ParentRef != "" && (is.ParentRef == is.Ref || !refs[is.ParentRef]) {
			t.Fatalf("issue %q has parent %q that is missing or itself", is.Ref, is.ParentRef)
		}
		if n := utf8.RuneCountInString(is.Title); n == 0 || n > domain.MaxSummary {
			t.Fatalf("issue %q title has %d runes", is.Ref, n)
		}
		if len(is.Description) > domain.MaxDescription {
			t.Fatalf("issue %q description has %d bytes", is.Ref, len(is.Description))
		}
		if len(is.Labels) > domain.MaxListItems {
			t.Fatalf("issue %q has %d labels", is.Ref, len(is.Labels))
		}
		for _, ref := range is.AssigneeRefs {
			if !users[ref] {
				t.Fatalf("issue %q assignee %q is not a user", is.Ref, ref)
			}
		}
	}
}
