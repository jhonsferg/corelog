package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/apitoken/domain"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/database/testdb"
)

// Each benchmark has two variants: "sql" is the handwritten statement the repository used before and "orm" is
// the repository itself.

type sqlRow struct {
	ID         uuid.UUID         `db:"id"`
	UserID     uuid.UUID         `db:"user_id"`
	Name       string            `db:"name"`
	Prefix     string            `db:"prefix"`
	Scopes     database.TextList `db:"scopes"`
	ExpiresAt  *time.Time        `db:"expires_at"`
	LastUsedAt *time.Time        `db:"last_used_at"`
	RevokedAt  *time.Time        `db:"revoked_at"`
	CreatedAt  time.Time         `db:"created_at"`
}

const sqlColumns = `id, user_id, name, prefix, to_jsonb(scopes) AS scopes, expires_at, last_used_at, revoked_at, created_at`

func benchHash(i int) string { return fmt.Sprintf("%064x", i) }

func seed(b *testing.B) (*sqlx.DB, *Repository, uuid.UUID, uuid.UUID) {
	b.Helper()
	db := testdb.New(b)
	user := uuid.New()
	if _, err := db.Exec(`INSERT INTO users (id, name, display_name, email, password_hash, role) VALUES ($1, 'u', 'u', 'bench@example.test', 'x', 'user')`, user); err != nil {
		b.Fatal(err)
	}
	repo := NewRepository(db)
	var last uuid.UUID
	for i := 0; i < 20; i++ {
		t := domain.Token{UserID: user, Name: "bench", Prefix: "cl_pat_abcd", Scopes: []domain.Scope{domain.ScopeRead}, CreatedAt: time.Now().UTC()}
		if err := repo.Insert(context.Background(), &t, benchHash(i)); err != nil {
			b.Fatal(err)
		}
		last = t.ID
	}
	return db, repo, user, last
}

func BenchmarkFindByHash(b *testing.B) {
	db, repo, _, _ := seed(b)
	ctx := context.Background()
	b.Run("sql", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var row struct {
				sqlRow
				Hash        string     `db:"token_hash"`
				Role        string     `db:"owner_role"`
				Deactivated *time.Time `db:"deactivated_at"`
			}
			if err := db.GetContext(ctx, &row, `
				SELECT t.id, t.user_id, t.name, t.prefix, to_jsonb(t.scopes) AS scopes, t.expires_at, t.last_used_at,
				       t.revoked_at, t.created_at, t.token_hash, u.role AS owner_role, u.deactivated_at
				FROM api_tokens t JOIN users u ON u.id = t.user_id WHERE t.token_hash = $1`, benchHash(i%20)); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("orm", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, _, _, err := repo.FindByHash(ctx, benchHash(i%20)); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkList(b *testing.B) {
	db, repo, user, _ := seed(b)
	ctx := context.Background()
	b.Run("sql", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var rows []sqlRow
			if err := db.SelectContext(ctx, &rows, `SELECT `+sqlColumns+
				` FROM api_tokens WHERE user_id = $1 AND ($2 OR deleted_at IS NULL) ORDER BY created_at DESC, id`, user, false); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("orm", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := repo.List(ctx, user, false); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkUnprepared runs the previous statement of List without preparing it, to separate the cost of
// planning every call from the cost of the ORM.
func BenchmarkUnprepared(b *testing.B) {
	db, _, user, _ := seed(b)
	ctx := context.Background()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var rows []sqlRow
		if err := db.SelectContext(ctx, &rows, `SELECT `+sqlColumns+
			` FROM api_tokens WHERE user_id = $1 AND ($2 OR deleted_at IS NULL) ORDER BY created_at DESC, id`,
			pgx.QueryExecModeExec, user, false); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTouch(b *testing.B) {
	db, repo, _, id := seed(b)
	ctx := context.Background()
	b.Run("sql", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			now := time.Now().UTC()
			if _, err := db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = $2 WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < $3)`,
				id, now, now); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("orm", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			now := time.Now().UTC()
			if err := repo.Touch(ctx, id, now, now); err != nil {
				b.Fatal(err)
			}
		}
	})
}
