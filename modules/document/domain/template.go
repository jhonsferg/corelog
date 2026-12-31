package domain

import "fmt"

// Template identifies a document template. Each template produces exactly one format.
type Template string

const (
	// TemplateTableReport renders the table as a PDF report with a title, headers and page numbers.
	TemplateTableReport Template = "table-report"
	// TemplateTableWorkbook renders the same table as an XLSX workbook.
	TemplateTableWorkbook Template = "table-workbook"
)

// Format is the file format a template produces.
type Format string

const (
	// FormatPDF is the PDF format.
	FormatPDF Format = "pdf"
	// FormatXLSX is the Office Open XML spreadsheet format.
	FormatXLSX Format = "xlsx"
)

// ContentType returns the media type of the format.
func (f Format) ContentType() string {
	switch f {
	case FormatPDF:
		return "application/pdf"
	case FormatXLSX:
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	default:
		return "application/octet-stream"
	}
}

// Extension returns the file extension of the format, without the dot.
func (f Format) Extension() string {
	return string(f)
}

// TemplateInfo describes a template for the catalogue.
type TemplateInfo struct {
	ID     Template
	Name   string
	Format Format
}

var catalogue = []TemplateInfo{
	{ID: TemplateTableReport, Name: "Reporte de tabla", Format: FormatPDF},
	{ID: TemplateTableWorkbook, Name: "Libro de tabla", Format: FormatXLSX},
}

// Templates returns the catalogue of templates in a fixed order.
func Templates() []TemplateInfo {
	out := make([]TemplateInfo, len(catalogue))
	copy(out, catalogue)
	return out
}

// Info returns the catalogue entry of a template.
func (t Template) Info() (TemplateInfo, bool) {
	for _, info := range catalogue {
		if info.ID == t {
			return info, true
		}
	}
	return TemplateInfo{}, false
}

// ParseTemplate parses the template identifier of a request.
func ParseTemplate(raw string) (Template, error) {
	if raw == "" {
		return "", Invalid("template_id", "es obligatorio")
	}
	t := Template(raw)
	if _, ok := t.Info(); !ok {
		return "", Invalid("template_id", fmt.Sprintf("no existe la plantilla; use %s o %s",
			TemplateTableReport, TemplateTableWorkbook))
	}
	return t, nil
}
