// Package port declares the ports of the document use case.
package port

import "github.com/jhonsferg/corelog/modules/document/domain"

// Renderer produces one file format from a table. The PDF and XLSX adapters implement it.
type Renderer interface {
	// Format is the format this renderer produces.
	Format() domain.Format
	// Render returns the bytes of the document. The table is already validated.
	Render(table domain.Table) ([]byte, error)
}
