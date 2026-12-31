package trello

import (
	"bytes"
	"os"
	"testing"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// FuzzParse checks that arbitrary input never panics and that every workspace it returns respects the model
// invariants: unique refs, statuses for every issue, and limits on titles, descriptions and labels.
func FuzzParse(f *testing.F) {
	seed, err := os.ReadFile("testdata/board.json")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(seed)
	for _, s := range []string{
		"{}",
		"null",
		"[]",
		`{"lists":[]}`,
		`{"lists":[{"id":"a","name":"b"}],"cards":[{"id":"c","idList":"a","name":"x"}]}`,
		`{"lists":[{"id":"a","name":"b"}],"cards":[{"id":"c","idList":"a","name":"x","idLabels":["q"]}],"actions":[{"type":"commentCard","data":{"text":"t","card":{"id":"c"}}}]}`,
	} {
		f.Add([]byte(s))
	}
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
	if ws.Source != external.SourceTrello || len(ws.Projects) != 1 {
		t.Fatalf("source %q, %d projects", ws.Source, len(ws.Projects))
	}
	p := ws.Projects[0]
	statuses := map[string]bool{}
	for _, s := range p.Statuses {
		if s.Name == "" {
			t.Errorf("empty status name")
		}
		statuses[s.Name] = true
	}
	users := map[string]bool{}
	for _, u := range ws.Users {
		if u.Ref == "" || users[u.Ref] {
			t.Errorf("user ref %q empty or repeated", u.Ref)
		}
		users[u.Ref] = true
	}
	refs := map[string]bool{}
	for _, is := range p.Issues {
		if is.Ref == "" || refs[is.Ref] {
			t.Errorf("issue ref %q empty or repeated", is.Ref)
		}
		refs[is.Ref] = true
		if n := utf8.RuneCountInString(is.Title); n == 0 || n > domain.MaxSummary {
			t.Errorf("title runes = %d", n)
		}
		if !statuses[is.Status] {
			t.Errorf("issue status %q is not a status of the project", is.Status)
		}
		if n := utf8.RuneCountInString(is.Description); n > domain.MaxDescription {
			t.Errorf("description runes = %d", n)
		}
		if len(is.Labels) > domain.MaxListItems {
			t.Errorf("labels = %d", len(is.Labels))
		}
		for _, r := range is.AssigneeRefs {
			if !users[r] {
				t.Errorf("assignee %q is not a user", r)
			}
		}
		for _, c := range is.Comments {
			if c.AuthorRef != "" && !users[c.AuthorRef] {
				t.Errorf("comment author %q is not a user", c.AuthorRef)
			}
		}
	}
}
