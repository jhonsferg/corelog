package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// importRows runs the generated CSV through the same steps as the import flow: parse, suggest the mapping and
// validate every row.
func importRows(t *testing.T, data []byte) (Table, map[string]string, []Row, [][]string) {
	t.Helper()
	table, err := ParseCSV(data)
	if err != nil {
		t.Fatalf("ParseCSV of the generated file: %v", err)
	}
	mapping := SuggestMapping(table.Header)
	if err := ValidateMapping(mapping, table.Header); err != nil {
		t.Fatalf("ValidateMapping: %v", err)
	}
	var rows []Row
	var problems [][]string
	for i, rec := range table.Rows {
		row, errs := ParseRow(i+1, table.Header, rec, mapping)
		rows = append(rows, row)
		problems = append(problems, errs)
	}
	return table, mapping, rows, problems
}

func contains(list []string, part string) bool {
	for _, s := range list {
		if strings.Contains(s, part) {
			return true
		}
	}
	return false
}

func TestWorkspaceCSVRoundTripsThroughTheImporter(t *testing.T) {
	due := time.Date(2026, 3, 4, 10, 30, 0, 0, time.UTC)
	ws := external.Workspace{
		Source: external.SourceJira,
		Users: []external.User{
			{Ref: "u1", Name: "Ana Pérez", Email: "Ana@Example.com"},
			{Ref: "u2", Name: "Luis Sin Correo"},
		},
		Projects: []external.Project{{
			Key:  "APP",
			Name: "App",
			Statuses: []external.Status{
				{Name: "To Do", Category: external.CategoryTodo},
				{Name: "In Progress", Category: external.CategoryInProgress},
				{Name: "Done", Category: external.CategoryDone},
			},
			Issues: []external.Issue{
				{
					Ref: "APP-1", ParentRef: "APP-0", Title: "Login\nfalla", Description: "Describe el error",
					Type: "Bug", Priority: "Highest", Status: "In Progress",
					AssigneeRefs: []string{"u1", "u2"}, ReporterRef: "u2",
					Labels: []string{"web, backend", "urgente"}, Due: &due,
					Comments:    []external.Comment{{AuthorRef: "u1", Body: "Revisado", Created: &due}},
					Attachments: []external.Attachment{{Name: "captura.png", URL: "https://example.com/a.png"}},
				},
				{Ref: "APP-0", Title: "Épica", Type: "Epic", Status: "To Do", Priority: "None"},
			},
		}},
	}
	data, warnings, err := WorkspaceCSV(ws)
	if err != nil {
		t.Fatalf("WorkspaceCSV: %v", err)
	}
	table, mapping, rows, problems := importRows(t, data)
	if len(table.Rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(table.Rows))
	}
	for i, errs := range problems {
		if len(errs) > 0 {
			t.Fatalf("row %d has validation errors: %v", i+1, errs)
		}
	}
	if mapping[FieldSummary] != colSummary || mapping[FieldAssignee] != colAssignee {
		t.Fatalf("mapping = %v, want summary and assignee mapped", mapping)
	}

	r := rows[0]
	if r.Summary != "Login falla" {
		t.Errorf("summary = %q", r.Summary)
	}
	if r.Type != "bug" || r.Priority != "critical" {
		t.Errorf("type, priority = %q, %q; want bug, critical", r.Type, r.Priority)
	}
	if r.Status != defaultInProgressStatus {
		t.Errorf("status = %q, want %q", r.Status, defaultInProgressStatus)
	}
	if r.AssigneeEmail != "ana@example.com" {
		t.Errorf("assignee = %q, want the lowercased email", r.AssigneeEmail)
	}
	if r.ReporterEmail != "" {
		t.Errorf("reporter = %q, want empty: the reporter has no email", r.ReporterEmail)
	}
	if strings.Join(r.Labels, "|") != "web|backend|urgente" {
		t.Errorf("labels = %v", r.Labels)
	}
	if r.DueDate == nil || !r.DueDate.Equal(time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("due date = %v", r.DueDate)
	}
	for _, want := range []string{"Describe el error", "### Comentarios de origen", "Revisado", "### Adjuntos de origen", "captura.png"} {
		if !strings.Contains(r.Description, want) {
			t.Errorf("description misses %q: %q", want, r.Description)
		}
	}

	if !contains(warnings, colReporterOrig) || !contains(warnings, colParentOrig) {
		t.Errorf("warnings = %v, want the unmapped columns named", warnings)
	}
	if !contains(warnings, "«En curso» o «Hecho»") {
		t.Errorf("warnings = %v, want the status warning", warnings)
	}

	// Each row keeps its project and its source key in the unmapped columns.
	header := table.Header
	if got := table.Rows[0][indexOf(header, colProject)]; got != "App" {
		t.Errorf("project column = %q, want App", got)
	}
	if got := table.Rows[0][indexOf(header, colSourceKey)]; got != "APP-1" {
		t.Errorf("source key = %q, want APP-1", got)
	}
	if got := table.Rows[0][indexOf(header, colParentOrig)]; got != "APP-0 Épica" {
		t.Errorf("parent column = %q, want APP-0 Épica", got)
	}
	if got := table.Rows[0][indexOf(header, colAssigneeOrig)]; got != "Luis Sin Correo" {
		t.Errorf("assignee original = %q, want the assignee without email", got)
	}
}

func TestWorkspaceCSVKeepsUnknownValuesInUnmappedColumns(t *testing.T) {
	ws := external.Workspace{Projects: []external.Project{{
		Name: "Tablero",
		Issues: []external.Issue{
			{Ref: "T-1", Title: "Tarjeta", Type: "Feature Request", Priority: "Urgentissimo", Status: "Revisión"},
			{Ref: "T-2", Title: "", Type: "Tarea", Priority: "Media"},
		},
	}}}
	data, warnings, err := WorkspaceCSV(ws)
	if err != nil {
		t.Fatalf("WorkspaceCSV: %v", err)
	}
	table, _, rows, problems := importRows(t, data)
	for i, errs := range problems {
		if len(errs) > 0 {
			t.Fatalf("row %d has validation errors: %v", i+1, errs)
		}
	}
	if rows[0].Type != "" || rows[0].Priority != "" {
		t.Errorf("unknown type and priority must not be sent to the importer: %q, %q", rows[0].Type, rows[0].Priority)
	}
	if got := table.Rows[0][indexOf(table.Header, colTypeOrig)]; got != "Feature Request" {
		t.Errorf("type original = %q", got)
	}
	if rows[1].Summary != untitledTitle || rows[1].Type != "task" || rows[1].Priority != "medium" {
		t.Errorf("second row = %+v", rows[1])
	}
	for _, want := range []string{colTypeOrig, colPriorityOrig, "Sin título"} {
		if !contains(warnings, want) {
			t.Errorf("warnings = %v, want a note about %q", warnings, want)
		}
	}
}

func TestWorkspaceCSVLimitsTitlesDescriptionsAndLabels(t *testing.T) {
	labels := make([]string, 25)
	for i := range labels {
		labels[i] = "etiqueta-" + strings.Repeat("x", 60)
	}
	ws := external.Workspace{Projects: []external.Project{{
		Name: "Largo",
		Issues: []external.Issue{{
			Ref:         "L-1",
			Title:       strings.Repeat("á", MaxSummary+45),
			Description: strings.Repeat("a", MaxDescription+10),
			Labels:      labels,
		}},
	}}}
	data, warnings, err := WorkspaceCSV(ws)
	if err != nil {
		t.Fatalf("WorkspaceCSV: %v", err)
	}
	_, _, rows, problems := importRows(t, data)
	if len(problems[0]) > 0 {
		t.Fatalf("row has validation errors: %v", problems[0])
	}
	r := rows[0]
	if got := len([]rune(r.Summary)); got != MaxSummary {
		t.Errorf("summary length = %d, want %d", got, MaxSummary)
	}
	if got := len([]rune(r.Description)); got != MaxDescription {
		t.Errorf("description length = %d, want %d", got, MaxDescription)
	}
	if len(r.Labels) != MaxListItems {
		t.Errorf("labels = %d, want %d", len(r.Labels), MaxListItems)
	}
	if !contains(warnings, "superan 255 caracteres") || !contains(warnings, "etiquetas") {
		t.Errorf("warnings = %v", warnings)
	}
}

func TestWorkspaceCSVWithoutIssuesIsEmpty(t *testing.T) {
	data, _, err := WorkspaceCSV(external.Workspace{Projects: []external.Project{{Name: "Vacio"}}})
	if err != nil {
		t.Fatalf("WorkspaceCSV: %v", err)
	}
	if _, err := ParseCSV(data); !errors.Is(err, ErrEmptyFile) {
		t.Fatalf("ParseCSV err = %v, want ErrEmptyFile", err)
	}
}

func TestExternalSource(t *testing.T) {
	for name, want := range map[string]external.Source{
		"jira": external.SourceJira, "trello": external.SourceTrello, "linear": external.SourceLinear,
		"asana": external.SourceAsana, "clickup": external.SourceClickUp,
	} {
		got, ok := ExternalSource(name)
		if !ok || got != want {
			t.Errorf("ExternalSource(%q) = %q, %v", name, got, ok)
		}
	}
	for _, name := range []string{"", "csv", "excel", "Jira "} {
		if _, ok := ExternalSource(name); ok {
			t.Errorf("ExternalSource(%q) accepted an unknown source", name)
		}
	}
}

func indexOf(header []string, name string) int {
	for i, h := range header {
		if h == name {
			return i
		}
	}
	return -1
}
