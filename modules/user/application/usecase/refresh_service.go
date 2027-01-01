package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/user/application/port"
	"github.com/jhonsferg/corelog/modules/user/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
)

// refreshReuseGrace is how long a spent token is answered as "in progress": two tabs that renew at the same
// moment present the same token. A spent token seen later was copied, and its session is closed.
const refreshReuseGrace = 10 * time.Second

// RefreshService renews login sessions. Revoking or expiring a session disables its tokens.
type RefreshService struct {
	tokens   port.RefreshTokenRepository
	sessions port.SessionRepository
	tx       database.TxManager
	clock    clock.Clock
	// idleTTL is how long a token can wait to be used.
	idleTTL time.Duration
}

var _ port.RefreshService = (*RefreshService)(nil)

// NewRefreshService wires the refresh use cases.
func NewRefreshService(tokens port.RefreshTokenRepository, sessions port.SessionRepository, tx database.TxManager,
	clk clock.Clock, idleTTL time.Duration) *RefreshService {
	return &RefreshService{tokens: tokens, sessions: sessions, tx: tx, clock: clk, idleTTL: idleTTL}
}

// Issue implements port.RefreshService.
func (s *RefreshService) Issue(ctx context.Context, sessionID uuid.UUID, sessionExpiresAt time.Time) (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", apperror.Wrap(apperror.KindInternal, "failed to create refresh token", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(buf[:])
	now := s.clock.Now().UTC()
	expires := now.Add(s.idleTTL)
	if expires.After(sessionExpiresAt) {
		expires = sessionExpiresAt
	}
	err := s.tokens.Create(ctx, &domain.RefreshToken{
		ID: uuid.New(), SessionID: sessionID, Hash: refreshDigest(raw), CreatedAt: now, ExpiresAt: expires,
	})
	if err != nil {
		return "", err
	}
	return raw, nil
}

// Rotate implements port.RefreshService.
func (s *RefreshService) Rotate(ctx context.Context, raw string) (port.Rotation, error) {
	token, err := s.tokens.FindByHash(ctx, refreshDigest(raw))
	if err != nil {
		return port.Rotation{}, err
	}
	now := s.clock.Now().UTC()
	if !now.Before(token.ExpiresAt) {
		return port.Rotation{}, domain.ErrRefreshInvalid
	}
	if err := s.sessions.Validate(ctx, token.SessionID, token.UserID); err != nil {
		if apperror.KindOf(err) == apperror.KindUnauthorized {
			return port.Rotation{}, domain.ErrRefreshInvalid
		}
		return port.Rotation{}, err
	}
	if token.UsedAt != nil {
		if now.Sub(*token.UsedAt) <= refreshReuseGrace {
			return port.Rotation{}, domain.ErrRefreshInProgress
		}
		err := s.sessions.Revoke(ctx, token.UserID, token.SessionID, now)
		if err != nil && !errors.Is(err, domain.ErrSessionNotFound) {
			return port.Rotation{}, err
		}
		return port.Rotation{}, domain.ErrRefreshInvalid
	}

	next := ""
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		won, err := s.tokens.MarkUsed(ctx, token.ID, now)
		if err != nil {
			return err
		}
		if !won {
			return domain.ErrRefreshInProgress
		}
		next, err = s.Issue(ctx, token.SessionID, token.SessionExpiresAt)
		return err
	})
	if err != nil {
		return port.Rotation{}, err
	}
	return port.Rotation{Token: next, UserID: token.UserID, SessionID: token.SessionID}, nil
}

// Close implements port.RefreshService. The token may be current, spent or expired: its session is closed anyway,
// so that a sign-out reaches a session whose access token has lapsed. An unknown token closes nothing, and neither
// does a session that is already closed; found reports whether this call closed a session.
func (s *RefreshService) Close(ctx context.Context, raw string) (userID, sessionID uuid.UUID, found bool, err error) {
	token, err := s.tokens.FindByHash(ctx, refreshDigest(raw))
	if errors.Is(err, domain.ErrRefreshInvalid) {
		return uuid.Nil, uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, false, err
	}
	err = s.sessions.Revoke(ctx, token.UserID, token.SessionID, s.clock.Now().UTC())
	if errors.Is(err, domain.ErrSessionNotFound) {
		return uuid.Nil, uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, false, err
	}
	return token.UserID, token.SessionID, true, nil
}

func refreshDigest(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
