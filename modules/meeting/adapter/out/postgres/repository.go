// Package postgres implements the meeting repository and the outbox event publisher on PostgreSQL. It writes the
// meeting_* tables of the module and reads users, organizations and organization_members from the shared schema.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/platform/database"

	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

// Repository stores meeting rows. Every method joins the transaction of the context, if any.
type Repository struct {
	db *sqlx.DB
}

// NewRepository returns a repository bound to db.
func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

var _ port.Repository = (*Repository)(nil)

func (r *Repository) q(ctx context.Context) sqlx.ExtContext { return database.Executor(ctx, r.db) }

// Constraint names of the unique indexes that carry meaning for the use cases.
const (
	constraintSlug        = "uq_meeting_rooms_slug"
	constraintOpenSession = "uq_meeting_sessions_open"
)

func isUniqueViolation(err error, constraint string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == constraint
}

// notFound maps a missing row to the domain error.
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

type roomRow struct {
	ID                  uuid.UUID      `db:"id"`
	OrganizationID      uuid.UUID      `db:"organization_id"`
	Slug                string         `db:"slug"`
	Kind                string         `db:"kind"`
	Title               string         `db:"title"`
	OwnerID             uuid.UUID      `db:"owner_id"`
	CalendarEventID     uuid.NullUUID  `db:"calendar_event_id"`
	ProjectID           uuid.NullUUID  `db:"project_id"`
	LobbyPolicy         string         `db:"lobby_policy"`
	GuestPolicy         string         `db:"guest_policy"`
	PasscodeHash        sql.NullString `db:"passcode_hash"`
	PasscodeFailures    int            `db:"passcode_failures"`
	PasscodeLockedUntil sql.NullTime   `db:"passcode_locked_until"`
	Locked              bool           `db:"locked"`
	MaxParticipants     int            `db:"max_participants"`
	StartsAt            sql.NullTime   `db:"starts_at"`
	ExpiresAt           sql.NullTime   `db:"expires_at"`
	EndedAt             sql.NullTime   `db:"ended_at"`
	CreatedAt           time.Time      `db:"created_at"`
	UpdatedAt           time.Time      `db:"updated_at"`
}

const roomColumns = `id, organization_id, slug, kind, title, owner_id, calendar_event_id, project_id, lobby_policy,
    guest_policy, passcode_hash, passcode_failures, passcode_locked_until, locked, max_participants, starts_at,
    expires_at, ended_at, created_at, updated_at`

func (r roomRow) toDomain() *domain.Room {
	room := &domain.Room{
		ID:               r.ID,
		OrganizationID:   r.OrganizationID,
		Slug:             r.Slug,
		Kind:             domain.Kind(r.Kind),
		Title:            r.Title,
		OwnerID:          r.OwnerID,
		LobbyPolicy:      domain.LobbyPolicy(r.LobbyPolicy),
		GuestPolicy:      domain.GuestPolicy(r.GuestPolicy),
		PasscodeHash:     r.PasscodeHash.String,
		PasscodeFailures: r.PasscodeFailures,
		Locked:           r.Locked,
		MaxParticipants:  r.MaxParticipants,
		CreatedAt:        r.CreatedAt.UTC(),
		UpdatedAt:        r.UpdatedAt.UTC(),
	}
	if r.CalendarEventID.Valid {
		id := r.CalendarEventID.UUID
		room.CalendarEventID = &id
	}
	if r.ProjectID.Valid {
		id := r.ProjectID.UUID
		room.ProjectID = &id
	}
	room.PasscodeLockedUntil = timePtr(r.PasscodeLockedUntil)
	room.StartsAt = timePtr(r.StartsAt)
	room.ExpiresAt = timePtr(r.ExpiresAt)
	room.EndedAt = timePtr(r.EndedAt)
	return room
}

func timePtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

func nullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

// LinksInOrganization implements port.Repository.
func (r *Repository) LinksInOrganization(ctx context.Context, orgID uuid.UUID, projectID, eventID *uuid.UUID) (bool, error) {
	var ok bool
	err := sqlx.GetContext(ctx, r.q(ctx), &ok, `
		SELECT ($2::uuid IS NULL OR EXISTS (SELECT 1 FROM projects WHERE id = $2 AND organization_id = $1))
		   AND ($3::uuid IS NULL OR EXISTS (SELECT 1 FROM calendar_events WHERE id = $3 AND organization_id = $1))`,
		orgID, nullUUID(projectID), nullUUID(eventID))
	if err != nil {
		return false, err
	}
	return ok, nil
}

// CreateRoom implements port.Repository.
func (r *Repository) CreateRoom(ctx context.Context, room *domain.Room) error {
	_, err := r.q(ctx).ExecContext(ctx, `
INSERT INTO meeting_rooms (id, organization_id, slug, kind, title, owner_id, calendar_event_id, project_id,
    lobby_policy, guest_policy, passcode_hash, passcode_failures, locked, max_participants, starts_at, expires_at,
    created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
		room.ID, room.OrganizationID, room.Slug, string(room.Kind), room.Title, room.OwnerID,
		nullUUID(room.CalendarEventID), nullUUID(room.ProjectID), string(room.LobbyPolicy), string(room.GuestPolicy),
		sql.NullString{String: room.PasscodeHash, Valid: room.PasscodeHash != ""}, room.PasscodeFailures, room.Locked,
		room.MaxParticipants, nullTime(room.StartsAt), nullTime(room.ExpiresAt), room.CreatedAt, room.UpdatedAt)
	if isUniqueViolation(err, constraintSlug) {
		return port.ErrSlugTaken
	}
	return err
}

// RoomBySlug implements port.Repository.
func (r *Repository) RoomBySlug(ctx context.Context, slug string) (*domain.Room, error) {
	var row roomRow
	err := sqlx.GetContext(ctx, r.q(ctx), &row,
		`SELECT `+roomColumns+` FROM meeting_rooms WHERE lower(slug) = lower($1)`, slug)
	if err != nil {
		return nil, notFound(err)
	}
	return row.toDomain(), nil
}

// RoomByID implements port.Repository.
func (r *Repository) RoomByID(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	var row roomRow
	err := sqlx.GetContext(ctx, r.q(ctx), &row, `SELECT `+roomColumns+` FROM meeting_rooms WHERE id = $1`, id)
	if err != nil {
		return nil, notFound(err)
	}
	return row.toDomain(), nil
}

// ListRooms implements port.Repository. Ended rooms and rooms expired at now are left out; the newest come first.
func (r *Repository) ListRooms(ctx context.Context, orgID uuid.UUID, now time.Time, limit int) ([]domain.Room, error) {
	var rows []roomRow
	err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `
SELECT `+roomColumns+` FROM meeting_rooms
WHERE organization_id = $1 AND ended_at IS NULL AND (expires_at IS NULL OR expires_at > $2)
ORDER BY created_at DESC, id DESC
LIMIT $3`, orgID, now, limit)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Room, 0, len(rows))
	for _, row := range rows {
		out = append(out, *row.toDomain())
	}
	return out, nil
}

// SaveRoom implements port.Repository. It writes the fields a use case changes after creation.
func (r *Repository) SaveRoom(ctx context.Context, room *domain.Room) error {
	_, err := r.q(ctx).ExecContext(ctx, `
UPDATE meeting_rooms
SET locked = $2, passcode_failures = $3, passcode_locked_until = $4, ended_at = $5, updated_at = $6
WHERE id = $1`,
		room.ID, room.Locked, room.PasscodeFailures, nullTime(room.PasscodeLockedUntil), nullTime(room.EndedAt),
		room.UpdatedAt)
	return err
}

// IsMember implements port.Repository.
func (r *Repository) IsMember(ctx context.Context, organizationID, userID uuid.UUID) (bool, error) {
	var ok bool
	err := sqlx.GetContext(ctx, r.q(ctx), &ok, `
SELECT EXISTS (
    SELECT 1 FROM organization_members m
    JOIN organizations o ON o.id = m.organization_id
    WHERE m.organization_id = $1 AND m.user_id = $2 AND o.deleted_at IS NULL)`, organizationID, userID)
	return ok, err
}

// UserName implements port.Repository. users.name holds the full name (kept by a trigger of the monolith).
func (r *Repository) UserName(ctx context.Context, userID uuid.UUID) (string, error) {
	var name string
	err := sqlx.GetContext(ctx, r.q(ctx), &name, `SELECT name FROM users WHERE id = $1`, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return name, err
}

// InvitationRole implements port.Repository.
func (r *Repository) InvitationRole(ctx context.Context, roomID, userID uuid.UUID) (domain.Role, bool, error) {
	var role string
	err := sqlx.GetContext(ctx, r.q(ctx), &role,
		`SELECT role FROM meeting_invitations WHERE room_id = $1 AND user_id = $2`, roomID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return domain.Role(role), true, nil
}

// UpsertUserInvitation implements port.Repository.
func (r *Repository) UpsertUserInvitation(ctx context.Context, roomID, userID uuid.UUID, role domain.Role) error {
	_, err := r.q(ctx).ExecContext(ctx, `
INSERT INTO meeting_invitations (id, room_id, user_id, role)
VALUES ($1, $2, $3, $4)
ON CONFLICT (room_id, user_id) WHERE user_id IS NOT NULL DO UPDATE SET role = EXCLUDED.role`,
		uuid.New(), roomID, userID, string(role))
	return err
}

type sessionRow struct {
	ID               uuid.UUID      `db:"id"`
	RoomID           uuid.UUID      `db:"room_id"`
	StartedAt        time.Time      `db:"started_at"`
	EndedAt          sql.NullTime   `db:"ended_at"`
	StartedBy        uuid.NullUUID  `db:"started_by"`
	EndReason        sql.NullString `db:"end_reason"`
	PeakParticipants int            `db:"peak_participants"`
}

// OpenSession implements port.Repository.
func (r *Repository) OpenSession(ctx context.Context, roomID uuid.UUID) (*domain.Session, error) {
	var row sessionRow
	err := sqlx.GetContext(ctx, r.q(ctx), &row, `
SELECT id, room_id, started_at, ended_at, started_by, end_reason, peak_participants
FROM meeting_sessions WHERE room_id = $1 AND ended_at IS NULL`, roomID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s := domain.Session{
		ID: row.ID, RoomID: row.RoomID, StartedAt: row.StartedAt.UTC(), EndedAt: timePtr(row.EndedAt),
		EndReason: row.EndReason.String, PeakParticipants: row.PeakParticipants,
	}
	if row.StartedBy.Valid {
		id := row.StartedBy.UUID
		s.StartedBy = &id
	}
	return &s, nil
}

// CreateSession implements port.Repository.
func (r *Repository) CreateSession(ctx context.Context, s domain.Session) error {
	_, err := r.q(ctx).ExecContext(ctx, `
INSERT INTO meeting_sessions (id, room_id, started_at, started_by) VALUES ($1, $2, $3, $4)`,
		s.ID, s.RoomID, s.StartedAt, nullUUID(s.StartedBy))
	if isUniqueViolation(err, constraintOpenSession) {
		return port.ErrBusy
	}
	return err
}

// CloseSession implements port.Repository.
func (r *Repository) CloseSession(ctx context.Context, sessionID uuid.UUID, at time.Time, reason string) error {
	_, err := r.q(ctx).ExecContext(ctx,
		`UPDATE meeting_sessions SET ended_at = $2, end_reason = $3 WHERE id = $1 AND ended_at IS NULL`,
		sessionID, at, reason)
	return err
}

// SetPeak implements port.Repository.
func (r *Repository) SetPeak(ctx context.Context, sessionID uuid.UUID, count int) error {
	_, err := r.q(ctx).ExecContext(ctx,
		`UPDATE meeting_sessions SET peak_participants = GREATEST(peak_participants, $2) WHERE id = $1`,
		sessionID, count)
	return err
}

// CreateParticipant implements port.Repository.
func (r *Repository) CreateParticipant(ctx context.Context, p domain.Participant) error {
	var guest sql.NullString
	if p.GuestName != "" {
		guest = sql.NullString{String: p.GuestName, Valid: true}
	}
	_, err := r.q(ctx).ExecContext(ctx, `
INSERT INTO meeting_participants (id, session_id, user_id, guest_name, role, joined_at, left_at, admitted_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		p.ID, p.SessionID, nullUUID(p.UserID), guest, string(p.Role), nullTime(p.JoinedAt), nullTime(p.LeftAt),
		nullUUID(p.AdmittedBy))
	return err
}

type participantRow struct {
	ID         uuid.UUID      `db:"id"`
	SessionID  uuid.UUID      `db:"session_id"`
	UserID     uuid.NullUUID  `db:"user_id"`
	GuestName  sql.NullString `db:"guest_name"`
	Role       string         `db:"role"`
	JoinedAt   sql.NullTime   `db:"joined_at"`
	LeftAt     sql.NullTime   `db:"left_at"`
	AdmittedBy uuid.NullUUID  `db:"admitted_by"`
}

func (p participantRow) toDomain() domain.Participant {
	out := domain.Participant{
		ID:        p.ID,
		SessionID: p.SessionID,
		GuestName: p.GuestName.String,
		Role:      domain.Role(p.Role),
		JoinedAt:  timePtr(p.JoinedAt),
		LeftAt:    timePtr(p.LeftAt),
	}
	if p.UserID.Valid {
		id := p.UserID.UUID
		out.UserID = &id
	}
	if p.AdmittedBy.Valid {
		id := p.AdmittedBy.UUID
		out.AdmittedBy = &id
	}
	return out
}

const participantColumns = `p.id, p.session_id, p.user_id, p.guest_name, p.role, p.joined_at, p.left_at, p.admitted_by`

// ParticipantInRoom implements port.Repository.
func (r *Repository) ParticipantInRoom(ctx context.Context, roomID, participantID uuid.UUID) (domain.Participant, error) {
	var row participantRow
	err := sqlx.GetContext(ctx, r.q(ctx), &row, `
SELECT `+participantColumns+`
FROM meeting_participants p
JOIN meeting_sessions s ON s.id = p.session_id
WHERE s.room_id = $1 AND p.id = $2`, roomID, participantID)
	if err != nil {
		return domain.Participant{}, notFound(err)
	}
	return row.toDomain(), nil
}

// SetParticipantRole implements port.Repository.
func (r *Repository) SetParticipantRole(ctx context.Context, participantID uuid.UUID, role domain.Role) error {
	_, err := r.q(ctx).ExecContext(ctx,
		`UPDATE meeting_participants SET role = $2 WHERE id = $1`, participantID, string(role))
	return err
}

// MarkJoined implements port.Repository.
func (r *Repository) MarkJoined(ctx context.Context, participantID uuid.UUID, at time.Time) error {
	_, err := r.q(ctx).ExecContext(ctx,
		`UPDATE meeting_participants SET joined_at = $2 WHERE id = $1 AND joined_at IS NULL`, participantID, at)
	return err
}

// MarkLeft implements port.Repository.
func (r *Repository) MarkLeft(ctx context.Context, participantID uuid.UUID, at time.Time) error {
	_, err := r.q(ctx).ExecContext(ctx,
		`UPDATE meeting_participants SET left_at = $2 WHERE id = $1 AND left_at IS NULL`, participantID, at)
	return err
}

// ActiveParticipants implements port.Repository.
func (r *Repository) ActiveParticipants(ctx context.Context, sessionID uuid.UUID) ([]port.ParticipantRow, error) {
	type row struct {
		participantRow
		Name sql.NullString `db:"name"`
	}
	var rows []row
	err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `
SELECT `+participantColumns+`, COALESCE(u.name, p.guest_name, '') AS name
FROM meeting_participants p
LEFT JOIN users u ON u.id = p.user_id
WHERE p.session_id = $1 AND p.left_at IS NULL
ORDER BY p.joined_at NULLS LAST, p.created_at, p.id`, sessionID)
	if err != nil {
		return nil, err
	}
	out := make([]port.ParticipantRow, 0, len(rows))
	for _, rw := range rows {
		out = append(out, port.ParticipantRow{Participant: rw.toDomain(), Name: rw.Name.String})
	}
	return out, nil
}

// LeaveAll implements port.Repository.
func (r *Repository) LeaveAll(ctx context.Context, sessionID uuid.UUID, at time.Time) error {
	_, err := r.q(ctx).ExecContext(ctx,
		`UPDATE meeting_participants SET left_at = $2 WHERE session_id = $1 AND left_at IS NULL`, sessionID, at)
	return err
}

type lobbyRow struct {
	ID          uuid.UUID      `db:"id"`
	RoomID      uuid.UUID      `db:"room_id"`
	UserID      uuid.NullUUID  `db:"user_id"`
	GuestName   sql.NullString `db:"guest_name"`
	TicketHash  string         `db:"ticket_hash"`
	Status      string         `db:"status"`
	RequestedAt time.Time      `db:"requested_at"`
	ExpiresAt   time.Time      `db:"expires_at"`
	DecidedAt   sql.NullTime   `db:"decided_at"`
	DecidedBy   uuid.NullUUID  `db:"decided_by"`
	ConsumedAt  sql.NullTime   `db:"consumed_at"`
}

const lobbyColumns = `id, room_id, user_id, guest_name, ticket_hash, status, requested_at, expires_at, decided_at,
    decided_by, consumed_at`

func (l lobbyRow) toDomain() *domain.LobbyRequest {
	out := &domain.LobbyRequest{
		ID:          l.ID,
		RoomID:      l.RoomID,
		GuestName:   l.GuestName.String,
		TicketHash:  l.TicketHash,
		Status:      domain.LobbyStatus(l.Status),
		RequestedAt: l.RequestedAt.UTC(),
		ExpiresAt:   l.ExpiresAt.UTC(),
		DecidedAt:   timePtr(l.DecidedAt),
		ConsumedAt:  timePtr(l.ConsumedAt),
	}
	if l.UserID.Valid {
		id := l.UserID.UUID
		out.UserID = &id
	}
	if l.DecidedBy.Valid {
		id := l.DecidedBy.UUID
		out.DecidedBy = &id
	}
	return out
}

// CreateLobbyRequest implements port.Repository.
func (r *Repository) CreateLobbyRequest(ctx context.Context, req domain.LobbyRequest) error {
	var guest sql.NullString
	if req.GuestName != "" {
		guest = sql.NullString{String: req.GuestName, Valid: true}
	}
	_, err := r.q(ctx).ExecContext(ctx, `
INSERT INTO meeting_lobby_requests (id, room_id, user_id, guest_name, ticket_hash, status, requested_at, expires_at,
    decided_at, decided_by, consumed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		req.ID, req.RoomID, nullUUID(req.UserID), guest, req.TicketHash, string(req.Status), req.RequestedAt,
		req.ExpiresAt, nullTime(req.DecidedAt), nullUUID(req.DecidedBy), nullTime(req.ConsumedAt))
	return err
}

// LobbyByTicketHash implements port.Repository.
func (r *Repository) LobbyByTicketHash(ctx context.Context, ticketHash string) (*domain.LobbyRequest, error) {
	var row lobbyRow
	err := sqlx.GetContext(ctx, r.q(ctx), &row,
		`SELECT `+lobbyColumns+` FROM meeting_lobby_requests WHERE ticket_hash = $1`, ticketHash)
	if err != nil {
		return nil, notFound(err)
	}
	return row.toDomain(), nil
}

// LobbyInRoom implements port.Repository.
func (r *Repository) LobbyInRoom(ctx context.Context, roomID, requestID uuid.UUID) (*domain.LobbyRequest, error) {
	var row lobbyRow
	err := sqlx.GetContext(ctx, r.q(ctx), &row,
		`SELECT `+lobbyColumns+` FROM meeting_lobby_requests WHERE room_id = $1 AND id = $2`, roomID, requestID)
	if err != nil {
		return nil, notFound(err)
	}
	return row.toDomain(), nil
}

// SaveLobbyRequest implements port.Repository.
func (r *Repository) SaveLobbyRequest(ctx context.Context, req *domain.LobbyRequest) error {
	_, err := r.q(ctx).ExecContext(ctx, `
UPDATE meeting_lobby_requests
SET status = $2, decided_at = $3, decided_by = $4, consumed_at = $5
WHERE id = $1`,
		req.ID, string(req.Status), nullTime(req.DecidedAt), nullUUID(req.DecidedBy), nullTime(req.ConsumedAt))
	return err
}

// ConsumeLobbyRequest implements port.Repository. The status and consumed_at conditions make the update atomic.
func (r *Repository) ConsumeLobbyRequest(ctx context.Context, requestID uuid.UUID, at time.Time) (bool, error) {
	res, err := r.q(ctx).ExecContext(ctx, `
UPDATE meeting_lobby_requests SET consumed_at = $2
WHERE id = $1 AND status = 'admitted' AND consumed_at IS NULL`, requestID, at)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// PendingLobby implements port.Repository.
func (r *Repository) PendingLobby(ctx context.Context, roomID uuid.UUID) ([]port.LobbyRequestRow, error) {
	type row struct {
		lobbyRow
		Name sql.NullString `db:"name"`
	}
	var rows []row
	err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `
SELECT x.*, COALESCE(u.name, x.guest_name, '') AS name
FROM (SELECT `+lobbyColumns+` FROM meeting_lobby_requests
      WHERE room_id = $1 AND status = 'pending') x
LEFT JOIN users u ON u.id = x.user_id
ORDER BY x.requested_at, x.id`, roomID)
	if err != nil {
		return nil, err
	}
	out := make([]port.LobbyRequestRow, 0, len(rows))
	for _, rw := range rows {
		out = append(out, port.LobbyRequestRow{LobbyRequest: *rw.toDomain(), Name: rw.Name.String})
	}
	return out, nil
}
