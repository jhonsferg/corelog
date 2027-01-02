// Package schema compares the Bun entities with the tables of the database.
package schema

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"slices"

	"github.com/uptrace/bun/dialect/pgdialect"
)

// Querier is what Check needs from a connection; *sql.DB and *sqlx.DB satisfy it.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

const columnsQuery = `
	SELECT column_name,
	       is_nullable = 'NO' AND column_default IS NULL AND is_identity = 'NO' AND is_generated = 'NEVER'
	FROM information_schema.columns
	WHERE table_schema = current_schema() AND table_name = $1`

// Check returns one message per difference that would break the entities at run time: a missing table, a
// mapped column that does not exist, and a mandatory column the entity does not write, which makes every
// insert fail. Models are nil or non-nil pointers to entity structs.
func Check(ctx context.Context, db Querier, models ...any) ([]string, error) {
	tables := pgdialect.New().Tables()
	var problems []string
	for _, model := range models {
		table := tables.Get(reflect.TypeOf(model).Elem())
		mandatory, err := columnsOf(ctx, db, table.Name)
		if err != nil {
			return nil, fmt.Errorf("read columns of %s: %w", table.Name, err)
		}
		if len(mandatory) == 0 {
			problems = append(problems, fmt.Sprintf("%s: the table does not exist", table.Name))
			continue
		}
		mapped := make(map[string]bool, len(table.Fields))
		for _, field := range table.Fields {
			mapped[field.Name] = true
			if _, ok := mandatory[field.Name]; !ok {
				problems = append(problems, fmt.Sprintf("%s.%s: mapped column does not exist", table.Name, field.Name))
			}
		}
		for column, required := range mandatory {
			if required && !mapped[column] {
				problems = append(problems, fmt.Sprintf("%s.%s: mandatory column is not mapped", table.Name, column))
			}
		}
	}
	slices.Sort(problems)
	return problems, nil
}

// columnsOf returns the columns of a table and whether each one must be given on insert.
func columnsOf(ctx context.Context, db Querier, table string) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, columnsQuery, table)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	columns := map[string]bool{}
	for rows.Next() {
		var name string
		var required bool
		if err := rows.Scan(&name, &required); err != nil {
			return nil, err
		}
		columns[name] = required
	}
	return columns, rows.Err()
}
