package clickup

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
	"github.com/jhonsferg/corelog/platform/apperror"
)

var fullHeader = []string{
	"Task ID", "Task Name", "Task Content", "Status", "Date Created", "Due Date", "Start Date", "Parent ID",
	"Assignees", "Tags", "Priority", "List Name", "Folder Name", "Space Name", "Attachments", "Comments",
}

// buildCSV writes the tasks as a ClickUp style export with the full header. Missing keys become empty cells.
func buildCSV(t *testing.T, tasks ...map[string]string) string {
	t.Helper()
	records := [][]string{fullHeader}
	for _, m := range tasks {
		rec := make([]string, len(fullHeader))
		for i, h := range fullHeader {
			rec[i] = m[h]
		}
		records = append(records, rec)
	}
	var b strings.Builder
	if err := csv.NewWriter(&b).WriteAll(records); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	return b.String()
}

func mustParse(t *testing.T, in string) external.Workspace {
	t.Helper()
	ws, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return ws
}

func utc(y int, m time.Month, d, hh, mm int) *time.Time {
	t := time.Date(y, m, d, hh, mm, 0, 0, time.UTC)
	return &t
}

func TestParseFixtureExport(t *testing.T) {
	data, err := os.ReadFile("testdata/tasks.csv")
	if err != nil {
		t.Fatal(err)
	}
	ws := mustParse(t, string(data))

	if ws.Source != external.SourceClickUp {
		t.Fatalf("source = %q", ws.Source)
	}
	if len(ws.Warnings) != 0 {
		t.Fatalf("warnings = %q, want none", ws.Warnings)
	}
	names := make([]string, 0, len(ws.Projects))
	for _, p := range ws.Projects {
		names = append(names, p.Name)
	}
	if strings.Join(names, "|") != "Sprint 1|Archivo|Clientes" {
		t.Fatalf("projects = %q", names)
	}
	sprint := ws.Projects[0]
	if sprint.Description != "Espacio Demo / Producto" || sprint.Key != "" {
		t.Errorf("sprint project = %+v", sprint)
	}
	if got := statusNames(sprint.Statuses); got != "to do:todo|in progress:in_progress" {
		t.Errorf("sprint statuses = %q", got)
	}
	if got := statusNames(ws.Projects[1].Statuses); got != "complete:done" {
		t.Errorf("archive statuses = %q", got)
	}
	if got := statusNames(ws.Projects[2].Statuses); got != "waiting on client:todo" {
		t.Errorf("client statuses = %q", got)
	}
	if len(sprint.Issues) != 2 || len(ws.Projects[1].Issues) != 1 || len(ws.Projects[2].Issues) != 1 {
		t.Fatalf("issue counts wrong: %d %d %d", len(sprint.Issues), len(ws.Projects[1].Issues), len(ws.Projects[2].Issues))
	}

	first := sprint.Issues[0]
	if first.Ref != "86abc001" || first.Title != "Diseñar pantalla de inicio" || first.Priority != "high" {
		t.Errorf("first issue = %+v", first)
	}
	if first.Created == nil || !first.Created.Equal(*utc(2025, time.December, 31, 0, 0)) {
		t.Errorf("created = %v", first.Created)
	}
	if first.Due == nil || !first.Due.Equal(*utc(2026, time.January, 5, 0, 0)) || first.Start != nil {
		t.Errorf("due %v start %v", first.Due, first.Start)
	}
	if strings.Join(first.Labels, "|") != "diseño|ui" || strings.Join(first.AssigneeRefs, "|") != "Ana Ejemplo|Luis Demo" {
		t.Errorf("labels %q assignees %q", first.Labels, first.AssigneeRefs)
	}
	if len(first.Attachments) != 1 || first.Attachments[0].Name != "boceto.png" ||
		first.Attachments[0].URL != "https://files.example.test/a/boceto.png" {
		t.Errorf("attachments = %+v", first.Attachments)
	}
	if len(first.Comments) != 1 || first.Comments[0].AuthorRef != "Luis Demo" ||
		first.Comments[0].Body != "Revisar colores" || !first.Comments[0].Created.Equal(*utc(2026, time.January, 1, 0, 0)) {
		t.Errorf("comments = %+v", first.Comments)
	}

	second := sprint.Issues[1]
	if second.ParentRef != "86abc001" || second.Status != "in progress" || len(second.Comments) != 0 {
		t.Errorf("second issue = %+v", second)
	}
	if second.Created == nil || !second.Created.Equal(*utc(2026, time.January, 2, 9, 30)) {
		t.Errorf("text created = %v", second.Created)
	}
	if second.Due == nil || !second.Due.Equal(*utc(2026, time.January, 10, 0, 0)) {
		t.Errorf("text due = %v", second.Due)
	}

	client := ws.Projects[2].Issues[0]
	if client.Created == nil || !client.Created.Equal(*utc(2026, time.January, 5, 15, 0)) {
		t.Errorf("'Jan 5, 2026 3:00 PM' parsed as %v", client.Created)
	}

	users := make([]string, 0, len(ws.Users))
	for _, u := range ws.Users {
		users = append(users, u.Ref)
	}
	if strings.Join(users, "|") != "Ana Ejemplo|Luis Demo" {
		t.Errorf("users = %q", users)
	}
}

func statusNames(statuses []external.Status) string {
	parts := make([]string, 0, len(statuses))
	for _, s := range statuses {
		parts = append(parts, s.Name+":"+string(s.Category))
	}
	return strings.Join(parts, "|")
}

func TestParseSemicolonBOMExport(t *testing.T) {
	data, err := os.ReadFile("testdata/legacy_columns.csv")
	if err != nil {
		t.Fatal(err)
	}
	ws := mustParse(t, string(data))
	if len(ws.Projects) != 1 {
		t.Fatalf("projects = %d, want 1", len(ws.Projects))
	}
	p := ws.Projects[0]
	if p.Name != "Trimestre" || p.Description != "" || len(p.Issues) != 2 {
		t.Fatalf("project = %+v", p)
	}
	if got := statusNames(p.Statuses); got != "Open:todo|Closed:done" {
		t.Errorf("statuses = %q", got)
	}
	if p.Issues[0].Ref != "86zz001" || p.Issues[0].Title != "Preparar informe" {
		t.Errorf("first issue = %+v", p.Issues[0])
	}
}

func TestParseRejections(t *testing.T) {
	header := "Task ID,Task Name,List Name\n"
	wide := "Task ID,Task Name,List Name" + strings.Repeat(",c", domain.MaxColumns) + "\n1,x,L" +
		strings.Repeat(",v", domain.MaxColumns) + "\n"
	cases := []struct {
		name   string
		in     string
		nilIn  bool
		want   error
		code   string
		reader io.Reader
	}{
		{name: "nil reader", nilIn: true, want: domain.ErrEmptyFile},
		{name: "empty", in: "", want: domain.ErrEmptyFile},
		{name: "header only", in: header, want: domain.ErrEmptyFile},
		{name: "only blank rows", in: header + ",,\n  ,  ,\n", want: domain.ErrEmptyFile},
		{name: "invalid utf8", in: header + "\xff,x,L\n", want: domain.ErrNotUTF8},
		{name: "too many rows", in: header + strings.Repeat("1,x,L\n", domain.MaxRows+1), want: domain.ErrTooManyRows},
		{name: "too wide", in: wide, want: domain.ErrBadCSV},
		{name: "missing task id", in: "Task Name,List Name\nx,L\n", code: "import.clickup_missing_column"},
		{name: "missing task name", in: "Task ID,List Name\n1,L\n", code: "import.clickup_missing_column"},
		{name: "missing list name", in: "Task ID,Task Name,Status\n1,x,to do\n", code: "import.clickup_missing_column"},
		{name: "read failure", reader: failingReader{}, want: domain.ErrBadCSV},
	}
	for _, c := range cases {
		r := c.reader
		if r == nil && !c.nilIn {
			r = strings.NewReader(c.in)
		}
		_, err := Parse(r)
		if err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		if c.code != "" {
			if got := apperror.CodeOf(err); got != c.code {
				t.Errorf("%s: code %q, want %q", c.name, got, c.code)
			}
			continue
		}
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestParseFileTooLarge(t *testing.T) {
	big := bytes.Repeat([]byte("x"), domain.MaxFileBytes+1)
	if _, err := Parse(bytes.NewReader(big)); !errors.Is(err, domain.ErrFileTooLarge) {
		t.Fatalf("err = %v, want ErrFileTooLarge", err)
	}
}

// failingReader fails on the first read.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("disk on fire") }

func TestParseRowWarnings(t *testing.T) {
	cases := []struct {
		name       string
		tasks      []map[string]string
		wantIssues int
		wantWarn   string
		check      func(t *testing.T, ws external.Workspace)
	}{
		{
			name:       "row without task id is skipped",
			tasks:      []map[string]string{{"Task Name": "Sin id", "List Name": "L"}},
			wantWarn:   "sin Task ID",
			wantIssues: 0,
		},
		{
			name: "duplicate task id keeps the first row",
			tasks: []map[string]string{
				{"Task ID": "1", "Task Name": "Primera", "List Name": "L"},
				{"Task ID": "1", "Task Name": "Segunda", "List Name": "L"},
			},
			wantWarn:   "repetido",
			wantIssues: 1,
			check: func(t *testing.T, ws external.Workspace) {
				if ws.Projects[0].Issues[0].Title != "Primera" {
					t.Errorf("kept %q", ws.Projects[0].Issues[0].Title)
				}
			},
		},
		{
			name:       "row without name is skipped",
			tasks:      []map[string]string{{"Task ID": "2", "List Name": "L"}},
			wantWarn:   "sin nombre",
			wantIssues: 0,
		},
		{
			name:       "row without list is skipped",
			tasks:      []map[string]string{{"Task ID": "3", "Task Name": "Sin lista"}},
			wantWarn:   "sin lista",
			wantIssues: 0,
		},
		{
			name:       "unreadable date is ignored",
			tasks:      []map[string]string{{"Task ID": "4", "Task Name": "x", "List Name": "L", "Due Date": "mañana"}},
			wantWarn:   "fecha de vencimiento no es una fecha valida",
			wantIssues: 1,
			check: func(t *testing.T, ws external.Workspace) {
				if ws.Projects[0].Issues[0].Due != nil {
					t.Error("unreadable due date must be nil")
				}
			},
		},
		{
			name: "over-long title is cut to the summary limit",
			tasks: []map[string]string{{
				"Task ID": "5", "Task Name": strings.Repeat("á", domain.MaxSummary+10), "List Name": "L",
			}},
			wantWarn:   "se recorta",
			wantIssues: 1,
			check: func(t *testing.T, ws external.Workspace) {
				if got := utf8.RuneCountInString(ws.Projects[0].Issues[0].Title); got != domain.MaxSummary {
					t.Errorf("title has %d runes", got)
				}
			},
		},
		{
			name: "too many labels keep the first ones",
			tasks: []map[string]string{{
				"Task ID": "6", "Task Name": "x", "List Name": "L", "Tags": tagList(domain.MaxListItems + 3),
			}},
			wantWarn:   "supera 20 elementos",
			wantIssues: 1,
			check: func(t *testing.T, ws external.Workspace) {
				labels := ws.Projects[0].Issues[0].Labels
				if len(labels) != domain.MaxListItems {
					t.Fatalf("labels = %d items, want %d", len(labels), domain.MaxListItems)
				}
				if labels[0] != "t0" || labels[len(labels)-1] != "t19" {
					t.Errorf("labels kept %q ... %q", labels[0], labels[len(labels)-1])
				}
			},
		},
		{
			name: "over-long label is cut",
			tasks: []map[string]string{{
				"Task ID": "7", "Task Name": "x", "List Name": "L", "Tags": "[" + strings.Repeat("e", 60) + "]",
			}},
			wantWarn:   "supera 50 caracteres",
			wantIssues: 1,
			check: func(t *testing.T, ws external.Workspace) {
				labels := ws.Projects[0].Issues[0].Labels
				if len(labels) != 1 || len(labels[0]) != domain.MaxListItemLen {
					t.Errorf("labels = %q, want one label of %d bytes", labels, domain.MaxListItemLen)
				}
			},
		},
		{
			name: "unreadable comments are dropped",
			tasks: []map[string]string{{
				"Task ID": "8", "Task Name": "x", "List Name": "L", "Comments": "Luis: revisar",
			}},
			wantWarn:   "los comentarios no se pueden leer",
			wantIssues: 1,
		},
		{
			name: "unreadable attachments are dropped",
			tasks: []map[string]string{{
				"Task ID": "9", "Task Name": "x", "List Name": "L", "Attachments": "[{",
			}},
			wantWarn:   "los adjuntos no se pueden leer",
			wantIssues: 1,
		},
		{
			name: "people in comments are registered once",
			tasks: []map[string]string{{
				"Task ID": "10", "Task Name": "x", "List Name": "L", "Assignees": "[Ana]",
				"Comments": `[{"author":"Ana","text":"hola"},{"author":"Luis","text":"ok"}]`,
			}},
			wantIssues: 1,
			check: func(t *testing.T, ws external.Workspace) {
				if len(ws.Users) != 2 {
					t.Errorf("users = %+v", ws.Users)
				}
			},
		},
	}
	for _, c := range cases {
		ws := mustParse(t, buildCSV(t, c.tasks...))
		total := 0
		for _, p := range ws.Projects {
			total += len(p.Issues)
		}
		if total != c.wantIssues {
			t.Errorf("%s: %d issues, want %d", c.name, total, c.wantIssues)
		}
		switch {
		case c.wantWarn == "" && len(ws.Warnings) != 0:
			t.Errorf("%s: unexpected warnings %q", c.name, ws.Warnings)
		case c.wantWarn != "" && !containsWarning(ws.Warnings, c.wantWarn):
			t.Errorf("%s: warnings %q, want one containing %q", c.name, ws.Warnings, c.wantWarn)
		}
		if c.check != nil && total > 0 {
			c.check(t, ws)
		}
	}
}

// tagList builds a bracketed list t0, t1, ... with n items.
func tagList(n int) string {
	items := make([]string, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, "t"+strconv.Itoa(i))
	}
	return "[" + strings.Join(items, ", ") + "]"
}

func containsWarning(warnings []string, sub string) bool {
	for _, w := range warnings {
		if strings.Contains(w, sub) {
			return true
		}
	}
	return false
}

func TestParseCapsWarnings(t *testing.T) {
	var tasks []map[string]string
	for i := 0; i < domain.MaxErrorReports+500; i++ {
		tasks = append(tasks, map[string]string{"Task Name": "sin id", "List Name": "L"})
	}
	ws := mustParse(t, buildCSV(t, tasks...))
	if len(ws.Warnings) != domain.MaxErrorReports+1 {
		t.Fatalf("warnings = %d, want %d", len(ws.Warnings), domain.MaxErrorReports+1)
	}
	if last := ws.Warnings[len(ws.Warnings)-1]; !strings.Contains(last, "se omitieron 500") {
		t.Errorf("last warning = %q", last)
	}
}

func TestParseSortsStatusesAsWorkflow(t *testing.T) {
	ws := mustParse(t, buildCSV(t,
		map[string]string{"Task ID": "1", "Task Name": "a", "List Name": "L", "Status": "Closed"},
		map[string]string{"Task ID": "2", "Task Name": "b", "List Name": "L", "Status": "in progress"},
		map[string]string{"Task ID": "3", "Task Name": "c", "List Name": "L", "Status": "to do"},
		map[string]string{"Task ID": "4", "Task Name": "d", "List Name": "L", "Status": "to do"},
	))
	// Seen as Closed, in progress, to do; listed as a workflow, with the repeated "to do" once.
	if got := statusNames(ws.Projects[0].Statuses); got != "to do:todo|in progress:in_progress|Closed:done" {
		t.Errorf("statuses = %q", got)
	}
}

func TestParseSameListNameInDifferentFoldersAreSeparateProjects(t *testing.T) {
	ws := mustParse(t, buildCSV(t,
		map[string]string{"Task ID": "1", "Task Name": "a", "List Name": "Backlog", "Folder Name": "Web"},
		map[string]string{"Task ID": "2", "Task Name": "b", "List Name": "Backlog", "Folder Name": "Móvil"},
	))
	if len(ws.Projects) != 2 || ws.Projects[1].Description != "Móvil" {
		t.Fatalf("projects = %+v", ws.Projects)
	}
}
