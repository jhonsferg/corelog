package jira

import (
	"bytes"
	"os"
	"testing"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
)

// FuzzParse checks that no input makes Parse panic, and that a successful parse keeps issue references unique and
// parent references pointing at issues of the export.
func FuzzParse(f *testing.F) {
	fixture, err := os.ReadFile("testdata/export_all_fields.csv")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(fixture)
	f.Add([]byte("Summary,Issue key,Parent\na,A-1,A-2\nb,A-2,A-1\n"))
	f.Add([]byte("Summary,Comment,Attachment\na,\"x;y\",\"d;a;n;https://e.example.test\"\n"))
	f.Add([]byte("\xEF\xBB\xBFSummary;Status\r\nt;Done\r\n"))
	f.Add([]byte(""))
	f.Add([]byte("Summary\n\"unterminated"))

	f.Fuzz(func(t *testing.T, data []byte) {
		ws, err := Parse(bytes.NewReader(data))
		if err != nil {
			return
		}
		if len(ws.Warnings) > domain.MaxErrorReports+1 {
			t.Fatalf("%d warnings exceed the cap", len(ws.Warnings))
		}
		refs := map[string]bool{}
		for _, p := range ws.Projects {
			for _, is := range p.Issues {
				if refs[is.Ref] {
					t.Fatalf("duplicate issue ref %q", is.Ref)
				}
				refs[is.Ref] = true
			}
		}
		for _, p := range ws.Projects {
			for _, is := range p.Issues {
				if is.ParentRef != "" && !refs[is.ParentRef] {
					t.Fatalf("issue %q points at missing parent %q", is.Ref, is.ParentRef)
				}
			}
		}
	})
}
