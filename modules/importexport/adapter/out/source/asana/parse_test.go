package asana

import (
	"bytes"
	"encoding/csv"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// exportColumns is the header of the Asana project export, as the parser expects it.
var exportColumns = []string{
	"Task ID", "Created At", "Completed At", "Name", "Section/Column", "Assignee", "Assignee Email",
	"Start Date", "Due Date", "Tags", "Notes", "Projects", "Parent task",
}

// rowOf builds one record from column name and value pairs. Columns that are not given stay empty.
func rowOf(t *testing.T, kv ...string) []string {
	t.Helper()
	if len(kv)%2 != 0 {
		t.Fatalf("rowOf needs name/value pairs, got %d values", len(kv))
	}
	rec := make([]string, len(exportColumns))
	for i := 0; i < len(kv); i += 2 {
		idx := -1
		for j, c := range exportColumns {
			if c == kv[i] {
				idx = j
			}
		}
		if idx < 0 {
			t.Fatalf("unknown column %q", kv[i])
		}
		rec[idx] = kv[i+1]
	}
	return rec
}

// csvOf writes the export header followed by the records, quoting cells as a spreadsheet would.
func csvOf(t *testing.T, recs ...[]string) string {
	t.Helper()
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(exportColumns); err != nil {
		t.Fatal(err)
	}
	for _, r := range recs {
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func issueByRef(t *testing.T, ws external.Workspace, ref string) external.Issue {
	t.Helper()
	for _, p := range ws.Projects {
		for _, is := range p.Issues {
			if is.Ref == ref {
				return is
			}
		}
	}
	t.Fatalf("issue %q not found", ref)
	return external.Issue{}
}

// statusList renders the first project's statuses as "name:category" in order.
func statusList(ws external.Workspace) string {
	var parts []string
	for _, s := range ws.Projects[0].Statuses {
		parts = append(parts, s.Name+":"+string(s.Category))
	}
	return strings.Join(parts, "|")
}

func warned(ws external.Workspace, sub string) bool {
	for _, w := range ws.Warnings {
		if strings.Contains(w, sub) {
			return true
		}
	}
	return false
}

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestParseProjectExportFixture(t *testing.T) {
	f, err := os.Open("testdata/project_export.csv")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	ws, err := Parse(f)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if ws.Source != external.SourceAsana {
		t.Errorf("source = %q", ws.Source)
	}
	if len(ws.Projects) != 1 || ws.Projects[0].Name != "Lanzamiento Q4" {
		t.Fatalf("projects = %+v", ws.Projects)
	}
	if got, want := statusList(ws), "Por hacer:todo|En curso:todo|Completada:done"; got != want {
		t.Errorf("statuses = %s, want %s", got, want)
	}
	if n := len(ws.Projects[0].Issues); n != 5 {
		t.Fatalf("issues = %d, want 5", n)
	}

	first := issueByRef(t, ws, "1001")
	if first.Title != "Preparar el lanzamiento" || first.Status != "Por hacer" {
		t.Errorf("1001 title/status = %q/%q", first.Title, first.Status)
	}
	if first.Description != "Primera version del plan.\nIncluye hitos." {
		t.Errorf("1001 description = %q", first.Description)
	}
	if strings.Join(first.Labels, ",") != "marketing,q4" {
		t.Errorf("1001 labels = %v", first.Labels)
	}
	if strings.Join(first.AssigneeRefs, ",") != "ana@example.com" {
		t.Errorf("1001 assignees = %v", first.AssigneeRefs)
	}
	if first.Start == nil || !first.Start.Equal(day(2026, 11, 3)) {
		t.Errorf("1001 start = %v", first.Start)
	}
	if first.Due == nil || !first.Due.Equal(day(2026, 11, 20)) {
		t.Errorf("1001 due = %v", first.Due)
	}
	if first.Created == nil || !first.Created.Equal(time.Date(2026, 11, 2, 9, 15, 0, 0, time.UTC)) {
		t.Errorf("1001 created = %v", first.Created)
	}

	done := issueByRef(t, ws, "1002")
	if done.Status != "Completada" || done.ParentRef != "1001" {
		t.Errorf("1002 status/parent = %q/%q", done.Status, done.ParentRef)
	}
	if issueByRef(t, ws, "1004").Status != "Completada" {
		t.Errorf("1004 should be completed")
	}
	if got := issueByRef(t, ws, "1003"); got.Status != "En curso" || got.ParentRef != "1001" || got.AssigneeRefs != nil {
		t.Errorf("1003 = status %q parent %q assignees %v", got.Status, got.ParentRef, got.AssigneeRefs)
	}
	if got := issueByRef(t, ws, "1005"); got.ParentRef != "" || got.Status != "Por hacer" {
		t.Errorf("1005 = parent %q status %q", got.ParentRef, got.Status)
	}

	if len(ws.Users) != 2 || ws.Users[0].Ref != "ana@example.com" || ws.Users[1].Name != "Luis Demo" {
		t.Errorf("users = %+v", ws.Users)
	}
	if len(ws.Warnings) != 1 || !warned(ws, "Nombre que no existe") {
		t.Errorf("warnings = %v, want only the unknown parent", ws.Warnings)
	}
}

func TestParseTable(t *testing.T) {
	bigName := strings.Repeat("á", 300)
	bigNotes := strings.Repeat("a", domain.MaxDescription+1)
	twentyOneTags := make([]string, 21)
	for i := range twentyOneTags {
		twentyOneTags[i] = "t" + strings.Repeat("x", i%3) + string(rune('a'+i))
	}
	longTag := strings.Repeat("l", domain.MaxListItemLen+1)

	cases := []struct {
		name    string
		in      string
		wantErr error
		check   func(t *testing.T, ws external.Workspace)
	}{
		{
			name: "BOM before the header is ignored",
			in:   "\xEF\xBB\xBF" + csvOf(t, rowOf(t, "Task ID", "1", "Name", "Tarea")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "1").Title; got != "Tarea" {
					t.Errorf("title = %q", got)
				}
			},
		},
		{
			name:    "missing Name column",
			in:      "Task ID,Section/Column\n1,Por hacer\n",
			wantErr: ErrMissingName,
		},
		{name: "empty input", in: "", wantErr: domain.ErrEmptyFile},
		{name: "header only", in: csvOf(t), wantErr: domain.ErrEmptyFile},
		{
			name:    "only blank rows",
			in:      csvOf(t, make([]string, len(exportColumns)), make([]string, len(exportColumns))),
			wantErr: domain.ErrEmptyFile,
		},
		{
			name:    "invalid UTF-8",
			in:      csvOf(t, rowOf(t, "Name", "Tarea\xff")),
			wantErr: domain.ErrNotUTF8,
		},
		{
			name:    "more columns than allowed",
			in:      strings.Repeat("x,", domain.MaxColumns) + "Name\n" + strings.Repeat(",", domain.MaxColumns) + "\n",
			wantErr: domain.ErrBadCSV,
		},
		{
			name: "row without name is skipped",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Section/Column", "Por hacer"), rowOf(t, "Task ID", "2", "Name", "Dos")),
			check: func(t *testing.T, ws external.Workspace) {
				if n := len(ws.Projects[0].Issues); n != 1 {
					t.Errorf("issues = %d, want 1", n)
				}
				if !warned(ws, "sin nombre") {
					t.Errorf("warnings = %v", ws.Warnings)
				}
			},
		},
		{
			name: "repeated task ID keeps the first row",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A"), rowOf(t, "Task ID", "1", "Name", "B")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "1").Title; got != "A" {
					t.Errorf("title = %q", got)
				}
				if !warned(ws, "aparece más de una vez") {
					t.Errorf("warnings = %v", ws.Warnings)
				}
			},
		},
		{
			name: "missing task ID gets a row reference",
			in:   csvOf(t, rowOf(t, "Name", "A")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "row-1").Title; got != "A" {
					t.Errorf("title = %q", got)
				}
			},
		},
		{
			name: "open task without section gets the default status",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A")),
			check: func(t *testing.T, ws external.Workspace) {
				if got, want := statusList(ws), "Sin sección:todo"; got != want {
					t.Errorf("statuses = %s, want %s", got, want)
				}
			},
		},
		{
			name: "completed task goes to the done status",
			in: csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Section/Column", "Hecho",
				"Completed At", "2026-11-05T10:00:00.000Z")),
			check: func(t *testing.T, ws external.Workspace) {
				if got, want := statusList(ws), "Completada:done"; got != want {
					t.Errorf("statuses = %s, want %s", got, want)
				}
				if got := issueByRef(t, ws, "1").Status; got != "Completada" {
					t.Errorf("status = %q", got)
				}
			},
		},
		{
			name: "done status avoids a section with the same name",
			in: csvOf(t,
				rowOf(t, "Task ID", "1", "Name", "A", "Section/Column", "Completada"),
				rowOf(t, "Task ID", "2", "Name", "B", "Section/Column", "Hecho", "Completed At", "2026-11-05T10:00:00.000Z")),
			check: func(t *testing.T, ws external.Workspace) {
				if got, want := statusList(ws), "Completada:todo|Completada 2:done"; got != want {
					t.Errorf("statuses = %s, want %s", got, want)
				}
				if got := issueByRef(t, ws, "2").Status; got != "Completada 2" {
					t.Errorf("status = %q", got)
				}
			},
		},
		{
			name: "created instant keeps its time of day",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Created At", "2026-11-02T09:15:00.250Z")),
			check: func(t *testing.T, ws external.Workspace) {
				want := time.Date(2026, 11, 2, 9, 15, 0, 250_000_000, time.UTC)
				if c := issueByRef(t, ws, "1").Created; c == nil || !c.Equal(want) {
					t.Errorf("created = %v", c)
				}
			},
		},
		{
			name: "invalid created instant is reported",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Created At", "ayer")),
			check: func(t *testing.T, ws external.Workspace) {
				if issueByRef(t, ws, "1").Created != nil || !warned(ws, "fecha de creación") {
					t.Errorf("created or warning wrong: %v", ws.Warnings)
				}
			},
		},
		{
			name: "invalid due date is reported and dropped",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Due Date", "31/31/2026")),
			check: func(t *testing.T, ws external.Workspace) {
				if issueByRef(t, ws, "1").Due != nil || !warned(ws, "fecha límite") {
					t.Errorf("due or warning wrong: %v", ws.Warnings)
				}
			},
		},
		{
			name: "parent is matched by Task ID when no name matches",
			in: csvOf(t,
				rowOf(t, "Task ID", "10", "Name", "Padre"),
				rowOf(t, "Task ID", "11", "Name", "Hijo", "Parent task", "10")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "11").ParentRef; got != "10" {
					t.Errorf("parent = %q", got)
				}
			},
		},
		{
			name: "parent name shared by two tasks is not linked",
			in: csvOf(t,
				rowOf(t, "Task ID", "1", "Name", "Dup"),
				rowOf(t, "Task ID", "2", "Name", "dup"),
				rowOf(t, "Task ID", "3", "Name", "Hijo", "Parent task", "DUP")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "3").ParentRef; got != "" {
					t.Errorf("parent = %q", got)
				}
				if !warned(ws, "varias tareas") {
					t.Errorf("warnings = %v", ws.Warnings)
				}
			},
		},
		{
			name: "task cannot be its own parent",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Parent task", "A")),
			check: func(t *testing.T, ws external.Workspace) {
				if issueByRef(t, ws, "1").ParentRef != "" || !warned(ws, "propio padre") {
					t.Errorf("self parent kept; warnings = %v", ws.Warnings)
				}
			},
		},
		{
			name: "parent cycle is cut at one link",
			in: csvOf(t,
				rowOf(t, "Task ID", "1", "Name", "A", "Parent task", "B"),
				rowOf(t, "Task ID", "2", "Name", "B", "Parent task", "A")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "1").ParentRef; got != "2" {
					t.Errorf("1 parent = %q, want 2", got)
				}
				if got := issueByRef(t, ws, "2").ParentRef; got != "" {
					t.Errorf("2 parent = %q, want none", got)
				}
				if !warned(ws, "ciclo") {
					t.Errorf("warnings = %v", ws.Warnings)
				}
			},
		},
		{
			name: "assignee without email is identified by name",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Assignee", "Luis Demo")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "1").AssigneeRefs; len(got) != 1 || got[0] != "luis demo" {
					t.Errorf("assignees = %v", got)
				}
				if len(ws.Users) != 1 || ws.Users[0].Name != "Luis Demo" || ws.Users[0].Email != "" {
					t.Errorf("users = %+v", ws.Users)
				}
			},
		},
		{
			name: "title over the summary limit is trimmed",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", bigName)),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "1").Title; utf8.RuneCountInString(got) != domain.MaxSummary {
					t.Errorf("title runes = %d, want %d", utf8.RuneCountInString(got), domain.MaxSummary)
				}
				if !warned(ws, "supera") {
					t.Errorf("warnings = %v", ws.Warnings)
				}
			},
		},
		{
			name: "notes over the description limit are trimmed",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Notes", bigNotes)),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "1").Description; len(got) != domain.MaxDescription {
					t.Errorf("description bytes = %d, want %d", len(got), domain.MaxDescription)
				}
			},
		},
		{
			name: "tags beyond the list limit are dropped with a warning",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Tags", strings.Join(twentyOneTags, ","))),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "1").Labels; len(got) != domain.MaxListItems {
					t.Errorf("labels = %d, want %d", len(got), domain.MaxListItems)
				}
				if !warned(ws, "etiquetas") {
					t.Errorf("warnings = %v", ws.Warnings)
				}
			},
		},
		{
			name: "long tag is skipped and the others are kept",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A", "Tags", longTag+", ok")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := issueByRef(t, ws, "1").Labels; len(got) != 1 || got[0] != "ok" {
					t.Errorf("labels = %v", got)
				}
			},
		},
		{
			name: "project is the most listed one, first seen on ties",
			in: csvOf(t,
				rowOf(t, "Task ID", "1", "Name", "A", "Projects", "Principal, Otro"),
				rowOf(t, "Task ID", "2", "Name", "B", "Projects", "Principal"),
				rowOf(t, "Task ID", "3", "Name", "C", "Projects", "Otro")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := ws.Projects[0].Name; got != "Principal" {
					t.Errorf("project = %q", got)
				}
			},
		},
		{
			name: "no project column leaves a default project name",
			in:   csvOf(t, rowOf(t, "Task ID", "1", "Name", "A")),
			check: func(t *testing.T, ws external.Workspace) {
				if got := ws.Projects[0].Name; got != defaultProject {
					t.Errorf("project = %q", got)
				}
			},
		},
		{
			name:    "too many rows",
			in:      tooManyRows(t, domain.MaxRows+1),
			wantErr: domain.ErrTooManyRows,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ws, err := Parse(strings.NewReader(c.in))
			if c.wantErr != nil {
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("err = %v, want %v", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if c.check != nil {
				c.check(t, ws)
			}
		})
	}
}

func tooManyRows(t *testing.T, n int) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("Name\n")
	for i := 0; i < n; i++ {
		b.WriteString("x\n")
	}
	return b.String()
}

func TestParseRowLimit(t *testing.T) {
	ws, err := Parse(strings.NewReader(tooManyRows(t, domain.MaxRows)))
	if err != nil {
		t.Fatalf("Parse at the row limit: %v", err)
	}
	if n := len(ws.Projects[0].Issues); n != domain.MaxRows {
		t.Fatalf("issues = %d, want %d", n, domain.MaxRows)
	}
}

func TestParseFileTooLarge(t *testing.T) {
	big := "Name\n" + strings.Repeat("x", domain.MaxFileBytes)
	if _, err := Parse(strings.NewReader(big)); !errors.Is(err, domain.ErrFileTooLarge) {
		t.Fatalf("err = %v, want ErrFileTooLarge", err)
	}
}

func TestParseReaderFailures(t *testing.T) {
	if _, err := Parse(nil); !errors.Is(err, domain.ErrBadCSV) {
		t.Errorf("nil reader: err = %v", err)
	}
	if _, err := Parse(errReader{}); !errors.Is(err, domain.ErrBadCSV) {
		t.Errorf("failing reader: err = %v", err)
	}
}
