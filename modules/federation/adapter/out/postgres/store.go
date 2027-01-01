// Package postgres stores the single-use pending records and the identities of the federated sign-in.
package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/database"
)

const uniqueViolation = "23505"

// Store implements port.PendingStore and port.IdentityStore. Every call runs in the transaction bound to its context,
// when there is one, so a sign-up spends its record and creates the account atomically.
type Store struct{ db *sqlx.DB }

// NewStore returns the store over db.
func NewStore(db *sqlx.DB) *Store { return &Store{db: db} }

var (
	_ port.PendingStore  = (*Store)(nil)
	_ port.IdentityStore = (*Store)(nil)
)

func (s *Store) exec(ctx context.Context) sqlx.ExtContext { return database.Executor(ctx, s.db) }

type pendingRow struct {
	Kind      string    `db:"kind"`
	TokenHash string    `db:"token_hash"`
	Payload   []byte    `db:"payload"`
	ExpiresAt time.Time `db:"expires_at"`
}

func (r pendingRow) toRecord() (port.PendingRecord, error) {
	var payload port.PendingPayload
	if err := json.Unmarshal(r.Payload, &payload); err != nil {
		return port.PendingRecord{}, apperror.Wrap(apperror.KindInternal, "failed to read pending record", err)
	}
	return port.PendingRecord{
		Kind:      domain.PendingKind(r.Kind),
		TokenHash: r.TokenHash,
		Payload:   payload,
		ExpiresAt: r.ExpiresAt,
	}, nil
}

// Put stores a pending record.
func (s *Store) Put(ctx context.Context, rec port.PendingRecord) error {
	payload, err := json.Marshal(rec.Payload)
	if err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to encode pending record", err)
	}
	const query = `INSERT INTO auth_pending (kind, token_hash, payload, expires_at) VALUES ($1, $2, $3, $4)`
	if _, err := s.exec(ctx).ExecContext(ctx, query, string(rec.Kind), rec.TokenHash, payload, rec.ExpiresAt.UTC()); err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to store pending record", err)
	}
	return nil
}

// Peek returns the unexpired record with the digest, without spending it.
func (s *Store) Peek(ctx context.Context, kind domain.PendingKind, tokenHash string, now time.Time) (port.PendingRecord, bool, error) {
	const query = `SELECT kind, token_hash, payload, expires_at FROM auth_pending
		WHERE kind = $1 AND token_hash = $2 AND expires_at > $3`
	var row pendingRow
	err := sqlx.GetContext(ctx, s.exec(ctx), &row, query, string(kind), tokenHash, now.UTC())
	if errors.Is(err, sql.ErrNoRows) {
		return port.PendingRecord{}, false, nil
	}
	if err != nil {
		return port.PendingRecord{}, false, apperror.Wrap(apperror.KindInternal, "failed to read pending record", err)
	}
	rec, err := row.toRecord()
	if err != nil {
		return port.PendingRecord{}, false, err
	}
	return rec, true, nil
}

// Take deletes the unexpired record with the digest and returns it. Of two requests that race for it, one wins.
func (s *Store) Take(ctx context.Context, kind domain.PendingKind, tokenHash string, now time.Time) (port.PendingRecord, bool, error) {
	const query = `DELETE FROM auth_pending WHERE kind = $1 AND token_hash = $2 AND expires_at > $3
		RETURNING kind, token_hash, payload, expires_at`
	var row pendingRow
	err := sqlx.GetContext(ctx, s.exec(ctx), &row, query, string(kind), tokenHash, now.UTC())
	if errors.Is(err, sql.ErrNoRows) {
		return port.PendingRecord{}, false, nil
	}
	if err != nil {
		return port.PendingRecord{}, false, apperror.Wrap(apperror.KindInternal, "failed to spend pending record", err)
	}
	rec, err := row.toRecord()
	if err != nil {
		return port.PendingRecord{}, false, err
	}
	return rec, true, nil
}

// PurgeExpired deletes the records that expired before now.
func (s *Store) PurgeExpired(ctx context.Context, now time.Time) (int64, error) {
	res, err := s.exec(ctx).ExecContext(ctx, `DELETE FROM auth_pending WHERE expires_at <= $1`, now.UTC())
	if err != nil {
		return 0, apperror.Wrap(apperror.KindInternal, "failed to purge pending records", err)
	}
	return res.RowsAffected()
}

type identityRow struct {
	UserID   uuid.UUID `db:"user_id"`
	Provider string    `db:"provider"`
	Subject  string    `db:"subject"`
	Email    string    `db:"email"`
	LinkedAt time.Time `db:"linked_at"`
}

func (r identityRow) toDomain() domain.Identity {
	return domain.Identity{
		UserID:   r.UserID,
		Provider: domain.Provider(r.Provider),
		Subject:  r.Subject,
		Email:    r.Email,
		LinkedAt: r.LinkedAt,
	}
}

// Find returns the link of a provider account.
func (s *Store) Find(ctx context.Context, provider domain.Provider, subject string) (domain.Identity, bool, error) {
	const query = `SELECT user_id, provider, subject, email, linked_at FROM auth_identities WHERE provider = $1 AND subject = $2`
	var row identityRow
	err := sqlx.GetContext(ctx, s.exec(ctx), &row, query, string(provider), subject)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Identity{}, false, nil
	}
	if err != nil {
		return domain.Identity{}, false, apperror.Wrap(apperror.KindInternal, "failed to read identity", err)
	}
	return row.toDomain(), true, nil
}

// ListByUser returns the links of a user, oldest first.
func (s *Store) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Identity, error) {
	const query = `SELECT user_id, provider, subject, email, linked_at FROM auth_identities WHERE user_id = $1 ORDER BY linked_at, provider`
	var rows []identityRow
	if err := sqlx.SelectContext(ctx, s.exec(ctx), &rows, query, userID); err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to list identities", err)
	}
	out := make([]domain.Identity, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.toDomain())
	}
	return out, nil
}

// Insert stores a link. A violation of either unique key (the provider account or the provider of the user) is
// domain.ErrIdentityTaken.
func (s *Store) Insert(ctx context.Context, id domain.Identity) error {
	const query = `INSERT INTO auth_identities (user_id, provider, subject, email) VALUES ($1, $2, $3, $4)`
	_, err := s.exec(ctx).ExecContext(ctx, query, id.UserID, string(id.Provider), id.Subject, id.Email)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return domain.ErrIdentityTaken
	}
	if err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to link identity", err)
	}
	return nil
}

// Delete removes the link of the user with the provider.
func (s *Store) Delete(ctx context.Context, userID uuid.UUID, provider domain.Provider) (bool, error) {
	res, err := s.exec(ctx).ExecContext(ctx, `DELETE FROM auth_identities WHERE user_id = $1 AND provider = $2`, userID, string(provider))
	if err != nil {
		return false, apperror.Wrap(apperror.KindInternal, "failed to unlink identity", err)
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
