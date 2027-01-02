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
	"github.com/jhonsferg/corelog/platform/persistence/column"
	"github.com/jhonsferg/corelog/platform/persistence/ent"
	"github.com/jhonsferg/corelog/platform/persistence/ent/apitoken"
)

// Repository is the PostgreSQL adapter of port.Repository.
type Repository struct {
	db  *sqlx.DB
	ent *ent.Client
}

var _ port.Repository = (*Repository)(nil)

// NewRepository returns a repository bound to db; it joins the transaction of the context when there is one.
func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db, ent: persistence.Client(db)}
}

func token(e *ent.APIToken) domain.Token {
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
	scopes := make(column.TextArray, len(t.Scopes))
	for i, s := range t.Scopes {
		scopes[i] = string(s)
	}
	row, err := r.ent.APIToken.Create().
		SetUserID(t.UserID).
		SetName(t.Name).
		SetTokenHash(hash).
		SetPrefix(t.Prefix).
		SetScopes(scopes).
		SetNillableExpiresAt(t.ExpiresAt).
		SetCreatedAt(t.CreatedAt).
		Save(ctx)
	if err != nil {
		return internal("no se pudo guardar el token", err)
	}
	t.ID = row.ID
	return nil
}

// LockUser takes a transaction-scoped advisory lock on the user's tokens. It stays in SQL: a lock has no entity.
func (r *Repository) LockUser(ctx context.Context, userID uuid.UUID) error {
	if _, err := database.Executor(ctx, r.db).ExecContext(ctx,
		`SELECT pg_advisory_xact_lock(hashtext('api_tokens.limit'), hashtext($1))`, userID.String()); err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to lock the tokens of the user", err)
	}
	return nil
}

// CountActive counts live tokens of the user.
func (r *Repository) CountActive(ctx context.Context, userID uuid.UUID, now time.Time) (int, error) {
	n, err := r.ent.APIToken.Query().Where(
		apitoken.UserID(userID),
		apitoken.RevokedAtIsNil(),
		apitoken.DeletedAtIsNil(),
		apitoken.Or(apitoken.ExpiresAtIsNil(), apitoken.ExpiresAtGT(now)),
	).Count(ctx)
	if err != nil {
		return 0, internal("no se pudieron contar los tokens", err)
	}
	return n, nil
}

// List returns the tokens of a user, newest first. Revoked tokens are logically deleted and only listed on request.
func (r *Repository) List(ctx context.Context, userID uuid.UUID, includeRevoked bool) ([]domain.Token, error) {
	q := r.ent.APIToken.Query().Where(apitoken.UserID(userID))
	if !includeRevoked {
		q.Where(apitoken.DeletedAtIsNil())
	}
	rows, err := q.Order(ent.Desc(apitoken.FieldCreatedAt), ent.Asc(apitoken.FieldID)).All(ctx)
	if err != nil {
		return nil, internal("no se pudieron listar los tokens", err)
	}
	out := make([]domain.Token, len(rows))
	for i, row := range rows {
		out[i] = token(row)
	}
	return out, nil
}

// Revoke sets revoked_at and deleted_at once; a second call keeps the first instants. Both columns are only
// written here, together, so a token that already has revoked_at is left as it is.
func (r *Repository) Revoke(ctx context.Context, userID, id uuid.UUID, at time.Time) (domain.Token, error) {
	_, err := r.ent.APIToken.Update().
		Where(apitoken.ID(id), apitoken.UserID(userID), apitoken.RevokedAtIsNil()).
		SetRevokedAt(at).
		SetDeletedAt(at).
		Save(ctx)
	if err != nil {
		return domain.Token{}, internal("no se pudo revocar el token", err)
	}
	row, err := r.ent.APIToken.Query().Where(apitoken.ID(id), apitoken.UserID(userID)).Only(ctx)
	if ent.IsNotFound(err) {
		return domain.Token{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Token{}, internal("no se pudo revocar el token", err)
	}
	return token(row), nil
}

// FindByHash returns the token, its owner and the stored hash. It stays in SQL: it runs on every request made
// with a token, and the client needed a quarter more time for the same join.
func (r *Repository) FindByHash(ctx context.Context, hash string) (domain.Token, port.Owner, string, error) {
	var rw struct {
		ID          uuid.UUID         `db:"id"`
		UserID      uuid.UUID         `db:"user_id"`
		Name        string            `db:"name"`
		Prefix      string            `db:"prefix"`
		Scopes      database.TextList `db:"scopes"`
		ExpiresAt   *time.Time        `db:"expires_at"`
		LastUsedAt  *time.Time        `db:"last_used_at"`
		RevokedAt   *time.Time        `db:"revoked_at"`
		CreatedAt   time.Time         `db:"created_at"`
		Hash        string            `db:"token_hash"`
		Role        string            `db:"owner_role"`
		Deactivated *time.Time        `db:"deactivated_at"`
	}
	err := sqlx.GetContext(ctx, database.Executor(ctx, r.db), &rw, `
		SELECT t.id, t.user_id, t.name, t.prefix, to_jsonb(t.scopes) AS scopes, t.expires_at, t.last_used_at,
		       t.revoked_at, t.created_at, t.token_hash, u.role AS owner_role, u.deactivated_at
		FROM api_tokens t JOIN users u ON u.id = t.user_id
		WHERE t.token_hash = $1`, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Token{}, port.Owner{}, "", domain.ErrNotFound
	}
	if err != nil {
		return domain.Token{}, port.Owner{}, "", internal("no se pudo buscar el token", err)
	}
	scopes := make([]domain.Scope, len(rw.Scopes))
	for i, s := range rw.Scopes {
		scopes[i] = domain.Scope(s)
	}
	tok := domain.Token{ID: rw.ID, UserID: rw.UserID, Name: rw.Name, Prefix: rw.Prefix, Scopes: scopes,
		ExpiresAt: rw.ExpiresAt, LastUsedAt: rw.LastUsedAt, RevokedAt: rw.RevokedAt, CreatedAt: rw.CreatedAt}
	return tok, port.Owner{Role: rw.Role, Deactivated: rw.Deactivated != nil}, rw.Hash, nil
}

// Touch updates last_used_at when it is missing or older than olderThan.
func (r *Repository) Touch(ctx context.Context, id uuid.UUID, at, olderThan time.Time) error {
	_, err := r.ent.APIToken.Update().
		Where(apitoken.ID(id), apitoken.Or(apitoken.LastUsedAtIsNil(), apitoken.LastUsedAtLT(olderThan))).
		SetLastUsedAt(at).
		Save(ctx)
	if err != nil {
		return internal("no se pudo registrar el uso del token", err)
	}
	return nil
}
