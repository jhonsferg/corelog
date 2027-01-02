// Package column holds the column types the entities need beyond the ones of ent.
package column

import (
	"database/sql/driver"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// TextArray is a TEXT[] column. A nil list is stored as an empty array.
type TextArray []string

var quoter = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// Value writes the list as a PostgreSQL array literal with every element quoted.
func (a TextArray) Value() (driver.Value, error) {
	var b strings.Builder
	b.WriteByte('{')
	for i, s := range a {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		_, _ = quoter.WriteString(&b, s)
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String(), nil
}

// Scan reads an array literal.
func (a *TextArray) Scan(src any) error {
	return pgtype.NewMap().SQLScanner((*[]string)(a)).Scan(src)
}
