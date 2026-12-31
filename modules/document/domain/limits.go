package domain

// Limits bound one generation request. They protect the service from very large documents.
type Limits struct {
	// MaxBodyBytes is the largest accepted JSON request body.
	MaxBodyBytes int64
	// MaxRows is the largest number of data rows in one table.
	MaxRows int
	// MaxColumns is the largest number of columns in one table.
	MaxColumns int
	// MaxCellRunes is the largest length of a cell, a column header or the title, in runes.
	MaxCellRunes int
}

// DefaultLimits returns the limits used by the module.
func DefaultLimits() Limits {
	return Limits{
		MaxBodyBytes: 5 << 20,
		MaxRows:      5000,
		MaxColumns:   20,
		MaxCellRunes: 500,
	}
}
