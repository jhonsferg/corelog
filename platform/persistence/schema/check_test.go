package schema_test

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/jhonsferg/corelog/platform/database/testdb"
	"github.com/jhonsferg/corelog/platform/persistence/entity"
	"github.com/jhonsferg/corelog/platform/persistence/schema"
)

func TestEntitiesMatchTheMigratedSchema(t *testing.T) {
	problems, err := schema.Check(context.Background(), testdb.New(t), entity.All()...)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("entities differ from the schema: %v", problems)
	}
}

func TestCheckReportsDrift(t *testing.T) {
	db := testdb.New(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `ALTER TABLE api_tokens ADD COLUMN family_id UUID NOT NULL`); err != nil {
		t.Fatal(err)
	}

	type drifted struct {
		bun.BaseModel `bun:"table:api_tokens"`
		ID            uuid.UUID `bun:"id"`
		Missing       string    `bun:"missing_column"`
	}
	type gone struct {
		bun.BaseModel `bun:"table:no_such_table"`
		ID            int `bun:"id"`
	}

	problems, err := schema.Check(ctx, db, (*drifted)(nil), (*gone)(nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"api_tokens.family_id: mandatory column is not mapped",
		"api_tokens.missing_column: mapped column does not exist",
		"no_such_table: the table does not exist",
	} {
		if !slices.Contains(problems, want) {
			t.Errorf("missing %q in %v", want, problems)
		}
	}
}
