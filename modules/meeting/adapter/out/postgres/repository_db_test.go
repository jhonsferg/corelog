package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/platform/database"

	"github.com/jhonsferg/corelog/modules/meeting/adapter/out/postgres"
	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
	"github.com/jhonsferg/corelog/platform/database/testdb"
)

// Integration tests run against PostgreSQL with every migration of the monolith applied. They skip when
// CORELOG_TEST_DATABASE_URL is not set.
type fixture struct {
	t     *testing.T
	db    *sqlx.DB
	repo  *postgres.Repository
	org   uuid.UUID
	ana   uuid.UUID
	luis  uuid.UUID
	room  *domain.Room
	clock time.Time
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db := testdb.New(t)

	f := &fixture{t: t, db: db, repo: postgres.NewRepository(db), org: uuid.New(), ana: uuid.New(),
		luis: uuid.New(), clock: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	mustExec(t, db, `INSERT INTO users (id, name, display_name, email, password_hash, role) VALUES ($1, 'Ana Pérez', 'Ana', $2, 'x', 'user'), ($3, 'Luis Ruiz', 'Luis', $4, 'x', 'user')`,
		f.ana, "ana-"+f.ana.String()+"@test.invalid", f.luis, "luis-"+f.luis.String()+"@test.invalid")
	mustExec(t, db, `INSERT INTO organizations (id, slug, name) VALUES ($1, $2, 'Org')`,
		f.org, "org-"+f.org.String()[:8])
	mustExec(t, db, `INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, 'owner'), ($1, $3, 'member')`,
		f.org, f.ana, f.luis)

	f.room = &domain.Room{
		ID: uuid.New(), OrganizationID: f.org, Slug: "abcdefgh2345", Kind: domain.KindPersistent,
		Title: "Semanal", OwnerID: f.ana, LobbyPolicy: domain.LobbyOrgSkips, GuestPolicy: domain.GuestLink,
		MaxParticipants: 50, CreatedAt: f.clock, UpdatedAt: f.clock,
	}
	if err := f.repo.CreateRoom(context.Background(), f.room); err != nil {
		t.Fatalf("create room: %v", err)
	}
	return f
}

func mustExec(t *testing.T, db *sqlx.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("exec: %v\n%s", err, q)
	}
}

var bg = context.Background()

func TestSlugIsUniqueAndCaseInsensitive(t *testing.T) {
	f := setup(t)
	dup := *f.room
	dup.ID = uuid.New()
	dup.Slug = "abcdefgh2345"
	if err := f.repo.CreateRoom(bg, &dup); err != port.ErrSlugTaken {
		t.Fatalf("duplicate slug: %v", err)
	}
	got, err := f.repo.RoomBySlug(bg, "ABCDEFGH2345")
	if err != nil || got.ID != f.room.ID {
		t.Fatalf("lookup in upper case: %v", err)
	}
	if _, err := f.repo.RoomBySlug(bg, "zzzzzzzzzzzz"); err != domain.ErrNotFound {
		t.Fatalf("missing room: %v", err)
	}
}

func TestOnlyOneOpenSessionPerRoom(t *testing.T) {
	f := setup(t)
	first := domain.Session{ID: uuid.New(), RoomID: f.room.ID, StartedAt: f.clock, StartedBy: &f.ana}
	if err := f.repo.CreateSession(bg, first); err != nil {
		t.Fatalf("first session: %v", err)
	}
	second := domain.Session{ID: uuid.New(), RoomID: f.room.ID, StartedAt: f.clock}
	if err := f.repo.CreateSession(bg, second); err != port.ErrBusy {
		t.Fatalf("second open session must be busy, got %v", err)
	}
	if err := f.repo.CloseSession(bg, first.ID, f.clock.Add(time.Minute), domain.EndByHost); err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := f.repo.CreateSession(bg, second); err != nil {
		t.Fatalf("session after close: %v", err)
	}
	open, err := f.repo.OpenSession(bg, f.room.ID)
	if err != nil || open == nil || open.ID != second.ID {
		t.Fatalf("open session = %+v, %v", open, err)
	}
}

func TestParticipantsCarryNamesAndLeaveState(t *testing.T) {
	f := setup(t)
	sess := domain.Session{ID: uuid.New(), RoomID: f.room.ID, StartedAt: f.clock}
	if err := f.repo.CreateSession(bg, sess); err != nil {
		t.Fatal(err)
	}
	ana := uuid.New()
	guest := uuid.New()
	joined := f.clock
	if err := f.repo.CreateParticipant(bg, domain.Participant{ID: ana, SessionID: sess.ID, UserID: &f.ana,
		Role: domain.RoleHost, JoinedAt: &joined}); err != nil {
		t.Fatalf("create host: %v", err)
	}
	if err := f.repo.CreateParticipant(bg, domain.Participant{ID: guest, SessionID: sess.ID, GuestName: "Visitante",
		Role: domain.RoleGuest, JoinedAt: &joined}); err != nil {
		t.Fatalf("create guest: %v", err)
	}
	rows, err := f.repo.ActiveParticipants(bg, sess.ID)
	if err != nil || len(rows) != 2 {
		t.Fatalf("active = %+v, %v", rows, err)
	}
	names := map[string]bool{}
	for _, r := range rows {
		names[r.Name] = true
	}
	if !names["Ana Pérez"] || !names["Visitante"] {
		t.Fatalf("names = %v", names)
	}

	if err := f.repo.MarkLeft(bg, guest, f.clock.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.MarkLeft(bg, guest, f.clock.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	rows, _ = f.repo.ActiveParticipants(bg, sess.ID)
	if len(rows) != 1 {
		t.Fatalf("after leave = %d", len(rows))
	}
	p, err := f.repo.ParticipantInRoom(bg, f.room.ID, guest)
	if err != nil || p.LeftAt == nil || !p.LeftAt.Equal(f.clock.Add(time.Minute)) {
		t.Fatalf("left_at must keep the first instant: %+v, %v", p, err)
	}
	if _, err := f.repo.ParticipantInRoom(bg, uuid.New(), ana); err != domain.ErrNotFound {
		t.Fatalf("participant in another room: %v", err)
	}
}

func TestLobbyTicketIsConsumedOnce(t *testing.T) {
	f := setup(t)
	req := domain.NewLobbyRequest(f.room.ID, nil, "Visitante", "hash-1", f.clock)
	if err := f.repo.CreateLobbyRequest(bg, req); err != nil {
		t.Fatal(err)
	}
	stored, err := f.repo.LobbyByTicketHash(bg, "hash-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := stored.Admit(f.ana, f.clock); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.SaveLobbyRequest(bg, stored); err != nil {
		t.Fatal(err)
	}
	ok, err := f.repo.ConsumeLobbyRequest(bg, req.ID, f.clock)
	if err != nil || !ok {
		t.Fatalf("first consume = %t, %v", ok, err)
	}
	ok, err = f.repo.ConsumeLobbyRequest(bg, req.ID, f.clock)
	if err != nil || ok {
		t.Fatalf("second consume must not succeed: %t, %v", ok, err)
	}
	if _, err := f.repo.LobbyByTicketHash(bg, "no-existe"); err != domain.ErrNotFound {
		t.Fatalf("unknown ticket: %v", err)
	}
}

func TestMembershipIgnoresDeletedOrganizations(t *testing.T) {
	f := setup(t)
	ok, err := f.repo.IsMember(bg, f.org, f.luis)
	if err != nil || !ok {
		t.Fatalf("member = %t, %v", ok, err)
	}
	outsider := uuid.New()
	if ok, _ := f.repo.IsMember(bg, f.org, outsider); ok {
		t.Fatal("non member reported as member")
	}
	mustExec(t, f.db, `UPDATE organizations SET deleted_at = now() WHERE id = $1`, f.org)
	if ok, _ := f.repo.IsMember(bg, f.org, f.luis); ok {
		t.Fatal("deleted organization must not grant membership")
	}
}

func TestInvitationUpsertKeepsOneRow(t *testing.T) {
	f := setup(t)
	if err := f.repo.UpsertUserInvitation(bg, f.room.ID, f.luis, domain.RoleCohost); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.UpsertUserInvitation(bg, f.room.ID, f.luis, domain.RoleMember); err != nil {
		t.Fatal(err)
	}
	role, ok, err := f.repo.InvitationRole(bg, f.room.ID, f.luis)
	if err != nil || !ok || role != domain.RoleMember {
		t.Fatalf("role = %s %t %v", role, ok, err)
	}
	var n int
	if err := f.db.Get(&n, `SELECT count(*) FROM meeting_invitations WHERE room_id = $1`, f.room.ID); err != nil || n != 1 {
		t.Fatalf("rows = %d, %v", n, err)
	}
}

func TestOutboxEventIsWrittenInTheSameTransaction(t *testing.T) {
	f := setup(t)
	pub := postgres.NewEventPublisher(f.db)
	org := f.org
	id := f.room.ID
	// The publisher only works inside a unit of work, as in the use cases.
	err := database.NewTxManager(f.db).InTx(bg, func(ctx context.Context) error {
		return pub.Publish(ctx, port.Event{Type: "meeting.ended", EntityType: "meeting_session", EntityID: &id,
			OrgID: &org, Payload: map[string]any{"room_id": id}})
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	var typ string
	var orgID uuid.UUID
	if err := f.db.QueryRow(`SELECT type, org_id FROM domain_events WHERE type = 'meeting.ended'`).Scan(&typ, &orgID); err != nil {
		t.Fatalf("event row: %v", err)
	}
	if typ != "meeting.ended" || orgID != org {
		t.Fatalf("event = %s %s", typ, orgID)
	}
}
