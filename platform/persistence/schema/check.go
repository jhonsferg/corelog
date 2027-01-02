// Package schema compares the entities with the tables of the database.
package schema

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	entschema "entgo.io/ent/dialect/sql/schema"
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
// insert fail. The tables of the entities are in migrate.Tables of the generated client.
func Check(ctx context.Context, db Querier, tables ...*entschema.Table) ([]string, error) {
	var problems []string
	for _, table := range tables {
		mandatory, err := columnsOf(ctx, db, table.Name)
		if err != nil {
			return nil, fmt.Errorf("read columns of %s: %w", table.Name, err)
		}
		if len(mandatory) == 0 {
			problems = append(problems, fmt.Sprintf("%s: the table does not exist", table.Name))
			continue
		}
		mapped := make(map[string]bool, len(table.Columns))
		for _, column := range table.Columns {
			mapped[column.Name] = true
			if _, ok := mandatory[column.Name]; !ok {
				problems = append(problems, fmt.Sprintf("%s.%s: mapped column does not exist", table.Name, column.Name))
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
