package usecase_test

import (
	"bytes"
	"context"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	apperror "github.com/jhonsferg/corelog/platform/apperror"

	"github.com/jhonsferg/corelog/modules/meeting/adapter/out/mediafake"
	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/application/usecase"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

// memRepo is an in-memory port.Repository. It mirrors the constraints of the PostgreSQL schema that the use cases rely
// on: one open session per room, unique slugs, single use of lobby tickets.
type memRepo struct {
	mu           sync.Mutex
	rooms        map[uuid.UUID]*domain.Room
	slugs        map[string]uuid.UUID
	members      map[uuid.UUID]map[uuid.UUID]bool
	names        map[uuid.UUID]string
	invitations  map[string]domain.Role
	sessions     map[uuid.UUID]*domain.Session
	sessionOrder []uuid.UUID
	participants map[uuid.UUID]*domain.Participant
	partOrder    []uuid.UUID
	lobby        map[uuid.UUID]*domain.LobbyRequest
	ticketIdx    map[string]uuid.UUID
}

func newMemRepo() *memRepo {
	return &memRepo{
		rooms:        map[uuid.UUID]*domain.Room{},
		slugs:        map[string]uuid.UUID{},
		members:      map[uuid.UUID]map[uuid.UUID]bool{},
		names:        map[uuid.UUID]string{},
		invitations:  map[string]domain.Role{},
		sessions:     map[uuid.UUID]*domain.Session{},
		participants: map[uuid.UUID]*domain.Participant{},
		lobby:        map[uuid.UUID]*domain.LobbyRequest{},
		ticketIdx:    map[string]uuid.UUID{},
	}
}

func copyRoom(r *domain.Room) *domain.Room { c := *r; return &c }

func (m *memRepo) LinksInOrganization(context.Context, uuid.UUID, *uuid.UUID, *uuid.UUID) (bool, error) {
	return true, nil
}

func (m *memRepo) CreateRoom(_ context.Context, r *domain.Room) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := strings.ToLower(r.Slug)
	if _, taken := m.slugs[key]; taken {
		return port.ErrSlugTaken
	}
	m.slugs[key] = r.ID
	m.rooms[r.ID] = copyRoom(r)
	return nil
}

func (m *memRepo) RoomBySlug(_ context.Context, slug string) (*domain.Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.slugs[strings.ToLower(slug)]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return copyRoom(m.rooms[id]), nil
}

func (m *memRepo) RoomByID(_ context.Context, id uuid.UUID) (*domain.Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rooms[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return copyRoom(r), nil
}

func (m *memRepo) ListRooms(_ context.Context, org uuid.UUID, now time.Time, limit int) ([]domain.Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Room
	for _, r := range m.rooms {
		if r.OrganizationID != org || r.Ended() || r.Expired(now) {
			continue
		}
		out = append(out, *copyRoom(r))
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID.String() > out[j].ID.String()
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *memRepo) SaveRoom(_ context.Context, r *domain.Room) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rooms[r.ID] = copyRoom(r)
	return nil
}

func (m *memRepo) addMember(org, user uuid.UUID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.members[org] == nil {
		m.members[org] = map[uuid.UUID]bool{}
	}
	m.members[org][user] = true
}

func (m *memRepo) IsMember(_ context.Context, org, user uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.members[org][user], nil
}

func (m *memRepo) UserName(_ context.Context, user uuid.UUID) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.names[user], nil
}

func (m *memRepo) InvitationRole(_ context.Context, room, user uuid.UUID) (domain.Role, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.invitations[room.String()+"/"+user.String()]
	return r, ok, nil
}

func (m *memRepo) UpsertUserInvitation(_ context.Context, room, user uuid.UUID, role domain.Role) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.invitations[room.String()+"/"+user.String()] = role
	return nil
}

func (m *memRepo) openSessionLocked(room uuid.UUID) *domain.Session {
	for _, id := range m.sessionOrder {
		s := m.sessions[id]
		if s.RoomID == room && s.Open() {
			return s
		}
	}
	return nil
}

func (m *memRepo) OpenSession(_ context.Context, room uuid.UUID) (*domain.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.openSessionLocked(room)
	if s == nil {
		return nil, nil
	}
	c := *s
	return &c, nil
}

func (m *memRepo) CreateSession(_ context.Context, s domain.Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.openSessionLocked(s.RoomID) != nil {
		return port.ErrBusy
	}
	c := s
	m.sessions[s.ID] = &c
	m.sessionOrder = append(m.sessionOrder, s.ID)
	return nil
}

func (m *memRepo) CloseSession(_ context.Context, id uuid.UUID, at time.Time, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[id]
	s.EndedAt = &at
	s.EndReason = reason
	return nil
}

func (m *memRepo) SetPeak(_ context.Context, id uuid.UUID, count int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if count > m.sessions[id].PeakParticipants {
		m.sessions[id].PeakParticipants = count
	}
	return nil
}

func (m *memRepo) CreateParticipant(_ context.Context, p domain.Participant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := p
	m.participants[p.ID] = &c
	m.partOrder = append(m.partOrder, p.ID)
	return nil
}

func (m *memRepo) ParticipantInRoom(_ context.Context, room, id uuid.UUID) (domain.Participant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.participants[id]
	if !ok || m.sessions[p.SessionID].RoomID != room {
		return domain.Participant{}, domain.ErrNotFound
	}
	return *p, nil
}

func (m *memRepo) SetParticipantRole(_ context.Context, id uuid.UUID, role domain.Role) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.participants[id].Role = role
	return nil
}

func (m *memRepo) MarkJoined(_ context.Context, id uuid.UUID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.participants[id]; ok && p.JoinedAt == nil {
		p.JoinedAt = &at
	}
	return nil
}

func (m *memRepo) MarkLeft(_ context.Context, id uuid.UUID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.participants[id]; ok && p.LeftAt == nil {
		p.LeftAt = &at
	}
	return nil
}

func (m *memRepo) ActiveParticipants(_ context.Context, session uuid.UUID) ([]port.ParticipantRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []port.ParticipantRow
	for _, id := range m.partOrder {
		p := m.participants[id]
		if p.SessionID != session || !p.Present() {
			continue
		}
		name := p.GuestName
		if p.UserID != nil {
			name = m.names[*p.UserID]
		}
		out = append(out, port.ParticipantRow{Participant: *p, Name: name})
	}
	return out, nil
}

func (m *memRepo) LeaveAll(_ context.Context, session uuid.UUID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.participants {
		if p.SessionID == session && p.Present() {
			t := at
			p.LeftAt = &t
		}
	}
	return nil
}

func (m *memRepo) CreateLobbyRequest(_ context.Context, req domain.LobbyRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := req
	m.lobby[req.ID] = &c
	m.ticketIdx[req.TicketHash] = req.ID
	return nil
}

func (m *memRepo) LobbyByTicketHash(_ context.Context, hash string) (*domain.LobbyRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.ticketIdx[hash]
	if !ok {
		return nil, domain.ErrNotFound
	}
	c := *m.lobby[id]
	return &c, nil
}

func (m *memRepo) LobbyInRoom(_ context.Context, room, id uuid.UUID) (*domain.LobbyRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	req, ok := m.lobby[id]
	if !ok || req.RoomID != room {
		return nil, domain.ErrNotFound
	}
	c := *req
	return &c, nil
}

func (m *memRepo) SaveLobbyRequest(_ context.Context, req *domain.LobbyRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := *req
	m.lobby[req.ID] = &c
	return nil
}

func (m *memRepo) ConsumeLobbyRequest(_ context.Context, id uuid.UUID, at time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	req := m.lobby[id]
	if req.Status != domain.LobbyAdmitted || req.ConsumedAt != nil {
		return false, nil
	}
	req.ConsumedAt = &at
	return true, nil
}

func (m *memRepo) PendingLobby(_ context.Context, room uuid.UUID) ([]port.LobbyRequestRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []port.LobbyRequestRow
	for _, r := range m.lobby {
		if r.RoomID == room && r.Status == domain.LobbyPending {
			out = append(out, port.LobbyRequestRow{LobbyRequest: *r, Name: r.GuestName})
		}
	}
	return out, nil
}

// memTx runs the unit of work directly: the in-memory repository has no transactions to roll back.
type memTx struct{}

func (memTx) InTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

// memEvents records published events.
type memEvents struct {
	mu     sync.Mutex
	events []port.Event
}

func (e *memEvents) Publish(_ context.Context, ev port.Event) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.events = append(e.events, ev)
	return nil
}

func (e *memEvents) Types() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]string, 0, len(e.events))
	for _, ev := range e.events {
		out = append(out, ev.Type)
	}
	return out
}

// fakeClock is a clock the tests move by hand.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time      { return c.now }
func (c *fakeClock) Add(d time.Duration) { c.now = c.now.Add(d) }

// deterministicRand supplies bytes for slugs and tickets. It repeats a counter so the values differ between calls.
type deterministicRand struct{ buf *bytes.Buffer }

func newDeterministicRand() *deterministicRand {
	var b bytes.Buffer
	for i := 0; i < 4096; i++ {
		b.WriteByte(byte(i*37 + 11))
	}
	return &deterministicRand{buf: &b}
}

func (r *deterministicRand) Read(p []byte) (int, error) { return r.buf.Read(p) }

// harness wires the service with in-memory adapters and a fake media provider.
type harness struct {
	t      *testing.T
	svc    *usecase.Service
	repo   *memRepo
	media  *mediafake.Provider
	events *memEvents
	clock  *fakeClock

	org    uuid.UUID
	owner  uuid.UUID
	member uuid.UUID
	other  uuid.UUID // member of another organization only
	outsid uuid.UUID // user without any membership
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{
		t:      t,
		repo:   newMemRepo(),
		media:  mediafake.New("wss://media.test.invalid"),
		events: &memEvents{},
		clock:  &fakeClock{now: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)},
		org:    uuid.New(),
		owner:  uuid.New(),
		member: uuid.New(),
		other:  uuid.New(),
		outsid: uuid.New(),
	}
	h.repo.names[h.owner] = "Ana"
	h.repo.names[h.member] = "Luis"
	h.repo.addMember(h.org, h.owner)
	h.repo.addMember(h.org, h.member)
	otherOrg := uuid.New()
	h.repo.addMember(otherOrg, h.other)
	h.svc = usecase.New(h.repo, memTx{}, h.events, h.media, h.clock, newDeterministicRand(), usecase.Settings{
		PublicURL:              "https://corelog.test/",
		TokenTTL:               10 * time.Minute,
		DefaultMaxParticipants: 50,
	})
	return h
}

// room creates a room as the owner with the given input and returns its slug.
func (h *harness) room(in port.CreateRoomInput) port.RoomView {
	h.t.Helper()
	if in.OrganizationID == uuid.Nil {
		in.OrganizationID = h.org
	}
	if in.Kind == "" {
		in.Kind = domain.KindPersistent
	}
	if in.Title == "" {
		in.Title = "Sala de prueba"
	}
	view, err := h.svc.CreateRoom(context.Background(), h.owner, in)
	if err != nil {
		h.t.Fatalf("create room: %v", err)
	}
	return view
}

// mustCode fails the test unless err carries the given stable code.
func mustCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want error %s, got nil", code)
	}
	if got := codeOf(err); got != code {
		t.Fatalf("want code %s, got %s (%v)", code, got, err)
	}
}

func codeOf(err error) string { return apperror.CodeOf(err) }
