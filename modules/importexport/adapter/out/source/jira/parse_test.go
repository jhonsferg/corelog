package jira

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

func parseString(t *testing.T, in string) external.Workspace {
	t.Helper()
	ws, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return ws
}

func findIssue(t *testing.T, ws external.Workspace, ref string) external.Issue {
	t.Helper()
	for _, p := range ws.Projects {
		for _, is := range p.Issues {
			if is.Ref == ref {
				return is
			}
		}
	}
	t.Fatalf("issue %s not found", ref)
	return external.Issue{}
}

func checkTime(t *testing.T, name string, got *time.Time, want time.Time) {
	t.Helper()
	if got == nil {
		t.Errorf("%s: nil, want %s", name, want)
		return
	}
	if !got.Equal(want) {
		t.Errorf("%s: got %s, want %s", name, got.Format(time.RFC3339), want.Format(time.RFC3339))
	}
}

func TestParseFixture(t *testing.T) {
	f, err := os.Open("testdata/export_all_fields.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	ws, err := Parse(f)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if ws.Source != external.SourceJira {
		t.Errorf("source %q", ws.Source)
	}
	if len(ws.Projects) != 2 || ws.Projects[0].Key != "DEMO" || ws.Projects[1].Key != "OPS" {
		t.Fatalf("projects: %+v", ws.Projects)
	}
	demo := ws.Projects[0]
	if demo.Name != "Demo Project" || demo.Description != "Invented project for tests" {
		t.Errorf("demo project: %q %q", demo.Name, demo.Description)
	}
	if len(demo.Issues) != 6 || len(ws.Projects[1].Issues) != 1 {
		t.Fatalf("issues: DEMO %d, OPS %d", len(demo.Issues), len(ws.Projects[1].Issues))
	}

	var statuses []string
	for _, s := range demo.Statuses {
		statuses = append(statuses, s.Name+"="+string(s.Category))
	}
	if got, want := strings.Join(statuses, "|"), "Backlog=todo|Reopened=todo|To Do=todo|In Review=in_progress|Done=done|Cancelled=done"; got != want {
		t.Errorf("statuses %s, want %s", got, want)
	}

	var users []string
	for _, u := range ws.Users {
		users = append(users, u.Ref+"/"+u.Name)
	}
	if got, want := strings.Join(users, "|"), "Ana Example/Ana Example|Bruno Sample/Bruno Sample"; got != want {
		t.Errorf("users %s, want %s", got, want)
	}

	is := findIssue(t, ws, "DEMO-1")
	if is.Title != "Set up the demo workspace" || is.Type != "Epic" || is.Priority != "High" || is.Status != "Done" {
		t.Errorf("DEMO-1 fields: %+v", is)
	}
	if strings.Join(is.AssigneeRefs, ",") != "Ana Example" || is.ReporterRef != "Bruno Sample" {
		t.Errorf("DEMO-1 people: %v %q", is.AssigneeRefs, is.ReporterRef)
	}
	if !strings.Contains(is.Description, "Invented epic.\nSecond line") {
		t.Errorf("DEMO-1 description: %q", is.Description)
	}
	checkTime(t, "created", is.Created, time.Date(2026, time.January, 2, 9, 15, 0, 0, time.UTC))
	checkTime(t, "updated", is.Updated, time.Date(2026, time.January, 10, 16, 30, 0, 0, time.UTC))
	checkTime(t, "due", is.Due, time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC))
	if len(is.Comments) != 1 || is.Comments[0].AuthorRef != "Ana Example" || is.Comments[0].Body != "First note; with a semicolon" {
		t.Fatalf("DEMO-1 comments: %+v", is.Comments)
	}
	checkTime(t, "comment", is.Comments[0].Created, time.Date(2026, time.January, 5, 11, 0, 0, 0, time.UTC))
	if len(is.Attachments) != 1 || is.Attachments[0].Name != "notes.txt" || is.Attachments[0].URL != "https://files.example.test/notes.txt" {
		t.Errorf("DEMO-1 attachments: %+v", is.Attachments)
	}

	is2 := findIssue(t, ws, "DEMO-2")
	if len(is2.Comments) != 1 || is2.Comments[0].Body != "Draft ready" || is2.Comments[0].AuthorRef != "Bruno Sample" {
		t.Errorf("DEMO-2 comments: %+v", is2.Comments)
	}
	if strings.Join(findIssue(t, ws, "DEMO-4").Labels, ",") != "bug,urgent" {
		t.Errorf("DEMO-4 labels: %v", findIssue(t, ws, "DEMO-4").Labels)
	}

	is3 := findIssue(t, ws, "DEMO-3")
	if is3.ParentRef != "DEMO-2" || len(is3.AssigneeRefs) != 0 || is3.Due != nil {
		t.Errorf("DEMO-3: parent %q assignees %v due %v", is3.ParentRef, is3.AssigneeRefs, is3.Due)
	}
	if findIssue(t, ws, "DEMO-6").ParentRef != "" {
		t.Errorf("DEMO-6 keeps a parent that is not in the export")
	}
	is5 := findIssue(t, ws, "DEMO-5")
	checkTime(t, "DEMO-5 created", is5.Created, time.Date(2026, time.January, 20, 14, 0, 0, 0, time.UTC))
	checkTime(t, "DEMO-5 updated", is5.Updated, time.Date(2026, time.January, 21, 0, 0, 0, 0, time.UTC))
	checkTime(t, "DEMO-5 due", is5.Due, time.Date(2026, time.January, 30, 0, 0, 0, 0, time.UTC))

	want := []string{
		"components are not imported: the neutral model has no components",
		"row 7: no summary, row skipped",
		"issue DEMO-6: parent DEMO-99 is not in the export, link removed",
	}
	if strings.Join(ws.Warnings, "\n") != strings.Join(want, "\n") {
		t.Errorf("warnings:\n%s\nwant:\n%s", strings.Join(ws.Warnings, "\n"), strings.Join(want, "\n"))
	}
}

func TestParseRejectsBadInput(t *testing.T) {
	tooWide := "Summary" + strings.Repeat(",x", domain.MaxColumns) + "\na\n"
	var many strings.Builder
	many.WriteString("Summary,Issue key\n")
	for i := 0; i <= domain.MaxRows; i++ {
		fmt.Fprintf(&many, "row %d,K-%d\n", i, i)
	}
	tooBig := append([]byte("Summary\n"), bytes.Repeat([]byte("a"), domain.MaxFileBytes)...)
	cases := []struct {
		name string
		in   io.Reader
		want error
	}{
		{"nil reader", nil, domain.ErrBadCSV},
		{"read failure", iotest.ErrReader(errors.New("disk")), domain.ErrBadCSV},
		{"empty input", strings.NewReader(""), domain.ErrEmptyFile},
		{"header only", strings.NewReader("Summary,Issue key\n"), domain.ErrEmptyFile},
		{"no summary column", strings.NewReader("Title,Key\na,K-1\n"), ErrNotJiraExport},
		{"invalid UTF-8", strings.NewReader("Summary\n\xff\n"), domain.ErrNotUTF8},
		{"too many columns", strings.NewReader(tooWide), domain.ErrBadCSV},
		{"too many rows", strings.NewReader(many.String()), domain.ErrTooManyRows},
		{"file too large", bytes.NewReader(tooBig), domain.ErrFileTooLarge},
	}
	for _, c := range cases {
		_, err := Parse(c.in)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}

func TestParseAcceptsMaximumRows(t *testing.T) {
	var b strings.Builder
	b.WriteString("Summary,Issue key\n")
	for i := 1; i <= domain.MaxRows; i++ {
		fmt.Fprintf(&b, "row %d,K-%d\n", i, i)
	}
	ws := parseString(t, b.String())
	if len(ws.Projects) != 1 || len(ws.Projects[0].Issues) != domain.MaxRows {
		t.Fatalf("got %d issues", len(ws.Projects[0].Issues))
	}
}

func TestParseRowWarnings(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"missing key gets a row reference", "Summary,Issue key\na,\n", "row 1: no issue key, row-1 used"},
		{"duplicate key keeps the first row", "Summary,Issue key\na,K-1\nb,K-1\n", "row 2: issue K-1 appears twice, row skipped"},
		{"unknown status", "Summary,Issue key,Status\na,K-1,Weird\n", `row 1: status "Weird" is not recognised, treated as to do`},
		{"bad created date", "Summary,Issue key,Created\na,K-1,someday\n", "row 1: created date not recognised, left empty"},
		{"bad due date", "Summary,Issue key,Due Date\na,K-1,someday\n", "row 1: due date not recognised, left empty"},
		{"attachment without url", "Summary,Issue key,Attachment\na,K-1,\"x;y\"\n", "row 1: attachment skipped, expected date;author;name;http(s) url"},
		{"attachment with a javascript url", "Summary,Issue key,Attachment\na,K-1,\"d;a;n;javascript:alert(1)\"\n", "row 1: attachment skipped, expected date;author;name;http(s) url"},
		{"comment without date", "Summary,Issue key,Comment\na,K-1,just text\n", "row 1: comment without date and author kept as plain text"},
		{"comment with bad date", "Summary,Issue key,Comment\na,K-1,someday;Ana;text\n", "row 1: comment date not recognised, left empty"},
	}
	for _, c := range cases {
		ws := parseString(t, c.in)
		if len(ws.Warnings) != 1 || ws.Warnings[0] != c.want {
			t.Errorf("%s: warnings %v, want %q", c.name, ws.Warnings, c.want)
		}
	}
}

func TestParseWithoutProjectColumn(t *testing.T) {
	ws := parseString(t, "Summary,Issue key\na,K-1\nb,K-2\n")
	if len(ws.Projects) != 1 || ws.Projects[0].Key != "" || len(ws.Projects[0].Issues) != 2 {
		t.Fatalf("projects: %+v", ws.Projects)
	}
}

func TestParseLinksParentsAndCycles(t *testing.T) {
	ws := parseString(t, "Summary,Issue key,Parent\na,A-1,A-2\nb,A-2,A-1\nc,A-3,A-3\nd,A-4,A-1\n")
	if got := findIssue(t, ws, "A-1").ParentRef; got != "A-2" {
		t.Errorf("A-1 parent %q, want A-2", got)
	}
	if got := findIssue(t, ws, "A-2").ParentRef; got != "" {
		t.Errorf("A-2 parent %q, want the cycle broken", got)
	}
	if got := findIssue(t, ws, "A-3").ParentRef; got != "" {
		t.Errorf("A-3 parent %q, want the self link removed", got)
	}
	if got := findIssue(t, ws, "A-4").ParentRef; got != "A-1" {
		t.Errorf("A-4 parent %q, want A-1", got)
	}
	if len(ws.Warnings) != 2 {
		t.Errorf("warnings %v, want two cycle warnings", ws.Warnings)
	}
}

func TestParseCapsWarnings(t *testing.T) {
	var b strings.Builder
	b.WriteString("Summary,Issue key\n")
	for i := 0; i < domain.MaxErrorReports+100; i++ {
		fmt.Fprintf(&b, ",K-%d\n", i)
	}
	ws := parseString(t, b.String())
	if len(ws.Warnings) != domain.MaxErrorReports+1 {
		t.Fatalf("got %d warnings", len(ws.Warnings))
	}
	if last := ws.Warnings[len(ws.Warnings)-1]; last != "100 more warnings omitted" {
		t.Errorf("last warning %q", last)
	}
}
