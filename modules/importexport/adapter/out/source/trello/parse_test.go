package trello

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"
	"unicode/utf8"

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

func day(y int, m time.Month, d int) *time.Time {
	t := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return &t
}

func TestParseFixture(t *testing.T) {
	f, err := os.Open("testdata/board.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	ws, err := Parse(f)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if ws.Source != external.SourceTrello || len(ws.Projects) != 1 {
		t.Fatalf("source %q, %d projects", ws.Source, len(ws.Projects))
	}
	p := ws.Projects[0]
	if p.Name != "Sample board" || p.Description != "Invented board for tests." || p.Key != "" {
		t.Errorf("project = %+v", p)
	}
	wantStatuses := []external.Status{
		{Name: "To do", Category: external.CategoryTodo},
		{Name: "Doing", Category: external.CategoryInProgress},
		{Name: "Done", Category: external.CategoryDone},
	}
	if !reflect.DeepEqual(p.Statuses, wantStatuses) {
		t.Errorf("statuses = %+v", p.Statuses)
	}
	if len(p.Issues) != 3 {
		t.Fatalf("issues = %d, want 3", len(p.Issues))
	}

	first := p.Issues[0]
	if first.Ref != "650000000000000000000e01" || first.Title != "Login page" || first.Status != "To do" {
		t.Errorf("first issue = %+v", first)
	}
	wantDesc := "Build the login form.\n\n**Form**\n\n- [ ] Password field\n- [x] Email field"
	if first.Description != wantDesc {
		t.Errorf("description = %q", first.Description)
	}
	if !reflect.DeepEqual(first.AssigneeRefs, []string{"650000000000000000000c01"}) {
		t.Errorf("assignees = %v", first.AssigneeRefs)
	}
	if !reflect.DeepEqual(first.Labels, []string{"bug", "blue"}) {
		t.Errorf("labels = %v", first.Labels)
	}
	if !reflect.DeepEqual(first.Due, day(2027, time.January, 15)) || !reflect.DeepEqual(first.Start, day(2027, time.January, 10)) {
		t.Errorf("due %v start %v", first.Due, first.Start)
	}
	if first.Created == nil || !first.Created.Equal(time.Unix(0x65000000, 0)) {
		t.Errorf("created = %v", first.Created)
	}
	wantUpdated := time.Date(2027, time.January, 2, 9, 30, 0, 0, time.UTC)
	if first.Updated == nil || !first.Updated.Equal(wantUpdated) {
		t.Errorf("updated = %v", first.Updated)
	}
	if len(first.Comments) != 2 || first.Comments[0].Body != "First draft" || first.Comments[1].Body != "Looks good" {
		t.Errorf("comments = %+v", first.Comments)
	}
	if first.Comments[0].AuthorRef != "650000000000000000000c01" {
		t.Errorf("first comment author = %q", first.Comments[0].AuthorRef)
	}
	wantAtt := []external.Attachment{
		{Name: "spec.pdf", URL: "https://example.invalid/spec.pdf"},
		{Name: "mockup.png", URL: "https://example.invalid/mockup.png"},
	}
	if !reflect.DeepEqual(first.Attachments, wantAtt) {
		t.Errorf("attachments = %+v", first.Attachments)
	}

	second := p.Issues[1]
	if second.Title != "API tokens" || second.Status != "Doing" || second.Due != nil || second.Description != "" {
		t.Errorf("second issue = %+v", second)
	}
	if !reflect.DeepEqual(second.Labels, []string{"backend"}) {
		t.Errorf("second labels = %v", second.Labels)
	}
	if len(second.Comments) != 1 || second.Comments[0].Body != "Ship it" || second.Comments[0].AuthorRef != "650000000000000000000c09" {
		t.Errorf("second comments = %+v", second.Comments)
	}

	third := p.Issues[2]
	if third.Title != "Done task" || third.Status != "Done" || !reflect.DeepEqual(third.Due, day(2027, time.January, 20)) {
		t.Errorf("third issue = %+v", third)
	}

	wantUsers := []external.User{
		{Ref: "650000000000000000000c01", Name: "Ana Example"},
		{Ref: "650000000000000000000c02", Name: "Ben Example"},
		{Ref: "650000000000000000000c09", Name: "Dee Example"},
	}
	if !reflect.DeepEqual(ws.Users, wantUsers) {
		t.Errorf("users = %+v", ws.Users)
	}
	wantWarnings := []string{
		"listas archivadas omitidas: 1",
		"tarjetas archivadas omitidas: 2",
		"tarjetas sin nombre omitidas: 1",
		"tarjetas en listas inexistentes omitidas: 1",
	}
	if !reflect.DeepEqual(ws.Warnings, wantWarnings) {
		t.Errorf("warnings = %q", ws.Warnings)
	}
}

func TestParseLimitsAndInvalidInput(t *testing.T) {
	lists := func(n int) string {
		var sb strings.Builder
		sb.WriteString(`{"lists":[`)
		for i := 0; i < n; i++ {
			if i > 0 {
				sb.WriteByte(',')
			}
			fmt.Fprintf(&sb, `{"id":"l%d","name":"L%d","pos":%d}`, i, i, i)
		}
		sb.WriteString(`],"cards":[]}`)
		return sb.String()
	}
	cards := func(n int) string {
		var sb strings.Builder
		sb.WriteString(`{"lists":[{"id":"l","name":"L","pos":1}],"cards":[`)
		for i := 0; i < n; i++ {
			if i > 0 {
				sb.WriteByte(',')
			}
			fmt.Fprintf(&sb, `{"id":"c%d","name":"C","idList":"l"}`, i)
		}
		sb.WriteString(`]}`)
		return sb.String()
	}
	cases := []struct {
		name string
		in   string
		want error
	}{
		{"invalid json", "{", ErrInvalidExport},
		{"array instead of object", "[]", ErrInvalidExport},
		{"no lists or cards", "{}", ErrInvalidExport},
		{"wrong field type", `{"lists":"x"}`, ErrInvalidExport},
		{"100 open lists", lists(100), nil},
		{"101 open lists", lists(101), ErrTooManyStatuses},
		{"too many cards", cards(domain.MaxRows + 1), domain.ErrTooManyRows},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tc.in))
			if !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}

	big := strings.NewReader(strings.Repeat(" ", domain.MaxFileBytes+1))
	if _, err := Parse(big); !errors.Is(err, domain.ErrFileTooLarge) {
		t.Errorf("oversized input: err = %v", err)
	}

	boom := errors.New("boom")
	if _, err := Parse(iotest.ErrReader(boom)); !errors.Is(err, boom) {
		t.Errorf("reader error not wrapped: %v", err)
	}
}

func TestParseEmptyBoard(t *testing.T) {
	ws := parseString(t, `{"lists":[],"cards":[]}`)
	if len(ws.Projects) != 1 || len(ws.Projects[0].Statuses) != 0 || len(ws.Projects[0].Issues) != 0 {
		t.Errorf("workspace = %+v", ws)
	}
	if len(ws.Warnings) != 0 || len(ws.Users) != 0 {
		t.Errorf("warnings %v users %v", ws.Warnings, ws.Users)
	}
}

func TestParseEdgeCases(t *testing.T) {
	long := strings.Repeat("a", 300)
	oneList := `"lists":[{"id":"l1","name":"To do","pos":1}]`
	oneCard := `{"id":"c1","name":"Card","idList":"l1"}`
	cases := []struct {
		name    string
		in      string
		check   func(t *testing.T, ws external.Workspace)
		warning string
	}{
		{
			name:    "long title is cut to 255 runes",
			in:      `{` + oneList + `,"cards":[{"id":"c1","name":"` + long + `","idList":"l1"}]}`,
			check:   func(t *testing.T, ws external.Workspace) { t.Helper(); checkTitleRunes(t, ws, 255) },
			warning: "titulos truncados a 255 caracteres: 1",
		},
		{
			name: "long description is cut",
			in: `{` + oneList + `,"cards":[{"id":"c1","name":"Card","desc":"` +
				strings.Repeat("d", domain.MaxDescription+1) + `","idList":"l1"}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				if n := utf8.RuneCountInString(ws.Projects[0].Issues[0].Description); n != domain.MaxDescription {
					t.Errorf("description runes = %d", n)
				}
			},
			warning: "descripciones truncadas a 100000 caracteres: 1",
		},
		{
			name:    "unreadable due date is skipped",
			in:      `{` + oneList + `,"cards":[{"id":"c1","name":"Card","idList":"l1","due":"someday"}]}`,
			check:   func(t *testing.T, ws external.Workspace) { t.Helper(); checkDue(t, ws, nil) },
			warning: "fechas no validas omitidas: 1",
		},
		{
			name:  "due uses the UTC calendar day",
			in:    `{` + oneList + `,"cards":[{"id":"c1","name":"Card","idList":"l1","due":"2027-01-15T23:30:00-05:00"}]}`,
			check: func(t *testing.T, ws external.Workspace) { t.Helper(); checkDue(t, ws, day(2027, time.January, 16)) },
		},
		{
			name:    "duplicate cards are counted",
			in:      `{` + oneList + `,"cards":[` + oneCard + `,` + oneCard + `]}`,
			check:   func(t *testing.T, ws external.Workspace) { t.Helper(); checkIssueCount(t, ws, 1) },
			warning: "tarjetas duplicadas omitidas: 1",
		},
		{
			name:    "card without id is skipped",
			in:      `{` + oneList + `,"cards":[{"name":"Card","idList":"l1"}]}`,
			check:   func(t *testing.T, ws external.Workspace) { t.Helper(); checkIssueCount(t, ws, 0) },
			warning: "tarjetas sin identificador omitidas: 1",
		},
		{
			name:    "card on an unknown list is skipped",
			in:      `{` + oneList + `,"cards":[{"id":"c1","name":"Card","idList":""}]}`,
			check:   func(t *testing.T, ws external.Workspace) { t.Helper(); checkIssueCount(t, ws, 0) },
			warning: "tarjetas en listas inexistentes omitidas: 1",
		},
		{
			name:    "unknown member is dropped",
			in:      `{` + oneList + `,"members":[{"id":"m1","fullName":"First"}],"cards":[{"id":"c1","name":"Card","idList":"l1","idMembers":["zz","m1","m1"]}]}`,
			check:   func(t *testing.T, ws external.Workspace) { t.Helper(); checkAssignees(t, ws, []string{"m1"}) },
			warning: "referencias a miembros desconocidos omitidas: 1",
		},
		{
			name: "labels are capped at twenty",
			in:   `{` + labelsList(21) + `,` + oneList + `,"cards":[{"id":"c1","name":"Card","idList":"l1","idLabels":[` + labelIDs(21) + `]}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				if n := len(ws.Projects[0].Issues[0].Labels); n != domain.MaxListItems {
					t.Errorf("labels = %d", n)
				}
			},
			warning: "etiquetas omitidas por el maximo de 20 por tarjeta: 1",
		},
		{
			name: "long label is cut to fifty runes",
			in: `{"labels":[{"id":"d1","name":"` + strings.Repeat("b", 60) + `"}],` + oneList +
				`,"cards":[{"id":"c1","name":"Card","idList":"l1","idLabels":["d1"]}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				if got := ws.Projects[0].Issues[0].Labels; len(got) != 1 || utf8.RuneCountInString(got[0]) != domain.MaxListItemLen {
					t.Errorf("labels = %v", got)
				}
			},
			warning: "etiquetas truncadas a 50 caracteres: 1",
		},
		{
			name: "unnamed list falls back to a default status name",
			in:   `{"lists":[{"id":"l1","name":"","pos":1}],"cards":[{"id":"c1","name":"Card","idList":"l1"}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				if ws.Projects[0].Statuses[0].Name != "Lista sin nombre" || ws.Projects[0].Issues[0].Status != "Lista sin nombre" {
					t.Errorf("statuses = %+v", ws.Projects[0].Statuses)
				}
			},
		},
		{
			name: "single list is a to do status",
			in:   `{` + oneList + `,"cards":[]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				if got := ws.Projects[0].Statuses[0].Category; got != external.CategoryTodo {
					t.Errorf("category = %q", got)
				}
			},
		},
		{
			name:    "duplicate list is ignored",
			in:      `{"lists":[{"id":"l1","name":"A","pos":1},{"id":"l1","name":"B","pos":2}],"cards":[]}`,
			check:   func(t *testing.T, ws external.Workspace) { t.Helper(); checkStatusCount(t, ws, 1) },
			warning: "listas duplicadas omitidas: 1",
		},
		{
			name:  "list without id is ignored",
			in:    `{"lists":[{"name":"A","pos":1}],"cards":[]}`,
			check: func(t *testing.T, ws external.Workspace) { t.Helper(); checkStatusCount(t, ws, 0) },
		},
		{
			name: "control characters are removed from titles",
			in:   `{` + oneList + `,"cards":[{"id":"c1","name":"Pay\u0007   now","idList":"l1"}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				if got := ws.Projects[0].Issues[0].Title; got != "Pay now" {
					t.Errorf("title = %q", got)
				}
			},
		},
		{
			name: "checklists render as task lists",
			in: `{` + oneList + `,"cards":[{"id":"c1","name":"Card","idList":"l1"}],` +
				`"checklists":[` +
				`{"id":"k1","idCard":"c1","name":"","checkItems":[{"name":"two\nlines","state":"complete","pos":1},{"name":"  ","state":"incomplete","pos":2}]},` +
				`{"id":"k2","idCard":"c1","name":"Empty","checkItems":[{"name":"","pos":1}]},` +
				`{"id":"k3","idCard":"zz","name":"Orphan","checkItems":[{"name":"x","pos":1}]}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				if got := ws.Projects[0].Issues[0].Description; got != "**Checklist**\n\n- [x] two lines" {
					t.Errorf("description = %q", got)
				}
			},
		},
		{
			name: "comments without card, on unknown cards or blank are ignored; bad date is counted",
			in: `{` + oneList + `,"cards":[` + oneCard + `],"actions":[` +
				`{"type":"commentCard","data":{"text":"no card"}},` +
				`{"type":"commentCard","data":{"text":"unknown","card":{"id":"zz"}}},` +
				`{"type":"commentCard","date":"not a date","idMemberCreator":"m9","data":{"text":"kept","card":{"id":"c1"}}}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				cs := ws.Projects[0].Issues[0].Comments
				if len(cs) != 1 || cs[0].Body != "kept" || cs[0].Created != nil || cs[0].AuthorRef != "m9" {
					t.Errorf("comments = %+v", cs)
				}
			},
			warning: "fechas no validas omitidas: 1",
		},
		{
			name: "attachments without name and URL are dropped",
			in: `{` + oneList + `,"cards":[` + oneCard + `],"attachments":[` +
				`{"id":"a1","name":"","url":"","idCard":"c1"},` +
				`{"id":"a2","name":"","url":"https://x.invalid/f","idCard":"c1"},` +
				`{"id":"a3","name":"doc","url":"","idCard":"zz"}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				want := []external.Attachment{{URL: "https://x.invalid/f"}}
				if got := ws.Projects[0].Issues[0].Attachments; !reflect.DeepEqual(got, want) {
					t.Errorf("attachments = %+v", got)
				}
			},
		},
		{
			name: "members without id or duplicated are ignored; unnamed authors use their id",
			in: `{` + oneList + `,"members":[{"id":"","fullName":"Nobody"},{"id":"m1","fullName":"First"},{"id":"m1","fullName":"Second"}],` +
				`"cards":[{"id":"c1","name":"Card","idList":"l1","idMembers":["m1"]}],` +
				`"actions":[{"type":"commentCard","idMemberCreator":"m2","data":{"text":"hi","card":{"id":"c1"}}}]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				want := []external.User{{Ref: "m1", Name: "First"}, {Ref: "m2", Name: "m2"}}
				if !reflect.DeepEqual(ws.Users, want) {
					t.Errorf("users = %+v", ws.Users)
				}
			},
		},
		{
			name: "missing board name gets a default",
			in:   `{"lists":[],"cards":[]}`,
			check: func(t *testing.T, ws external.Workspace) {
				t.Helper()
				if got := ws.Projects[0].Name; got != "Tablero sin nombre" {
					t.Errorf("name = %q", got)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ws := parseString(t, tc.in)
			if tc.check != nil {
				tc.check(t, ws)
			}
			if tc.warning != "" && !slices.Contains(ws.Warnings, tc.warning) {
				t.Errorf("warnings = %q, want %q", ws.Warnings, tc.warning)
			}
		})
	}
}

func labelsList(n int) string {
	var sb strings.Builder
	sb.WriteString(`"labels":[`)
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, `{"id":"d%d","name":"label %d","color":"red"}`, i, i)
	}
	sb.WriteString(`]`)
	return sb.String()
}

func labelIDs(n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = fmt.Sprintf(`"d%d"`, i)
	}
	return strings.Join(parts, ",")
}

func checkTitleRunes(t *testing.T, ws external.Workspace, want int) {
	t.Helper()
	if n := utf8.RuneCountInString(ws.Projects[0].Issues[0].Title); n != want {
		t.Errorf("title runes = %d, want %d", n, want)
	}
}

func checkDue(t *testing.T, ws external.Workspace, want *time.Time) {
	t.Helper()
	got := ws.Projects[0].Issues[0].Due
	if (got == nil) != (want == nil) || (got != nil && !got.Equal(*want)) {
		t.Errorf("due = %v, want %v", got, want)
	}
}

func checkIssueCount(t *testing.T, ws external.Workspace, want int) {
	t.Helper()
	if n := len(ws.Projects[0].Issues); n != want {
		t.Errorf("issues = %d, want %d", n, want)
	}
}

func checkStatusCount(t *testing.T, ws external.Workspace, want int) {
	t.Helper()
	if n := len(ws.Projects[0].Statuses); n != want {
		t.Errorf("statuses = %d, want %d", n, want)
	}
}

func checkAssignees(t *testing.T, ws external.Workspace, want []string) {
	t.Helper()
	if got := ws.Projects[0].Issues[0].AssigneeRefs; !reflect.DeepEqual(got, want) {
		t.Errorf("assignees = %v, want %v", got, want)
	}
}

func TestObjectIDTime(t *testing.T) {
	got := objectIDTime("650000000000000000000e01")
	if got == nil || !got.Equal(time.Unix(0x65000000, 0)) {
		t.Errorf("objectIDTime = %v", got)
	}
	for _, id := range []string{"", "short", "zz0000000000000000000000"} {
		if objectIDTime(id) != nil {
			t.Errorf("objectIDTime(%q) != nil", id)
		}
	}
}

func TestTruncateAndClean(t *testing.T) {
	if s, cut := truncate("héllo", 3); s != "hél" || !cut {
		t.Errorf("truncate = %q %v", s, cut)
	}
	if s, cut := truncate("ok", 3); s != "ok" || cut {
		t.Errorf("truncate short = %q %v", s, cut)
	}
	if got := oneLine("  a \t b\n c  "); got != "a b c" {
		t.Errorf("oneLine = %q", got)
	}
}
