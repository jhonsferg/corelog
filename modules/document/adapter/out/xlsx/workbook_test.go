package xlsx

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/jhonsferg/corelog/modules/document/domain"
)

func open(t *testing.T, data []byte) *excelize.File {
	t.Helper()
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("OpenReader: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func TestRenderWorkbookHoldsTheTable(t *testing.T) {
	out, err := NewWorkbook().Render(domain.Table{
		Title:   "Inventario",
		Columns: []string{"Código", "Descripción"},
		Rows:    [][]string{{"A-1", "Silla"}, {"B-2", "Mesa ñandú"}},
	})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	f := open(t, out)
	rows, err := f.GetRows("Inventario")
	if err != nil {
		t.Fatalf("GetRows: %v", err)
	}
	want := [][]string{{"Código", "Descripción"}, {"A-1", "Silla"}, {"B-2", "Mesa ñandú"}}
	if len(rows) != len(want) {
		t.Fatalf("rows = %v, want %v", rows, want)
	}
	for i := range want {
		for j := range want[i] {
			if rows[i][j] != want[i][j] {
				t.Errorf("cell [%d][%d] = %q, want %q", i, j, rows[i][j], want[i][j])
			}
		}
	}
}

func TestRenderWorkbookNeverWritesFormulas(t *testing.T) {
	payloads := []string{"=1+1", "+SUM(A1)", "-2+3", "@cmd", `=HYPERLINK("http://x")`}
	out, err := NewWorkbook().Render(domain.Table{Columns: []string{"v"}, Rows: func() [][]string {
		rows := make([][]string, len(payloads))
		for i, p := range payloads {
			rows[i] = []string{p}
		}
		return rows
	}()})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	f := open(t, out)
	sheet := f.GetSheetName(0)
	for i, p := range payloads {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		formula, err := f.GetCellFormula(sheet, cell)
		if err != nil {
			t.Fatalf("GetCellFormula: %v", err)
		}
		if formula != "" {
			t.Errorf("cell %s holds formula %q", cell, formula)
		}
		value, _ := f.GetCellValue(sheet, cell)
		if value != p {
			t.Errorf("cell %s = %q, want the text %q", cell, value, p)
		}
	}
}

func TestSheetName(t *testing.T) {
	tests := map[string]string{
		"":                "Datos",
		"Ventas: 2026/11": "Ventas 202611",
		"'quoted'":        "quoted",
		"0123456789012345678901234567890123456789": "0123456789012345678901234567890",
	}
	for in, want := range tests {
		if got := sheetName(in); got != want {
			t.Errorf("sheetName(%q) = %q, want %q", in, got, want)
		}
	}
}
