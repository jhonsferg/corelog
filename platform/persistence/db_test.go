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
	"github.com/jhonsferg/corelog/platform/persistence/entity/apitoken"
)

func TestQueriesJoinTheTransactionOfTheContext(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	user := uuid.New()
	if _, err := pool.Exec(`INSERT INTO users (id, name, display_name, email, password_hash, role) VALUES ($1, 'u', 'u', 'tx@example.test', 'x', 'user')`, user); err != nil {
		t.Fatal(err)
	}
	db := persistence.Wrap(pool)
	undo := errors.New("undo")

	err := database.NewTxManager(pool).InTx(ctx, func(ctx context.Context) error {
		row := apitoken.Token{UserID: user, Name: `it's a "name" ? \ here`, TokenHash: "h", Prefix: "p",
			Scopes: []string{"read", "write"}, CreatedAt: time.Now().UTC()}
		if _, err := db.Insert(ctx).Model(&row).Returning("id").Exec(ctx); err != nil {
			return err
		}
		var stored apitoken.Token
		if err := db.Select(ctx).Model(&stored).Where("t.id = ?", row.ID).Scan(ctx); err != nil {
			return err
		}
		if stored.Name != row.Name || len(stored.Scopes) != 2 {
			t.Errorf("stored %q %v", stored.Name, stored.Scopes)
		}
		if _, err := db.Delete(ctx).Model((*apitoken.Token)(nil)).Where("t.name = ?", "none").Exec(ctx); err != nil {
			return err
		}
		if _, err := db.Update(ctx).Model((*apitoken.Token)(nil)).Set("prefix = ?", "q").Where("t.id = ?", row.ID).Exec(ctx); err != nil {
			return err
		}
		return undo
	})
	if !errors.Is(err, undo) {
		t.Fatal(err)
	}
	n, err := db.Select(ctx).Model((*apitoken.Token)(nil)).Count(ctx)
	if err != nil || n != 0 {
		t.Fatalf("rows after rollback: %d %v", n, err)
	}
}
