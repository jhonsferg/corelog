package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/user/application/port"
	"github.com/jhonsferg/corelog/modules/user/domain"
)

// refreshClock is a clock the tests move by hand.
type refreshClock struct{ now time.Time }

func (c *refreshClock) Now() time.Time { return c.now }

// passThroughTx runs the transaction body without a database.
type passThroughTx struct{}

func (passThroughTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// fakeRefreshRepo keeps refresh tokens by digest. Like the SQL repository it reports the owner and the
// expiry of the session of each token.
type fakeRefreshRepo struct {
	tokens   map[string]*domain.RefreshToken
	sessions *fakeSessionRepo
	failFind error
}

func newFakeRefreshRepo(sessions *fakeSessionRepo) *fakeRefreshRepo {
	return &fakeRefreshRepo{tokens: make(map[string]*domain.RefreshToken), sessions: sessions}
}

func (r *fakeRefreshRepo) Create(_ context.Context, t *domain.RefreshToken) error {
	copied := *t
	r.tokens[t.Hash] = &copied
	return nil
}

func (r *fakeRefreshRepo) FindByHash(_ context.Context, hash string) (*domain.RefreshToken, error) {
	if r.failFind != nil {
		return nil, r.failFind
	}
	t, ok := r.tokens[hash]
	if !ok {
		return nil, domain.ErrRefreshInvalid
	}
	copied := *t
	if s, ok := r.sessions.sessions[t.SessionID]; ok {
		copied.UserID = s.UserID
		copied.SessionExpiresAt = s.ExpiresAt
	}
	return &copied, nil
}

func (r *fakeRefreshRepo) MarkUsed(_ context.Context, id uuid.UUID, now time.Time) (bool, error) {
	for _, t := range r.tokens {
		if t.ID == id {
			if t.UsedAt != nil {
				return false, nil
			}
			t.UsedAt = &now
			return true, nil
		}
	}
	return false, nil
}

var _ port.RefreshTokenRepository = (*fakeRefreshRepo)(nil)

type refreshFixture struct {
	clock    *refreshClock
	sessions *fakeSessionRepo
	tokens   *fakeRefreshRepo
	svc      *RefreshService
	userID   uuid.UUID
	session  uuid.UUID
}

// newRefreshFixture opens a session for a user with one first refresh token.
func newRefreshFixture(t *testing.T) (refreshFixture, string) {
	t.Helper()
	clk := &refreshClock{now: time.Now().UTC()}
	sessions := newFakeSessionRepo()
	tokens := newFakeRefreshRepo(sessions)
	svc := NewRefreshService(tokens, sessions, passThroughTx{}, clk, time.Hour)
	f := refreshFixture{clock: clk, sessions: sessions, tokens: tokens, svc: svc,
		userID: uuid.New(), session: uuid.New()}
	expires := clk.now.Add(24 * time.Hour)
	if err := sessions.Create(context.Background(), &domain.Session{
		ID: f.session, UserID: f.userID, CreatedAt: clk.now, LastSeenAt: clk.now, ExpiresAt: expires,
	}); err != nil {
		t.Fatal(err)
	}
	first, err := svc.Issue(context.Background(), f.session, expires)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	return f, first
}

func (f refreshFixture) active(t *testing.T) bool {
	t.Helper()
	s := f.sessions.sessions[f.session]
	return s.RevokedAt == nil
}

func TestRefreshRotate_ReuseWithinGraceIsInProgress(t *testing.T) {
	f, first := newRefreshFixture(t)
	ctx := context.Background()

	rotation, err := f.svc.Rotate(ctx, first)
	if err != nil {
		t.Fatalf("first rotation: %v", err)
	}
	if rotation.Token == "" || rotation.UserID != f.userID || rotation.SessionID != f.session {
		t.Fatalf("rotation = %+v", rotation)
	}

	f.clock.now = f.clock.now.Add(refreshReuseGrace)
	_, err = f.svc.Rotate(ctx, first)
	if !errors.Is(err, domain.ErrRefreshInProgress) {
		t.Fatalf("reuse within grace: want ErrRefreshInProgress, got %v", err)
	}
	if !f.active(t) {
		t.Fatal("a reuse within the grace period must keep the session open")
	}
	if _, err := f.svc.Rotate(ctx, rotation.Token); err != nil {
		t.Fatalf("successor must still rotate after the grace reuse: %v", err)
	}
}

func TestRefreshRotate_ReuseAfterGraceRevokesSession(t *testing.T) {
	f, first := newRefreshFixture(t)
	ctx := context.Background()

	rotation, err := f.svc.Rotate(ctx, first)
	if err != nil {
		t.Fatalf("first rotation: %v", err)
	}

	f.clock.now = f.clock.now.Add(refreshReuseGrace + time.Second)
	_, err = f.svc.Rotate(ctx, first)
	if !errors.Is(err, domain.ErrRefreshInvalid) {
		t.Fatalf("reuse after grace: want ErrRefreshInvalid, got %v", err)
	}
	if f.active(t) {
		t.Fatal("a token reused after the grace period must revoke its session")
	}
	if _, err := f.svc.Rotate(ctx, rotation.Token); !errors.Is(err, domain.ErrRefreshInvalid) {
		t.Fatalf("successor of a revoked session: want ErrRefreshInvalid, got %v", err)
	}
}

func TestRefreshRotate_ExpiredTokenIsInvalidWithoutRevoking(t *testing.T) {
	f, first := newRefreshFixture(t)
	f.clock.now = f.clock.now.Add(time.Hour + time.Second)

	if _, err := f.svc.Rotate(context.Background(), first); !errors.Is(err, domain.ErrRefreshInvalid) {
		t.Fatalf("expired token: want ErrRefreshInvalid, got %v", err)
	}
	if !f.active(t) {
		t.Fatal("an expired token alone must not revoke the session")
	}
}

func TestRefreshClose_CookieOnlyRevokesItsSession(t *testing.T) {
	f, first := newRefreshFixture(t)
	ctx := context.Background()

	userID, sessionID, found, err := f.svc.Close(ctx, first)
	if err != nil || !found || userID != f.userID || sessionID != f.session {
		t.Fatalf("close: user %v session %v found %v err %v", userID, sessionID, found, err)
	}
	if f.active(t) {
		t.Fatal("the session of the cookie must be revoked")
	}
	if _, _, found, err := f.svc.Close(ctx, first); err != nil || found {
		t.Fatalf("closing an already closed session: found %v err %v, want false and nil", found, err)
	}
}

func TestRefreshClose_ReusedCookieStillRevokesItsSession(t *testing.T) {
	f, first := newRefreshFixture(t)
	ctx := context.Background()
	rotation, err := f.svc.Rotate(ctx, first)
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}

	_, sessionID, found, err := f.svc.Close(ctx, first)
	if err != nil || !found || sessionID != f.session {
		t.Fatalf("close with a spent token: session %v found %v err %v", sessionID, found, err)
	}
	if f.active(t) {
		t.Fatal("a spent token must still revoke its session")
	}
	if _, err := f.svc.Rotate(ctx, rotation.Token); !errors.Is(err, domain.ErrRefreshInvalid) {
		t.Fatalf("successor after sign-out: want ErrRefreshInvalid, got %v", err)
	}
}

func TestRefreshClose_ExpiredCookieStillRevokesItsSession(t *testing.T) {
	f, first := newRefreshFixture(t)
	f.clock.now = f.clock.now.Add(time.Hour + time.Second)

	_, sessionID, found, err := f.svc.Close(context.Background(), first)
	if err != nil || !found || sessionID != f.session {
		t.Fatalf("close with an expired token: session %v found %v err %v", sessionID, found, err)
	}
	if f.active(t) {
		t.Fatal("an expired token must still revoke its session")
	}
}

func TestRefreshClose_UnknownTokenClosesNothing(t *testing.T) {
	f, _ := newRefreshFixture(t)

	_, _, found, err := f.svc.Close(context.Background(), "never-issued")
	if err != nil || found {
		t.Fatalf("unknown token: found %v err %v, want false and nil", found, err)
	}
	if !f.active(t) {
		t.Fatal("an unknown token must not touch any session")
	}
}

func TestRefreshClose_InfrastructureErrorIsReturned(t *testing.T) {
	f, first := newRefreshFixture(t)
	boom := errors.New("connection refused")
	f.tokens.failFind = boom

	if _, _, _, err := f.svc.Close(context.Background(), first); !errors.Is(err, boom) {
		t.Fatalf("want the infrastructure error, got %v", err)
	}
	if !f.active(t) {
		t.Fatal("a failed lookup must not revoke anything")
	}
}
