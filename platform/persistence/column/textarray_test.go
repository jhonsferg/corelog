package column_test

import (
	"slices"
	"testing"

	"github.com/jhonsferg/corelog/platform/database/testdb"
	"github.com/jhonsferg/corelog/platform/persistence/column"
)

func TestTextArrayRoundTrip(t *testing.T) {
	db := testdb.New(t)
	for _, want := range []column.TextArray{
		nil,
		{"read", "write"},
		{"", "NULL", "a,b", `"quoted"`, `back\slash`, "{brace}", " spaces "},
	} {
		var got column.TextArray
		if err := db.QueryRow(`SELECT $1::text[]`, want).Scan(&got); err != nil {
			t.Fatalf("%q: %v", want, err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
