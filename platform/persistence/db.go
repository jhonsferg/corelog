package persistence

import (
	"context"
	"database/sql"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/persistence/ent"
)

// Client returns the entity client on the application pool. It opens no connections of its own, and its
// statements join the transaction of the context when there is one.
func Client(pool *sqlx.DB) *ent.Client {
	return ent.NewClient(ent.Driver(driver{pool}))
}

// driver is the ent driver over the pool.
type driver struct{ pool *sqlx.DB }

var _ dialect.Driver = driver{}

// conn returns the transaction of the context, or the pool. Both *sqlx.DB and *sqlx.Tx satisfy ExecQuerier.
func (d driver) conn(ctx context.Context) entsql.Conn {
	return entsql.Conn{ExecQuerier: database.Executor(ctx, d.pool).(entsql.ExecQuerier)}
}

func (d driver) Exec(ctx context.Context, query string, args, v any) error {
	return d.conn(ctx).Exec(ctx, query, args, v)
}

func (d driver) Query(ctx context.Context, query string, args, v any) error {
	return d.conn(ctx).Query(ctx, query, args, v)
}

// Tx is used by operations that need several statements. Inside a transaction of the context it adds nothing:
// the owner of that transaction commits or rolls back.
func (d driver) Tx(ctx context.Context) (dialect.Tx, error) {
	if _, ok := database.TxFromContext(ctx); ok {
		return dialect.NopTx(d), nil
	}
	tx, err := d.pool.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return ownTx{Conn: entsql.Conn{ExecQuerier: tx}, tx: tx}, nil
}

// Dialect names the SQL dialect.
func (driver) Dialect() string { return dialect.Postgres }

// Close does nothing: the pool belongs to the application.
func (driver) Close() error { return nil }

// ownTx is a transaction opened by the client itself.
type ownTx struct {
	entsql.Conn
	tx *sql.Tx
}

func (t ownTx) Commit() error   { return t.tx.Commit() }
func (t ownTx) Rollback() error { return t.tx.Rollback() }
