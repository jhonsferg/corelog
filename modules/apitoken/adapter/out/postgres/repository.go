// Package postgres stores API tokens.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/apitoken/application/port"
	"github.com/jhonsferg/corelog/modules/apitoken/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/persistence"
	entity "github.com/jhonsferg/corelog/platform/persistence/entity/apitoken"
)

// Repository is the PostgreSQL adapter of port.Repository.
type Repository struct {
	pool *sqlx.DB
	db   *persistence.DB
}

var _ port.Repository = (*Repository)(nil)

// NewRepository returns a repository bound to pool; it joins the transaction of the context when there is one.
func NewRepository(pool *sqlx.DB) *Repository {
	return &Repository{pool: pool, db: persistence.Wrap(pool)}
}

func token(e entity.Token) domain.Token {
	scopes := make([]domain.Scope, len(e.Scopes))
	for i, s := range e.Scopes {
		scopes[i] = domain.Scope(s)
	}
	return domain.Token{ID: e.ID, UserID: e.UserID, Name: e.Name, Prefix: e.Prefix, Scopes: scopes,
		ExpiresAt: e.ExpiresAt, LastUsedAt: e.LastUsedAt, RevokedAt: e.RevokedAt, CreatedAt: e.CreatedAt}
}

func internal(msg string, err error) error { return apperror.Wrap(apperror.KindInternal, msg, err) }

// Insert stores the token and fills its id.
func (r *Repository) Insert(ctx context.Context, t *domain.Token, hash string) error {
	scopes := make([]string, len(t.Scopes))
	for i, s := range t.Scopes {
		scopes[i] = string(s)
	}
	row := entity.Token{UserID: t.UserID, Name: t.Name, TokenHash: hash, Prefix: t.Prefix, Scopes: scopes,
		ExpiresAt: t.ExpiresAt, CreatedAt: t.CreatedAt}
	if _, err := r.db.Insert(ctx).Model(&row).Returning("id").Exec(ctx); err != nil {
		return internal("no se pudo guardar el token", err)
	}
	t.ID = row.ID
	return nil
}

// LockUser takes a transaction-scoped advisory lock on the user's tokens. It stays in SQL: a lock has no entity.
func (r *Repository) LockUser(ctx context.Context, userID uuid.UUID) error {
	if _, err := database.Executor(ctx, r.pool).ExecContext(ctx,
		`SELECT pg_advisory_xact_lock(hashtext('api_tokens.limit'), hashtext($1))`, userID.String()); err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to lock the tokens of the user", err)
	}
	return nil
}

// CountActive counts live tokens of the user.
func (r *Repository) CountActive(ctx context.Context, userID uuid.UUID, now time.Time) (int, error) {
	n, err := r.db.Select(ctx).Model((*entity.Token)(nil)).
		Where("t.user_id = ?", userID).
		Where("t.revoked_at IS NULL").
		Where("t.deleted_at IS NULL").
		Where("(t.expires_at IS NULL OR t.expires_at > ?)", now).
		Count(ctx)
	if err != nil {
		return 0, internal("no se pudieron contar los tokens", err)
	}
	return int(n), nil
}

// List returns the tokens of a user, newest first. Revoked tokens are logically deleted and only listed on request.
func (r *Repository) List(ctx context.Context, userID uuid.UUID, includeRevoked bool) ([]domain.Token, error) {
	var rows []entity.Token
	q := r.db.Select(ctx).Model(&rows).Where("t.user_id = ?", userID)
	if !includeRevoked {
		q = q.Where("t.deleted_at IS NULL")
	}
	if err := q.Order("t.created_at DESC", "t.id").Scan(ctx); err != nil {
		return nil, internal("no se pudieron listar los tokens", err)
	}
	out := make([]domain.Token, len(rows))
	for i, row := range rows {
		out[i] = token(row)
	}
	return out, nil
}

// Revoke sets revoked_at and deleted_at once; a second call keeps the first instants.
func (r *Repository) Revoke(ctx context.Context, userID, id uuid.UUID, at time.Time) (domain.Token, error) {
	var row entity.Token
	err := r.db.Update(ctx).Model(&row).
		Set("revoked_at = COALESCE(t.revoked_at, ?)", at).
		Set("deleted_at = COALESCE(t.deleted_at, ?)", at).
		Where("t.id = ?", id).
		Where("t.user_id = ?", userID).
		Returning("*").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Token{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Token{}, internal("no se pudo revocar el token", err)
	}
	return token(row), nil
}

// ownedToken is a token joined with the columns of its owner.
type ownedToken struct {
	entity.Token  `bun:",extend"`
	OwnerRole     string     `bun:"owner_role,scanonly"`
	DeactivatedAt *time.Time `bun:"deactivated_at,scanonly"`
}

// FindByHash returns the token, its owner and the stored hash.
func (r *Repository) FindByHash(ctx context.Context, hash string) (domain.Token, port.Owner, string, error) {
	var row ownedToken
	err := r.db.Select(ctx).Model(&row).
		ColumnExpr("t.*").
		ColumnExpr("u.role AS owner_role").
		ColumnExpr("u.deactivated_at").
		Join("JOIN users AS u ON u.id = t.user_id").
		Where("t.token_hash = ?", hash).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Token{}, port.Owner{}, "", domain.ErrNotFound
	}
	if err != nil {
		return domain.Token{}, port.Owner{}, "", internal("no se pudo buscar el token", err)
	}
	return token(row.Token), port.Owner{Role: row.OwnerRole, Deactivated: row.DeactivatedAt != nil}, row.TokenHash, nil
}

// Touch updates last_used_at when it is missing or older than olderThan.
func (r *Repository) Touch(ctx context.Context, id uuid.UUID, at, olderThan time.Time) error {
	_, err := r.db.Update(ctx).Model((*entity.Token)(nil)).
		Set("last_used_at = ?", at).
		Where("t.id = ?", id).
		Where("(t.last_used_at IS NULL OR t.last_used_at < ?)", olderThan).
		Exec(ctx)
	if err != nil {
		return internal("no se pudo registrar el uso del token", err)
	}
	return nil
}
