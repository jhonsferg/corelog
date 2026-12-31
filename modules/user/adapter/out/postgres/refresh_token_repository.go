package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/user/application/port"
	"github.com/jhonsferg/corelog/modules/user/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/database"
)

// RefreshTokenRepository stores the refresh tokens in auth_refresh_tokens.
type RefreshTokenRepository struct {
	db *sqlx.DB
}

// NewRefreshTokenRepository returns the repository.
func NewRefreshTokenRepository(db *sqlx.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

var _ port.RefreshTokenRepository = (*RefreshTokenRepository)(nil)

// Create implements port.RefreshTokenRepository.
func (r *RefreshTokenRepository) Create(ctx context.Context, t *domain.RefreshToken) error {
	const query = `
		INSERT INTO auth_refresh_tokens (id, session_id, token_hash, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)`
	if _, err := database.Executor(ctx, r.db).ExecContext(ctx, query, t.ID, t.SessionID, t.Hash, t.CreatedAt, t.ExpiresAt); err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to store refresh token", err)
	}
	return nil
}

// FindByHash implements port.RefreshTokenRepository.
func (r *RefreshTokenRepository) FindByHash(ctx context.Context, hash string) (*domain.RefreshToken, error) {
	const query = `
		SELECT t.id, t.session_id, s.user_id, t.token_hash, t.created_at, t.expires_at,
		       s.expires_at AS session_expires_at, t.used_at
		FROM auth_refresh_tokens t
		JOIN user_sessions s ON s.id = t.session_id
		WHERE t.token_hash = $1`
	var row struct {
		ID               uuid.UUID  `db:"id"`
		SessionID        uuid.UUID  `db:"session_id"`
		UserID           uuid.UUID  `db:"user_id"`
		Hash             string     `db:"token_hash"`
		CreatedAt        time.Time  `db:"created_at"`
		ExpiresAt        time.Time  `db:"expires_at"`
		SessionExpiresAt time.Time  `db:"session_expires_at"`
		UsedAt           *time.Time `db:"used_at"`
	}
	err := sqlx.GetContext(ctx, database.Executor(ctx, r.db), &row, query, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRefreshInvalid
	}
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to read refresh token", err)
	}
	return &domain.RefreshToken{
		ID: row.ID, SessionID: row.SessionID, UserID: row.UserID, Hash: row.Hash, CreatedAt: row.CreatedAt,
		ExpiresAt: row.ExpiresAt, SessionExpiresAt: row.SessionExpiresAt, UsedAt: row.UsedAt,
	}, nil
}

// MarkUsed implements port.RefreshTokenRepository.
func (r *RefreshTokenRepository) MarkUsed(ctx context.Context, id uuid.UUID, now time.Time) (bool, error) {
	res, err := database.Executor(ctx, r.db).ExecContext(ctx,
		`UPDATE auth_refresh_tokens SET used_at = $2 WHERE id = $1 AND used_at IS NULL`, id, now)
	if err != nil {
		return false, apperror.Wrap(apperror.KindInternal, "failed to spend refresh token", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, apperror.Wrap(apperror.KindInternal, "failed to spend refresh token", err)
	}
	return affected == 1, nil
}
