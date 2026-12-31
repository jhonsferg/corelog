package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/jhonsferg/corelog/modules/document/domain"
)

func TestRenderPDF(t *testing.T) {
	table := domain.Table{
		Title:   "Ventas de noviembre - año fiscal",
		Columns: []string{"Código", "Descripción", "Monto"},
		Rows:    [][]string{{"A-1", "Silla de oficina ergonómica", "120.50"}, {"B-2", "Mesa", "99"}},
	}
	out, err := NewReport().Render(table)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("output does not start with the PDF header")
	}
	if !bytes.Contains(out, []byte("/Count 1")) {
		t.Errorf("expected one page for two rows")
	}
}

func TestRenderPDFPaginates(t *testing.T) {
	rows := make([][]string, 300)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("row-%d", i), "texto de prueba", "1"}
	}
	out, err := NewReport().Render(domain.Table{Columns: []string{"a", "b", "c"}, Rows: rows})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(string(out), "/Count ") || bytes.Contains(out, []byte("/Count 1\n")) {
		t.Errorf("300 rows should not fit on one page")
	}
}

func TestRenderPDFWideTableUsesLandscape(t *testing.T) {
	cols := []string{"1", "2", "3", "4", "5", "6"}
	out, err := NewReport().Render(domain.Table{Columns: cols, Rows: [][]string{cols}})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !bytes.Contains(out, []byte("841.89")) {
		t.Errorf("wide table should be landscape A4 (width 841.89)")
	}
}
