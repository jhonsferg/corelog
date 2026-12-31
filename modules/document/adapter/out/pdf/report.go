// Package pdf renders a table as a PDF report with fpdf. The text uses the embedded DejaVu Sans font so
// that accented Spanish text renders.
package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"codeberg.org/go-pdf/fpdf"

	"github.com/jhonsferg/corelog/modules/document/assets/fonts"
	"github.com/jhonsferg/corelog/modules/document/domain"
)

const (
	fontFamily = "DejaVu"
	margin     = 15.0 // mm, on every side
	titleSize  = 14.0
	bodySize   = 9.0
	footerSize = 8.0
	rowHeight  = 6.0
	// landscapeFrom is the column count from which the report is laid out in landscape.
	landscapeFrom = 6
	footerAlias   = "{nb}"
)

// Report renders the table as a PDF report. It implements port.Renderer.
type Report struct{}

// NewReport returns the PDF renderer.
func NewReport() Report {
	return Report{}
}

// Format returns the PDF format.
func (Report) Format() domain.Format {
	return domain.FormatPDF
}

// Render lays the table out on A4 pages: the title, a header row repeated on every page, one line per row,
// and "Página n de m" in the footer. Long cells are cut with an ellipsis so that no text leaves its column.
func (Report) Render(table domain.Table) ([]byte, error) {
	orientation := "P"
	if len(table.Columns) >= landscapeFrom {
		orientation = "L"
	}
	pdf := fpdf.New(orientation, "mm", "A4", "")
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddUTF8FontFromBytes(fontFamily, "", fonts.DejaVuSans)
	pdf.AliasNbPages(footerAlias)
	pdf.SetFooterFunc(func() {
		_, height := pdf.GetPageSize()
		pdf.SetY(height - margin + 2)
		pdf.SetFont(fontFamily, "", footerSize)
		pdf.SetTextColor(90, 90, 90)
		pdf.CellFormat(0, 5, fmt.Sprintf("Página %d de %s", pdf.PageNo(), footerAlias), "", 0, "C", false, 0, "")
	})
	if pdf.Err() {
		return nil, pdf.Error()
	}

	pageW, pageH := pdf.GetPageSize()
	colW := (pageW - 2*margin) / float64(len(table.Columns))
	bottom := pageH - margin

	pdf.AddPage()
	if title := oneLine(table.Title); title != "" {
		pdf.SetFont(fontFamily, "", titleSize)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(0, 9, fit(pdf, title, pageW-2*margin), "", 1, "L", false, 0, "")
		pdf.Ln(3)
	}

	drawHeader := func() {
		pdf.SetFont(fontFamily, "", bodySize)
		pdf.SetFillColor(225, 230, 240)
		pdf.SetTextColor(0, 0, 0)
		for _, col := range table.Columns {
			pdf.CellFormat(colW, rowHeight, fit(pdf, col, colW-2), "1", 0, "L", true, 0, "")
		}
		pdf.Ln(rowHeight)
	}

	drawHeader()
	for _, row := range table.Rows {
		if pdf.GetY()+rowHeight > bottom {
			pdf.AddPage()
			drawHeader()
		}
		for _, cell := range row {
			pdf.CellFormat(colW, rowHeight, fit(pdf, cell, colW-2), "1", 0, "L", false, 0, "")
		}
		pdf.Ln(rowHeight)
	}

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}
	if pdf.Err() {
		return nil, pdf.Error()
	}
	return out.Bytes(), nil
}

// fit returns the longest prefix of s that fits in width, followed by an ellipsis when cut. It searches
// the cut point by bisection, because the width of a string is measured for each probe.
func fit(pdf *fpdf.Fpdf, s string, width float64) string {
	s = oneLine(s)
	if pdf.GetStringWidth(s) <= width {
		return s
	}
	runes := []rune(s)
	lo, hi := 0, len(runes) // lo: longest known fitting prefix length
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if pdf.GetStringWidth(string(runes[:mid])+"…") <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + "…"
}

// oneLine replaces line breaks and tabs, which would break the single-line cells.
func oneLine(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(s)
	if !utf8.ValidString(s) {
		return strings.ToValidUTF8(s, "�")
	}
	return s
}
