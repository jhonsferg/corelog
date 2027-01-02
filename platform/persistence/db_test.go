package persistence_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/database/testdb"
	"github.com/jhonsferg/corelog/platform/persistence"
	"github.com/jhonsferg/corelog/platform/persistence/column"
	"github.com/jhonsferg/corelog/platform/persistence/ent/apitoken"
)

func TestClientJoinsTheTransactionOfTheContext(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	user := uuid.New()
	if _, err := pool.Exec(`INSERT INTO users (id, name, display_name, email, password_hash, role) VALUES ($1, 'u', 'u', 'tx@example.test', 'x', 'user')`, user); err != nil {
		t.Fatal(err)
	}
	client := persistence.Client(pool)
	undo := errors.New("undo")

	err := database.NewTxManager(pool).InTx(ctx, func(ctx context.Context) error {
		row, err := client.APIToken.Create().SetUserID(user).SetName(`it's a "name" ? \ here`).SetTokenHash("h").
			SetPrefix("p").SetScopes(column.TextArray{"read", "write"}).SetCreatedAt(time.Now().UTC()).Save(ctx)
		if err != nil {
			return err
		}
		// UpdateOne uses several statements, so it asks the driver for a transaction.
		updated, err := client.APIToken.UpdateOneID(row.ID).SetPrefix("q").Save(ctx)
		if err != nil {
			return err
		}
		if updated.Prefix != "q" || updated.Name != row.Name || len(updated.Scopes) != 2 {
			t.Errorf("stored %+v", updated)
		}
		return undo
	})
	if !errors.Is(err, undo) {
		t.Fatal(err)
	}
	n, err := client.APIToken.Query().Count(ctx)
	if err != nil || n != 0 {
		t.Fatalf("rows after rollback: %d %v", n, err)
	}

	// Without a transaction in the context the client opens and commits its own.
	row, err := client.APIToken.Create().SetUserID(user).SetName("own").SetTokenHash("h2").SetPrefix("p").
		SetScopes(column.TextArray{"read"}).SetCreatedAt(time.Now().UTC()).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.APIToken.UpdateOneID(row.ID).SetPrefix("r").Save(ctx); err != nil {
		t.Fatal(err)
	}
	if got, err := client.APIToken.Query().Where(apitoken.ID(row.ID)).Only(ctx); err != nil || got.Prefix != "r" {
		t.Fatalf("committed row: %+v %v", got, err)
	}
}
