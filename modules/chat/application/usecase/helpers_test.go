package usecase_test

import (
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/chat/adapter/out/postgres"
	"github.com/jhonsferg/corelog/modules/chat/application/usecase"
	"github.com/jhonsferg/corelog/modules/chat/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/database/testdb"
)

var epoch = time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)

// sent is one live event the service handed to the broadcaster.
type sent struct {
	users   []uuid.UUID
	typ     string
	payload map[string]any
}

// bus records the broadcasts instead of delivering them.
type bus struct {
	mu     sync.Mutex
	events []sent
}

func (b *bus) Broadcast(users []uuid.UUID, typ string, payload map[string]any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, sent{users: users, typ: typ, payload: payload})
}

// take returns the events recorded since the last call and forgets them.
func (b *bus) take() []sent {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.events
	b.events = nil
	return out
}

// env is one migrated test schema with the real PostgreSQL store behind the chat service.
type env struct {
	t    *testing.T
	db   *sqlx.DB
	svc  *usecase.Service
	bus  *bus
	tick atomic.Int64
}

// newEnv builds the service over a fresh schema. Every call to the clock advances it by one second, so the order of
// creation is deterministic. The test is skipped without CORELOG_TEST_DATABASE_URL.
func newEnv(t *testing.T) *env {
	t.Helper()
	db := testdb.New(t)
	e := &env{t: t, db: db, bus: &bus{}}
	e.svc = usecase.New(postgres.New(db), usecase.Options{
		Broadcaster: e.bus,
		Now:         func() time.Time { return epoch.Add(time.Duration(e.tick.Add(1)) * time.Second) },
		NewID:       uuid.New,
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	return e
}

func (e *env) exec(query string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(query, args...); err != nil {
		e.t.Fatalf("seed: %v", err)
	}
}

// org creates an organization.
func (e *env) org() uuid.UUID {
	e.t.Helper()
	id := uuid.New()
	e.exec(`INSERT INTO organizations (id, slug, name) VALUES ($1, $2, 'Org')`,
		id, "org-"+strings.ReplaceAll(id.String(), "-", "")[:12])
	return id
}

// user creates an active user. A non-empty orgRole also makes it an active member of the organization.
func (e *env) user(org uuid.UUID, orgRole string) uuid.UUID {
	e.t.Helper()
	id := uuid.New()
	e.exec(`INSERT INTO users (id, name, display_name, email, password_hash, role) VALUES ($1, 'Test', 'Test', $2, 'x', 'user')`,
		id, id.String()+"@example.test")
	if orgRole != "" {
		e.exec(`INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, $3)`, org, id, orgRole)
	}
	return id
}

// deactivate marks the user as deactivated, which the directory treats as inactive everywhere.
func (e *env) deactivate(id uuid.UUID) {
	e.t.Helper()
	e.exec(`UPDATE users SET deactivated_at = now() WHERE id = $1`, id)
}

// team creates a team of the organization with the given members.
func (e *env) team(org uuid.UUID, members ...uuid.UUID) uuid.UUID {
	e.t.Helper()
	id := uuid.New()
	e.exec(`INSERT INTO teams (id, organization_id, name) VALUES ($1, $2, $3)`, id, org, "team-"+id.String())
	for _, m := range members {
		e.exec(`INSERT INTO team_members (team_id, user_id, role) VALUES ($1, $2, 'member')`, id, m)
	}
	return id
}

// project creates a project of the organization with the given members.
func (e *env) project(org uuid.UUID, lead uuid.UUID, members ...uuid.UUID) uuid.UUID {
	e.t.Helper()
	id := uuid.New()
	e.exec(`INSERT INTO projects (id, organization_id, key, name, lead_id) VALUES ($1, $2, $3, 'Proyecto', $4)`,
		id, org, "P"+strings.ReplaceAll(id.String(), "-", "")[:8], lead)
	for _, m := range members {
		e.exec(`INSERT INTO project_members (project_id, user_id, role) VALUES ($1, $2, 'contributor')`, id, m)
	}
	return id
}

// as returns the actor of a user acting in an organization.
func as(user, org uuid.UUID) domain.Actor {
	return domain.Actor{UserID: user, OrgID: org}
}

// must fails the test when err is set and returns the value otherwise.
func must[T any](t *testing.T, v T, err error) T {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return v
}

// wantKind asserts that err is an application error of the given kind.
func wantKind(t *testing.T, err error, want apperror.Kind) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want kind %s", want)
	}
	if got := apperror.KindOf(err); got != want {
		t.Fatalf("error kind = %s (%v), want %s", got, err, want)
	}
}

// wantNotFound asserts the not-found answer that hides a conversation from a non-member.
func wantNotFound(t *testing.T, err error) { t.Helper(); wantKind(t, err, apperror.KindNotFound) }

func ptr[T any](v T) *T { return &v }

// noErr fails the test when err is set.
func noErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
