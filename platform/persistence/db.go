package persistence

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jmoiron/sqlx"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"

	"github.com/jhonsferg/corelog/platform/database"
)

// DB builds Bun queries that run on the application pool and join the transaction of the context.
type DB struct {
	pool *sqlx.DB
	orm  *bun.DB
}

// Wrap returns a query builder over pool. It opens no connections of its own.
func Wrap(pool *sqlx.DB) *DB {
	d := &DB{pool: pool}
	if pool != nil { // wiring tests build repositories without a database
		d.orm = bun.NewDB(pool.DB, pgdialect.New())
	}
	return d
}

// Select starts a SELECT.
func (d *DB) Select(ctx context.Context) *bun.SelectQuery { return d.orm.NewSelect().Conn(d.conn(ctx)) }

// Insert starts an INSERT.
func (d *DB) Insert(ctx context.Context) *bun.InsertQuery { return d.orm.NewInsert().Conn(d.conn(ctx)) }

// Update starts an UPDATE.
func (d *DB) Update(ctx context.Context) *bun.UpdateQuery { return d.orm.NewUpdate().Conn(d.conn(ctx)) }

// Delete starts a DELETE.
func (d *DB) Delete(ctx context.Context) *bun.DeleteQuery { return d.orm.NewDelete().Conn(d.conn(ctx)) }

// conn returns the transaction of the context, or the pool. Both *sqlx.DB and *sqlx.Tx satisfy bun.IConn.
func (d *DB) conn(ctx context.Context) bun.IConn {
	return unprepared{database.Executor(ctx, d.pool).(bun.IConn)}
}

// unprepared runs each statement without preparing it. Bun writes the values into the SQL text, so the
// statement cache of pgx would otherwise prepare a new statement for almost every call.
type unprepared struct{ next bun.IConn }

func withMode(args []any) []any { return append([]any{pgx.QueryExecModeExec}, args...) }

func (u unprepared) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return u.next.QueryContext(ctx, query, withMode(args)...)
}

func (u unprepared) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return u.next.ExecContext(ctx, query, withMode(args)...)
}

func (u unprepared) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return u.next.QueryRowContext(ctx, query, withMode(args)...)
}
