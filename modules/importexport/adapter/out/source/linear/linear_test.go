package linear

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
	"github.com/jhonsferg/corelog/platform/apperror"
)

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func fixtureReader(t *testing.T, name string) io.Reader {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(data)
}

func parseFixture(t *testing.T, name string) external.Workspace {
	t.Helper()
	ws, err := Parse(fixtureReader(t, name))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return ws
}

func parseString(s string) (external.Workspace, error) {
	return Parse(strings.NewReader(s))
}

func at(y int, mo time.Month, d, h, mi, s int) *time.Time {
	t := time.Date(y, mo, d, h, mi, s, 0, time.UTC)
	return &t
}

func TestParseBasicExport(t *testing.T) {
	ws := parseFixture(t, "export_basic.csv")
	if ws.Source != external.SourceLinear {
		t.Errorf("source %q", ws.Source)
	}
	if len(ws.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", ws.Warnings)
	}
	if len(ws.Projects) != 2 {
		t.Fatalf("projects: %d", len(ws.Projects))
	}
	eng, des := ws.Projects[0], ws.Projects[1]
	if eng.Name != "Engineering" || eng.Key != "ENG" || des.Name != "Design" || des.Key != "DES" {
		t.Fatalf("projects: %+v / %+v", eng, des)
	}

	wantEngStatuses := []external.Status{
		{Name: "Todo", Category: external.CategoryTodo},
		{Name: "In Progress", Category: external.CategoryInProgress},
		{Name: "Done", Category: external.CategoryDone},
		{Name: "Duplicate", Category: external.CategoryDone},
	}
	if !reflect.DeepEqual(eng.Statuses, wantEngStatuses) {
		t.Errorf("engineering statuses:\n got %+v\nwant %+v", eng.Statuses, wantEngStatuses)
	}
	wantDesStatuses := []external.Status{
		{Name: "Backlog", Category: external.CategoryTodo},
		{Name: "In Review", Category: external.CategoryInProgress},
	}
	if !reflect.DeepEqual(des.Statuses, wantDesStatuses) {
		t.Errorf("design statuses: %+v", des.Statuses)
	}

	wantEng := []external.Issue{
		{
			Ref: "ENG-1", Title: "Set up the staging database",
			Description: "Create the schema, then seed it.\nKeep the script in the repo.",
			Priority:    "High", Status: "Todo", AssigneeRefs: []string{"Luis Prueba"}, ReporterRef: "Ana Ejemplo",
			Labels:  []string{"backend", "infra"},
			Created: at(2026, 1, 5, 9, 12, 0), Updated: at(2026, 1, 6, 10, 0, 0), Due: at(2026, 1, 31, 0, 0, 0),
		},
		{
			Ref: "ENG-2", ParentRef: "ENG-1", Title: "Review the login flow",
			Priority: "Medium", Status: "In Progress", AssigneeRefs: []string{"Luis Prueba"}, ReporterRef: "Luis Prueba",
			Labels:  []string{"frontend"},
			Created: at(2026, 1, 6, 11, 30, 0), Updated: at(2026, 1, 8, 16, 45, 10),
		},
		{
			Ref: "ENG-3", Title: "Remove the old cache",
			Priority: "No priority", Status: "Done", ReporterRef: "Ana Ejemplo",
			Labels:  []string{"backend"},
			Created: at(2026, 1, 2, 8, 0, 0), Updated: at(2026, 1, 9, 12, 0, 0),
		},
		{
			Ref: "ENG-4", Title: "Duplicate of ENG-3",
			Priority: "Low", Status: "Duplicate", ReporterRef: "Ana Ejemplo",
			Created: at(2026, 1, 3, 8, 0, 0), Updated: at(2026, 1, 4, 8, 0, 0),
		},
	}
	if !reflect.DeepEqual(eng.Issues, wantEng) {
		t.Errorf("engineering issues:\n got %+v\nwant %+v", eng.Issues, wantEng)
	}

	wantDes := []external.Issue{
		{
			Ref: "DES-1", Title: "Pick the new icon set",
			Description: `Compare two sets, with "rounded" corners.`,
			Priority:    "Urgent", Status: "Backlog", AssigneeRefs: []string{"Marta Demo"}, ReporterRef: "Marta Demo",
			Labels:  []string{"design"},
			Created: at(2026, 1, 10, 14, 0, 0), Updated: at(2026, 1, 10, 14, 0, 0), Due: at(2026, 2, 1, 0, 0, 0),
		},
		{
			Ref: "DES-2", ParentRef: "DES-1", Title: "Review the onboarding screens",
			Priority: "High", Status: "In Review", AssigneeRefs: []string{"Marta Demo"}, ReporterRef: "Marta Demo",
			Labels:  []string{"design", "ux"},
			Created: at(2026, 1, 11, 9, 0, 0), Updated: at(2026, 1, 12, 9, 0, 0),
		},
	}
	if !reflect.DeepEqual(des.Issues, wantDes) {
		t.Errorf("design issues:\n got %+v\nwant %+v", des.Issues, wantDes)
	}

	wantUsers := []external.User{
		{Ref: "Ana Ejemplo", Name: "Ana Ejemplo"},
		{Ref: "Luis Prueba", Name: "Luis Prueba"},
		{Ref: "Marta Demo", Name: "Marta Demo"},
	}
	if !reflect.DeepEqual(ws.Users, wantUsers) {
		t.Errorf("users: %+v", ws.Users)
	}
}

func TestParseRejectedRows(t *testing.T) {
	ws := parseFixture(t, "export_rejected_rows.csv")
	if len(ws.Projects) != 1 || ws.Projects[0].Key != "OPS" {
		t.Fatalf("projects: %+v", ws.Projects)
	}
	p := ws.Projects[0]

	var labels []string
	for i := 0; i < domain.MaxListItems; i++ {
		labels = append(labels, string(rune('a'+i)))
	}
	wantIssues := []external.Issue{
		{
			Ref: "OPS-1", Title: "Rotate the backup key", Priority: "High", Status: "Todo",
			ReporterRef: "Ana Ejemplo", Labels: labels,
		},
		{
			Ref: "OPS-5", Title: "Pending vendor review", Priority: "Low", Status: "Waiting for vendor",
		},
	}
	if !reflect.DeepEqual(p.Issues, wantIssues) {
		t.Errorf("issues:\n got %+v\nwant %+v", p.Issues, wantIssues)
	}
	wantStatuses := []external.Status{
		{Name: "Todo", Category: external.CategoryTodo},
		{Name: "Waiting for vendor", Category: external.CategoryTodo},
	}
	if !reflect.DeepEqual(p.Statuses, wantStatuses) {
		t.Errorf("statuses: %+v", p.Statuses)
	}

	wantWarnings := []string{
		"OPS-1: mas de 20 etiquetas, se descartan las demas",
		"OPS-1: fecha no valida en Created, se deja vacia",
		"OPS-1: fecha no valida en Updated, se deja vacia",
		"fila 2: falta el ID, fila omitida",
		"OPS-1: el ID aparece mas de una vez, fila omitida",
		"OPS-2: falta el equipo, fila omitida",
		"OPS-3: falta el titulo, fila omitida",
		"OPS-4: falta el estado, fila omitida",
		`equipo Operations: estado desconocido "Waiting for vendor", se trata como pendiente`,
		"OPS-5: la incidencia es su propio padre, se ignora",
	}
	if !reflect.DeepEqual(ws.Warnings, wantWarnings) {
		t.Errorf("warnings:\n got %q\nwant %q", ws.Warnings, wantWarnings)
	}
}

func TestParseMissingRequiredColumn(t *testing.T) {
	_, err := Parse(fixtureReader(t, "export_missing_status.csv"))
	if err == nil {
		t.Fatal("expected an error")
	}
	if code := apperror.CodeOf(err); code != "import.linear_missing_column" {
		t.Errorf("code %q: %v", code, err)
	}
	if !strings.Contains(err.Error(), "Status") && !strings.Contains(err.Error(), "status") {
		t.Errorf("message does not name the column: %v", err)
	}
}

func TestParseFileLevelErrors(t *testing.T) {
	const header = "ID,Team,Title,Status\n"
	manyColumns := "ID,Team,Title,Status" + strings.Repeat(",x", domain.MaxColumns-3) + "\n"
	var manyRows strings.Builder
	manyRows.WriteString(header)
	for i := 0; i <= domain.MaxRows; i++ {
		fmt.Fprintf(&manyRows, "ENG-%d,Eng,Title %d,Todo\n", i+1, i)
	}
	cases := []struct {
		name string
		r    io.Reader
		want error
	}{
		{"nil reader", nil, domain.ErrBadCSV},
		{"failing reader", errReader{}, domain.ErrBadCSV},
		{"file over the size limit", strings.NewReader(strings.Repeat("a", domain.MaxFileBytes+1)), domain.ErrFileTooLarge},
		{"invalid UTF-8", strings.NewReader(header + "ENG-1,Eng,\xff,Todo\n"), domain.ErrNotUTF8},
		{"empty file", strings.NewReader(""), domain.ErrEmptyFile},
		{"header only", strings.NewReader(header), domain.ErrEmptyFile},
		{"too many rows", strings.NewReader(manyRows.String()), domain.ErrTooManyRows},
		{"too many columns", strings.NewReader(manyColumns + "ENG-1\n"), domain.ErrBadCSV},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse(c.r)
			if !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestParseFieldLimits(t *testing.T) {
	const header = "ID,Team,Title,Description,Status,Labels\n"
	row := func(title, description, labels string) string {
		return "ENG-1,Eng," + title + "," + description + ",Todo,\"" + labels + "\"\n"
	}
	ascii := func(n int) string { return strings.Repeat("x", n) }
	labelsOf := func(n, size int) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = ascii(size)
		}
		return strings.Join(parts, ",")
	}
	cases := []struct {
		name         string
		in           string
		wantIssues   int
		wantWarnings int
	}{
		{"title at the limit", header + row(ascii(domain.MaxSummary), "", ""), 1, 0},
		{"title over the limit", header + row(ascii(domain.MaxSummary+1), "", ""), 0, 1},
		{"title limit counts runes", header + row(strings.Repeat("ñ", domain.MaxSummary), "", ""), 1, 0},
		{"description at the limit", header + row("T", ascii(domain.MaxDescription), ""), 1, 0},
		{"description over the limit", header + row("T", ascii(domain.MaxDescription+1), ""), 0, 1},
		{"label at the limit", header + row("T", "", ascii(domain.MaxListItemLen)), 1, 0},
		{"label over the limit", header + row("T", "", ascii(domain.MaxListItemLen+1)), 1, 1},
		{"labels at the item limit", header + row("T", "", labelsOf(domain.MaxListItems, 3)), 1, 0},
		{"labels over the item limit", header + row("T", "", labelsOf(domain.MaxListItems+1, 3)), 1, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ws, err := parseString(c.in)
			if err != nil {
				t.Fatal(err)
			}
			got := 0
			for _, p := range ws.Projects {
				got += len(p.Issues)
			}
			if c.wantIssues != got {
				t.Errorf("issues: got %d, want %d", got, c.wantIssues)
			}
			if got := len(ws.Warnings); c.wantWarnings != got {
				t.Errorf("warnings: got %d, want %d (%v)", got, c.wantWarnings, ws.Warnings)
			}
		})
	}
}

func TestParseWarningsAreCapped(t *testing.T) {
	var b strings.Builder
	b.WriteString("ID,Team,Title,Status\n")
	rows := domain.MaxErrorReports + 500
	for i := 0; i < rows; i++ {
		b.WriteString(",Eng,Title,Todo\n")
	}
	ws, err := parseString(b.String())
	if err != nil {
		t.Fatal(err)
	}
	if len(ws.Warnings) != domain.MaxErrorReports+1 {
		t.Fatalf("warnings: %d", len(ws.Warnings))
	}
	if last := ws.Warnings[len(ws.Warnings)-1]; last != "se omitieron 500 avisos mas" {
		t.Errorf("last warning %q", last)
	}
}

func TestParseKeysUsersAndTimestamps(t *testing.T) {
	const in = "\xEF\xBB\xBFID,Team,Title,Status,Creator,Assignee,Created,Updated,Due Date,Parent issue\n" +
		"ABC-7,Eng,Zoned,Todo,ana@example.com,Luis Prueba,2026-01-05T10:00:00+02:00,2026-01-05 10:00:00 +0200,2026-01-05,\n" +
		"NODASH,Eng,Plain,Todo,ana@example.com,,,,,\n"
	ws, err := parseString(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(ws.Projects) != 1 {
		t.Fatalf("projects: %d", len(ws.Projects))
	}
	p := ws.Projects[0]
	if p.Key != "ABC" {
		t.Errorf("key %q: the first issue of the team sets it", p.Key)
	}
	first, second := p.Issues[0], p.Issues[1]
	if first.Created == nil || !first.Created.Equal(*at(2026, 1, 5, 8, 0, 0)) {
		t.Errorf("RFC3339 with offset not converted to UTC: %v", first.Created)
	}
	if first.Updated == nil || !first.Updated.Equal(*at(2026, 1, 5, 8, 0, 0)) {
		t.Errorf("layout with offset not converted to UTC: %v", first.Updated)
	}
	if first.Due == nil || !first.Due.Equal(*at(2026, 1, 5, 0, 0, 0)) {
		t.Errorf("due date: %v", first.Due)
	}
	if second.Created != nil || second.Due != nil || second.AssigneeRefs != nil {
		t.Errorf("empty cells must stay empty: %+v", second)
	}
	wantUsers := []external.User{
		{Ref: "ana@example.com", Name: "ana@example.com", Email: "ana@example.com"},
		{Ref: "Luis Prueba", Name: "Luis Prueba"},
	}
	if !reflect.DeepEqual(ws.Users, wantUsers) {
		t.Errorf("users: %+v", ws.Users)
	}

	var keyless strings.Builder
	keyless.WriteString("ID,Team,Title,Status\nNODASH,Eng,Plain,Todo\n")
	ws, err = parseString(keyless.String())
	if err != nil {
		t.Fatal(err)
	}
	if ws.Projects[0].Key != "" {
		t.Errorf("an ID without a dash has no key: %q", ws.Projects[0].Key)
	}
}

func TestParseInvalidDateKeepsIssue(t *testing.T) {
	ws, err := parseString("ID,Team,Title,Status,Parent issue,Created\nENG-2,Eng,T,Todo,ENG-1,2026-02-30\n")
	if err != nil {
		t.Fatal(err)
	}
	issue := ws.Projects[0].Issues[0]
	if issue.ParentRef != "ENG-1" || issue.Created != nil {
		t.Errorf("parent %q created %v", issue.ParentRef, issue.Created)
	}
	if want := []string{"ENG-2: fecha no valida en Created, se deja vacia"}; !reflect.DeepEqual(ws.Warnings, want) {
		t.Errorf("warnings: %v", ws.Warnings)
	}
}

func TestCategoryOf(t *testing.T) {
	cases := map[string]struct {
		want  external.StatusCategory
		known bool
	}{
		"Backlog":        {external.CategoryTodo, true},
		"  In Progress ": {external.CategoryInProgress, true},
		"Done":           {external.CategoryDone, true},
		"Canceled":       {external.CategoryDone, true},
		"Duplicate":      {external.CategoryDone, true},
		"En curso":       {external.CategoryInProgress, true},
		"Waiting":        {external.CategoryTodo, false},
	}
	for name, c := range cases {
		got, known := categoryOf(name)
		if got != c.want || known != c.known {
			t.Errorf("categoryOf(%q) = %q, %v; want %q, %v", name, got, known, c.want, c.known)
		}
	}
}

func TestOrderStatusesKeepsFirstSeenInsideCategory(t *testing.T) {
	in := []external.Status{
		{Name: "Done", Category: external.CategoryDone},
		{Name: "Review", Category: external.CategoryInProgress},
		{Name: "Todo", Category: external.CategoryTodo},
		{Name: "Started", Category: external.CategoryInProgress},
	}
	want := []external.Status{
		{Name: "Todo", Category: external.CategoryTodo},
		{Name: "Review", Category: external.CategoryInProgress},
		{Name: "Started", Category: external.CategoryInProgress},
		{Name: "Done", Category: external.CategoryDone},
	}
	if got := orderStatuses(in); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}
