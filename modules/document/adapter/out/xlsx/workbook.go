// Package xlsx renders a table as an XLSX workbook with excelize.
package xlsx

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	"github.com/jhonsferg/corelog/modules/document/domain"
)

const (
	defaultSheet = "Datos"
	// initialSheet is the sheet excelize creates in a new file.
	initialSheet  = "Sheet1"
	maxSheetRunes = 31 // Excel limit for sheet names
	columnWidth   = 18.0
)

// Workbook renders the table as one sheet. It implements port.Renderer.
//
// Every cell is written as a text value (SetCellStr), never as a formula, so a cell that starts with
// "=", "+", "-" or "@" stays plain text and cannot inject formulas into the spreadsheet.
type Workbook struct{}

// NewWorkbook returns the XLSX renderer.
func NewWorkbook() Workbook {
	return Workbook{}
}

// Format returns the XLSX format.
func (Workbook) Format() domain.Format {
	return domain.FormatXLSX
}

// Render writes the column headers in bold on the first row, the rows below them, and freezes the header.
// The sheet is named after the title.
func (Workbook) Render(table domain.Table) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := sheetName(table.Title)
	if err := f.SetSheetName(initialSheet, sheet); err != nil {
		return nil, err
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"E1E6F0"}},
	})
	if err != nil {
		return nil, err
	}

	for c, name := range table.Columns {
		col, err := excelize.ColumnNumberToName(c + 1)
		if err != nil {
			return nil, err
		}
		if err := f.SetColWidth(sheet, col, col, columnWidth); err != nil {
			return nil, err
		}
		cell, err := excelize.CoordinatesToCellName(c+1, 1)
		if err != nil {
			return nil, err
		}
		if err := f.SetCellStr(sheet, cell, name); err != nil {
			return nil, err
		}
		if err := f.SetCellStyle(sheet, cell, cell, headerStyle); err != nil {
			return nil, err
		}
	}

	for r, row := range table.Rows {
		for c, value := range row {
			cell, err := excelize.CoordinatesToCellName(c+1, r+2)
			if err != nil {
				return nil, err
			}
			if err := f.SetCellStr(sheet, cell, value); err != nil {
				return nil, err
			}
		}
	}

	if err := f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	if _, err := f.WriteTo(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// sheetName turns the title into a valid sheet name: no []:*?/\ characters, no leading or trailing
// apostrophe, at most 31 characters. An empty result gives the default name.
func sheetName(title string) string {
	cleaned := strings.Map(func(r rune) rune {
		if strings.ContainsRune("[]:*?/\\", r) {
			return -1
		}
		return r
	}, title)
	cleaned = strings.Trim(strings.TrimSpace(cleaned), "'")
	runes := []rune(cleaned)
	if len(runes) > maxSheetRunes {
		runes = runes[:maxSheetRunes]
	}
	name := strings.TrimSpace(string(runes))
	if name == "" || !utf8.ValidString(name) {
		return defaultSheet
	}
	return name
}
