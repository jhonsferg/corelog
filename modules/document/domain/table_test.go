package domain

import (
	"strings"
	"testing"

	"github.com/jhonsferg/corelog/platform/apperror"
)

func fields(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	var out []string
	for _, d := range apperror.DetailsOf(err) {
		out = append(out, d.Field)
	}
	return out
}

func TestTableValidate(t *testing.T) {
	l := Limits{MaxBodyBytes: 1, MaxRows: 2, MaxColumns: 2, MaxCellRunes: 3}
	tests := []struct {
		name  string
		table Table
		want  []string
	}{
		{"valid", Table{Columns: []string{"a", "b"}, Rows: [][]string{{"1", "2"}}}, nil},
		{"no columns", Table{}, []string{"columns"}},
		{"too many columns", Table{Columns: []string{"a", "b", "c"}}, []string{"columns"}},
		{"blank header", Table{Columns: []string{" "}}, []string{"columns[0]"}},
		{"long header", Table{Columns: []string{"abcd"}}, []string{"columns[0]"}},
		{"too many rows", Table{Columns: []string{"a"}, Rows: [][]string{{"1"}, {"2"}, {"3"}}}, []string{"rows"}},
		{"short row", Table{Columns: []string{"a", "b"}, Rows: [][]string{{"1"}}}, []string{"rows[0]"}},
		{"long cell", Table{Columns: []string{"a"}, Rows: [][]string{{"abcd"}}}, []string{"rows[0][0]"}},
		{"long title", Table{Title: "abcd", Columns: []string{"a"}}, []string{"title"}},
		{"all reported together", Table{Title: "abcd", Columns: []string{"a"}, Rows: [][]string{{"1", "2"}}},
			[]string{"title", "rows[0]"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fields(t, tt.table.Validate(l))
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("fields = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTemplate(t *testing.T) {
	if got, err := ParseTemplate("table-report"); err != nil || got != TemplateTableReport {
		t.Fatalf("ParseTemplate(table-report) = %v, %v", got, err)
	}
	for _, raw := range []string{"", "sales-listing", "TABLE-REPORT"} {
		if _, err := ParseTemplate(raw); err == nil {
			t.Fatalf("ParseTemplate(%q) accepted an unknown template", raw)
		}
	}
}

func TestSafeFileName(t *testing.T) {
	tests := map[string]string{
		"Ventas de noviembre":   "Ventas-de-noviembre",
		"../../etc/passwd":      "etcpasswd",
		`a"b\c:d*e`:             "abcde",
		"  --Informe__2026--  ": "Informe-2026",
		"Año Fiscal":            "Año-Fiscal",
		"***":                   "documento",
		"":                      "documento",
	}
	for in, want := range tests {
		if got := SafeFileName(in, "documento"); got != want {
			t.Errorf("SafeFileName(%q) = %q, want %q", in, got, want)
		}
	}
	long := SafeFileName(strings.Repeat("a", 200), "documento")
	if len(long) != maxFileNameRunes {
		t.Errorf("long name has %d runes, want %d", len(long), maxFileNameRunes)
	}
}
