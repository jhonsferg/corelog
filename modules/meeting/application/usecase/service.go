// Package usecase implements the meeting use cases over the ports. It knows no HTTP, SQL or media SDK types.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"

	apperror "github.com/jhonsferg/corelog/platform/apperror"

	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
	"github.com/jhonsferg/corelog/platform/orgscope"
)

// Settings are the policies the use cases apply. Zero values select the defaults of the design document.
type Settings struct {
	// PublicURL is the frontend base address; join links are PublicURL + "/m/" + slug.
	PublicURL string
	// TokenTTL is the lifetime of a join token (default 10 minutes).
	TokenTTL time.Duration
	// InstantExpiry is how long an instant room stays joinable (default 24 hours).
	InstantExpiry time.Duration
	// ScheduledGrace is how long after its end a scheduled room stays joinable (default 12 hours).
	ScheduledGrace time.Duration
	// DefaultMaxParticipants applies when a room does not set its own limit (default 50).
	DefaultMaxParticipants int
}

// Service implements port.Service.
type Service struct {
	repo   port.Repository
	tx     port.Transactions
	events port.Events
	media  port.MediaProvider
	clock  port.Clock
	rand   io.Reader
	cfg    Settings
}

var _ port.Service = (*Service)(nil)

// New builds the service. rand supplies slugs and tickets; production passes crypto/rand.Reader.
func New(repo port.Repository, tx port.Transactions, events port.Events, media port.MediaProvider,
	clock port.Clock, rand io.Reader, cfg Settings) *Service {
	if cfg.TokenTTL <= 0 {
		cfg.TokenTTL = 10 * time.Minute
	}
	if cfg.InstantExpiry <= 0 {
		cfg.InstantExpiry = 24 * time.Hour
	}
	if cfg.ScheduledGrace <= 0 {
		cfg.ScheduledGrace = 12 * time.Hour
	}
	if cfg.DefaultMaxParticipants <= 0 {
		cfg.DefaultMaxParticipants = 50
	}
	return &Service{repo: repo, tx: tx, events: events, media: media, clock: clock, rand: rand, cfg: cfg}
}

// internal wraps an unexpected failure. The HTTP layer answers 500 with a generic message. A nil error stays nil, so
// the call can wrap the result of an operation directly.
func internal(op string, err error) error {
	if err == nil {
		return nil
	}
	return apperror.Wrap(apperror.KindInternal, "Error interno de la reunión", fmt.Errorf("%s: %w", op, err))
}

func (s *Service) now() time.Time { return s.clock.Now().UTC() }

// requireMedia reports ErrMediaUnavailable when the server runs without a media provider.
func (s *Service) requireMedia() error {
	if s.media == nil {
		return domain.ErrMediaUnavailable
	}
	return nil
}

// mapBusy turns the repository's concurrency signal into the domain error.
func mapBusy(err error) error {
	if errors.Is(err, port.ErrBusy) {
		return domain.ErrBusyRoom
	}
	return err
}

// roomBySlug loads a room by its public slug. Malformed slugs are reported as not found, like unknown ones.
func (s *Service) roomBySlug(ctx context.Context, slug string) (*domain.Room, error) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if !domain.ValidSlug(slug) {
		return nil, domain.ErrNotFound
	}
	room, err := s.repo.RoomBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	return room, nil
}

// memberRoom loads a room for an authenticated actor. A room of another organization, or one the actor cannot see,
// is reported as not found so that the existence of the meeting does not leak.
func (s *Service) memberRoom(ctx context.Context, actor uuid.UUID, slug string) (*domain.Room, domain.Role, error) {
	room, err := s.roomBySlug(ctx, slug)
	if err != nil {
		return nil, "", err
	}
	if active, ok := orgscope.From(ctx); ok && active != room.OrganizationID {
		return nil, "", domain.ErrNotFound
	}
	member, err := s.repo.IsMember(ctx, room.OrganizationID, actor)
	if err != nil {
		return nil, "", internal("membership", err)
	}
	if !member {
		return nil, "", domain.ErrNotFound
	}
	role, err := s.roleOf(ctx, room, actor)
	if err != nil {
		return nil, "", err
	}
	return room, role, nil
}

func (s *Service) roleOf(ctx context.Context, room *domain.Room, userID uuid.UUID) (domain.Role, error) {
	invited, has, err := s.repo.InvitationRole(ctx, room.ID, userID)
	if err != nil {
		return "", internal("invitation role", err)
	}
	return domain.ResolveRole(room.OwnerID == userID, invited, has), nil
}

func (s *Service) publish(ctx context.Context, room *domain.Room, eventType, entityType string, entityID *uuid.UUID,
	actor *uuid.UUID, payload map[string]any) error {
	org := room.OrganizationID
	return s.events.Publish(ctx, port.Event{
		Type:       eventType,
		EntityType: entityType,
		EntityID:   entityID,
		ActorID:    actor,
		OrgID:      &org,
		Payload:    payload,
	})
}

// CreateRoom creates an instant, scheduled or persistent room for an organization the actor belongs to.
func (s *Service) CreateRoom(ctx context.Context, actor uuid.UUID, in port.CreateRoomInput) (port.RoomView, error) {
	if active, ok := orgscope.From(ctx); ok && active != in.OrganizationID {
		return port.RoomView{}, domain.ErrForbidden
	}
	member, err := s.repo.IsMember(ctx, in.OrganizationID, actor)
	if err != nil {
		return port.RoomView{}, internal("membership", err)
	}
	if !member {
		return port.RoomView{}, domain.ErrForbidden
	}
	title := strings.TrimSpace(in.Title)
	if title == "" || len([]rune(title)) > 200 {
		return port.RoomView{}, domain.InvalidInput("El título debe tener entre 1 y 200 caracteres")
	}
	if !in.Kind.Valid() {
		return port.RoomView{}, domain.InvalidInput("El tipo de reunión no es válido")
	}
	lobby := in.LobbyPolicy
	if lobby == "" {
		lobby = domain.LobbyOrgSkips
	}
	if !lobby.Valid() {
		return port.RoomView{}, domain.InvalidInput("La política de sala de espera no es válida")
	}
	guest := in.GuestPolicy
	if guest == "" {
		guest = domain.GuestLink
	}
	if !guest.Valid() {
		return port.RoomView{}, domain.InvalidInput("La política de invitados no es válida")
	}
	maxParticipants := in.MaxParticipants
	if maxParticipants == 0 {
		maxParticipants = s.cfg.DefaultMaxParticipants
	}
	if maxParticipants < 2 || maxParticipants > 500 {
		return port.RoomView{}, domain.InvalidInput("El máximo de participantes debe estar entre 2 y 500")
	}

	ok, err := s.repo.LinksInOrganization(ctx, in.OrganizationID, in.ProjectID, in.CalendarEventID)
	if err != nil {
		return port.RoomView{}, err
	}
	if !ok {
		return port.RoomView{}, domain.InvalidInput("El proyecto o el evento no existe en esta organización")
	}

	now := s.now()
	room := domain.Room{
		ID:              uuid.New(),
		OrganizationID:  in.OrganizationID,
		Kind:            in.Kind,
		Title:           title,
		OwnerID:         actor,
		CalendarEventID: in.CalendarEventID,
		ProjectID:       in.ProjectID,
		LobbyPolicy:     lobby,
		GuestPolicy:     guest,
		Locked:          in.Locked,
		MaxParticipants: maxParticipants,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	switch in.Kind {
	case domain.KindInstant:
		start := now
		room.StartsAt = &start
		expires := now.Add(s.cfg.InstantExpiry)
		room.ExpiresAt = &expires
	case domain.KindScheduled:
		if in.StartsAt == nil {
			return port.RoomView{}, domain.InvalidInput("Indica la fecha de inicio de la reunión programada")
		}
		start := in.StartsAt.UTC()
		end := start.Add(time.Hour)
		if in.EndsAt != nil {
			end = in.EndsAt.UTC()
		}
		if end.Before(start) {
			return port.RoomView{}, domain.InvalidInput("La fecha de fin no puede ser anterior al inicio")
		}
		room.StartsAt = &start
		expires := end.Add(s.cfg.ScheduledGrace)
		room.ExpiresAt = &expires
	case domain.KindPersistent:
	}
	if in.Passcode != "" {
		if err := domain.ValidPasscode(in.Passcode); err != nil {
			return port.RoomView{}, err
		}
		hash, err := domain.HashPasscode(in.Passcode)
		if err != nil {
			return port.RoomView{}, internal("passcode", err)
		}
		room.PasscodeHash = hash
	}

	if err := s.insertWithFreshSlug(ctx, &room); err != nil {
		return port.RoomView{}, err
	}
	return s.roomView(room, now), nil
}

// ListRooms returns the rooms of an organization the actor belongs to: the rooms that have not ended and are not
// expired, newest first, at most port.RoomListLimit. A room of another organization is never listed, and an actor
// outside the organization gets ErrForbidden, the same answer as CreateRoom.
func (s *Service) ListRooms(ctx context.Context, actor, orgID uuid.UUID) ([]port.RoomView, error) {
	if active, ok := orgscope.From(ctx); ok && active != orgID {
		return nil, domain.ErrForbidden
	}
	member, err := s.repo.IsMember(ctx, orgID, actor)
	if err != nil {
		return nil, internal("membership", err)
	}
	if !member {
		return nil, domain.ErrForbidden
	}
	now := s.now()
	rooms, err := s.repo.ListRooms(ctx, orgID, now, port.RoomListLimit)
	if err != nil {
		return nil, internal("list rooms", err)
	}
	views := make([]port.RoomView, 0, len(rooms))
	for _, room := range rooms {
		if room.OrganizationID != orgID || room.Ended() || room.Expired(now) {
			continue
		}
		views = append(views, s.roomView(room, now))
	}
	return views, nil
}

// insertWithFreshSlug draws slugs until one is free. Collisions are astronomically rare; five draws is a safety bound.
func (s *Service) insertWithFreshSlug(ctx context.Context, room *domain.Room) error {
	for attempt := 0; attempt < 5; attempt++ {
		slug, err := domain.NewSlug(s.rand)
		if err != nil {
			return internal("slug", err)
		}
		room.Slug = slug
		err = s.repo.CreateRoom(ctx, room)
		if err == nil {
			return nil
		}
		if !errors.Is(err, port.ErrSlugTaken) {
			return internal("create room", err)
		}
	}
	return internal("create room", port.ErrSlugTaken)
}

func (s *Service) roomView(room domain.Room, now time.Time) port.RoomView {
	return port.RoomView{
		Room:    room,
		Status:  room.StatusAt(now),
		JoinURL: strings.TrimRight(s.cfg.PublicURL, "/") + "/m/" + room.Slug,
	}
}

// Preflight returns the public view of a room. It discloses the title and the requirements of entry, nothing else.
func (s *Service) Preflight(ctx context.Context, slug string) (port.Preflight, error) {
	room, err := s.roomBySlug(ctx, slug)
	if err != nil {
		return port.Preflight{}, err
	}
	return port.Preflight{
		Title:            room.Title,
		Kind:             room.Kind,
		Status:           room.StatusAt(s.now()),
		RequiresLogin:    room.GuestPolicy == domain.GuestNone,
		RequiresPasscode: room.HasPasscode(),
		AcceptsGuests:    room.GuestPolicy == domain.GuestLink,
		LobbyRequired:    domain.NeedsLobby(room.LobbyPolicy, domain.RoleGuest),
	}, nil
}

// Join lets a member enter. Members the lobby policy lets through receive a token; the others wait for a decision.
func (s *Service) Join(ctx context.Context, actor uuid.UUID, slug string) (port.JoinResult, error) {
	if err := s.requireMedia(); err != nil {
		return port.JoinResult{}, err
	}
	room, role, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return port.JoinResult{}, err
	}
	now := s.now()
	if err := room.CheckEntry(now, role); err != nil {
		return port.JoinResult{}, err
	}
	if domain.NeedsLobby(room.LobbyPolicy, role) {
		return s.waitInLobby(ctx, room, &actor, "", now)
	}
	name, err := s.repo.UserName(ctx, actor)
	if err != nil {
		return port.JoinResult{}, internal("user name", err)
	}
	return s.enter(ctx, room, role, &actor, name, nil, nil)
}

func (s *Service) waitInLobby(ctx context.Context, room *domain.Room, userID *uuid.UUID, guestName string,
	now time.Time) (port.JoinResult, error) {
	ticket, err := domain.NewTicket(s.rand)
	if err != nil {
		return port.JoinResult{}, internal("ticket", err)
	}
	req := domain.NewLobbyRequest(room.ID, userID, guestName, domain.HashTicket(ticket), now)
	if err := s.repo.CreateLobbyRequest(ctx, req); err != nil {
		return port.JoinResult{}, internal("lobby request", err)
	}
	return port.JoinResult{Pending: true, RequestID: req.ID, Ticket: ticket}, nil
}

// enter opens the session when needed, records the participant, consumes the lobby ticket when there is one, and
// issues the join token. The database work commits before the token is issued.
func (s *Service) enter(ctx context.Context, room *domain.Room, role domain.Role, userID *uuid.UUID, name string,
	admittedBy *uuid.UUID, lobby *domain.LobbyRequest) (port.JoinResult, error) {
	now := s.now()
	if err := s.media.EnsureRoom(ctx, room.ID.String(), room.MaxParticipants); err != nil {
		return port.JoinResult{}, internal("ensure media room", err)
	}
	participantID := uuid.New()
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		if lobby != nil {
			ok, err := s.repo.ConsumeLobbyRequest(ctx, lobby.ID, now)
			if err != nil {
				return internal("consume ticket", err)
			}
			if !ok {
				return domain.ErrTicketInvalid
			}
		}
		session, err := s.repo.OpenSession(ctx, room.ID)
		if err != nil {
			return internal("open session", err)
		}
		created := false
		if session == nil {
			sess := domain.Session{ID: uuid.New(), RoomID: room.ID, StartedAt: now, StartedBy: userID}
			if err := s.repo.CreateSession(ctx, sess); err != nil {
				if errors.Is(err, port.ErrBusy) {
					return domain.ErrBusyRoom
				}
				return internal("create session", err)
			}
			session = &sess
			created = true
		}
		active, err := s.repo.ActiveParticipants(ctx, session.ID)
		if err != nil {
			return internal("active participants", err)
		}
		if len(active) >= room.MaxParticipants {
			return domain.ErrFull
		}
		p := domain.Participant{
			ID:         participantID,
			SessionID:  session.ID,
			UserID:     userID,
			Role:       role,
			JoinedAt:   &now,
			AdmittedBy: admittedBy,
		}
		if userID == nil {
			p.GuestName = name
		}
		if err := s.repo.CreateParticipant(ctx, p); err != nil {
			return internal("create participant", err)
		}
		if err := s.repo.SetPeak(ctx, session.ID, len(active)+1); err != nil {
			return internal("peak", err)
		}
		if created {
			if err := s.publish(ctx, room, domain.EventStarted, "meeting_session", &session.ID, userID,
				map[string]any{"room_id": room.ID, "session_id": session.ID}); err != nil {
				return internal("publish started", err)
			}
		}
		return s.publish(ctx, room, domain.EventParticipantJoined, "meeting_participant", &participantID, userID,
			map[string]any{"room_id": room.ID, "session_id": session.ID, "role": role})
	})
	if err != nil {
		return port.JoinResult{}, mapBusy(err)
	}
	token, err := s.media.IssueToken(ctx, port.TokenRequest{
		Room:     room.ID.String(),
		Identity: participantID.String(),
		Name:     name,
		Grant:    domain.GrantsFor(role),
		TTL:      s.cfg.TokenTTL,
	})
	if err != nil {
		// The token was not issued, so the person is not in the call: close the row to keep attendance honest.
		_ = s.repo.MarkLeft(ctx, participantID, now)
		return port.JoinResult{}, internal("issue token", err)
	}
	return port.JoinResult{
		Token:         token,
		SignalURL:     s.media.SignalURL(),
		ParticipantID: participantID,
		ExpiresAt:     now.Add(s.cfg.TokenTTL),
	}, nil
}

// Knock lets a link visitor ask to enter. The request waits in the lobby unless the policy admits guests directly.
// Passcode attempts are counted on the room; after too many wrong ones, attempts are suspended.
func (s *Service) Knock(ctx context.Context, slug string, in port.KnockInput) (port.KnockResult, error) {
	room, err := s.roomBySlug(ctx, slug)
	if err != nil {
		return port.KnockResult{}, err
	}
	now := s.now()
	if err := room.CheckEntry(now, domain.RoleGuest); err != nil {
		return port.KnockResult{}, err
	}
	if err := room.CanGuestKnock(); err != nil {
		return port.KnockResult{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 80 {
		return port.KnockResult{}, domain.InvalidInput("Indica tu nombre (entre 1 y 80 caracteres)")
	}
	if room.HasPasscode() {
		if err := s.checkPasscode(ctx, room, in.Passcode, now); err != nil {
			return port.KnockResult{}, err
		}
	}
	if !domain.NeedsLobby(room.LobbyPolicy, domain.RoleGuest) {
		ticket, err := domain.NewTicket(s.rand)
		if err != nil {
			return port.KnockResult{}, internal("ticket", err)
		}
		req := domain.NewLobbyRequest(room.ID, nil, name, domain.HashTicket(ticket), now)
		req.Status = domain.LobbyAdmitted
		req.DecidedAt = &now
		if err := s.repo.CreateLobbyRequest(ctx, req); err != nil {
			return port.KnockResult{}, internal("lobby request", err)
		}
		return port.KnockResult{RequestID: req.ID, Ticket: ticket, Status: domain.LobbyAdmitted}, nil
	}
	res, err := s.waitInLobby(ctx, room, nil, name, now)
	if err != nil {
		return port.KnockResult{}, err
	}
	return port.KnockResult{RequestID: res.RequestID, Ticket: res.Ticket, Status: domain.LobbyPending}, nil
}

// checkPasscode validates the passcode of a room, counting failures. The counter is saved before the error returns so
// that a failed attempt is never lost.
func (s *Service) checkPasscode(ctx context.Context, room *domain.Room, passcode string, now time.Time) error {
	if room.PasscodeBlocked(now) {
		return domain.ErrPasscodeLocked
	}
	if passcode != "" && domain.MatchPasscode(room.PasscodeHash, passcode) {
		if room.PasscodeFailures > 0 || room.PasscodeLockedUntil != nil {
			room.ResetPasscodeFailures()
			if err := s.repo.SaveRoom(ctx, room); err != nil {
				return internal("reset passcode", err)
			}
		}
		return nil
	}
	room.RecordPasscodeFailure(now)
	if err := s.repo.SaveRoom(ctx, room); err != nil {
		return internal("record passcode failure", err)
	}
	if room.PasscodeBlocked(now) {
		return domain.ErrPasscodeLocked
	}
	return domain.ErrPasscodeInvalid
}

// lobbyRequestByTicket resolves a ticket and checks that it belongs to the room named in the URL.
func (s *Service) lobbyRequestByTicket(ctx context.Context, slug, ticket string) (*domain.LobbyRequest, *domain.Room, error) {
	room, err := s.roomBySlug(ctx, slug)
	if err != nil {
		return nil, nil, domain.ErrTicketInvalid
	}
	if ticket == "" {
		return nil, nil, domain.ErrTicketInvalid
	}
	req, err := s.repo.LobbyByTicketHash(ctx, domain.HashTicket(ticket))
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil, domain.ErrTicketInvalid
	}
	if err != nil {
		return nil, nil, internal("lobby by ticket", err)
	}
	if req.RoomID != room.ID {
		return nil, nil, domain.ErrTicketInvalid
	}
	return req, room, nil
}

// LobbyStatus reports the state of a request to its holder. A pending request past its deadline is stored as expired.
func (s *Service) LobbyStatus(ctx context.Context, slug, ticket string) (port.LobbyView, error) {
	req, _, err := s.lobbyRequestByTicket(ctx, slug, ticket)
	if err != nil {
		return port.LobbyView{}, err
	}
	now := s.now()
	eff := req.EffectiveStatus(now)
	if eff != req.Status {
		req.Status = eff
		if err := s.repo.SaveLobbyRequest(ctx, req); err != nil {
			return port.LobbyView{}, internal("save lobby", err)
		}
	}
	return port.LobbyView{Status: eff}, nil
}

// CancelLobby lets a waiting person leave the lobby. Cancelling twice is harmless.
func (s *Service) CancelLobby(ctx context.Context, slug, ticket string) error {
	req, _, err := s.lobbyRequestByTicket(ctx, slug, ticket)
	if err != nil {
		return err
	}
	if req.Status == domain.LobbyCancelled {
		return nil
	}
	if err := req.Cancel(s.now()); err != nil {
		return err
	}
	return internal("save lobby", s.repo.SaveLobbyRequest(ctx, req))
}

// LobbyJoin turns an admitted ticket into a token. The ticket is single use and must be used within the admit window.
func (s *Service) LobbyJoin(ctx context.Context, slug, ticket string) (port.JoinResult, error) {
	if err := s.requireMedia(); err != nil {
		return port.JoinResult{}, err
	}
	req, room, err := s.lobbyRequestByTicket(ctx, slug, ticket)
	if err != nil {
		return port.JoinResult{}, err
	}
	now := s.now()
	role := domain.RoleGuest
	if req.UserID != nil {
		if role, err = s.roleOf(ctx, room, *req.UserID); err != nil {
			return port.JoinResult{}, err
		}
	}
	if err := room.CheckEntry(now, role); err != nil {
		return port.JoinResult{}, err
	}
	if err := req.Consume(now); err != nil {
		if errors.Is(err, domain.ErrLobbyExpired) {
			req.Status = domain.LobbyExpired
			_ = s.repo.SaveLobbyRequest(ctx, req)
		}
		return port.JoinResult{}, err
	}
	name := req.GuestName
	if req.UserID != nil {
		if name, err = s.repo.UserName(ctx, *req.UserID); err != nil {
			return port.JoinResult{}, internal("user name", err)
		}
	}
	return s.enter(ctx, room, role, req.UserID, name, req.DecidedBy, req)
}

// Decide admits or denies a waiting person. Only host and cohost decide.
func (s *Service) Decide(ctx context.Context, actor uuid.UUID, slug string, requestID uuid.UUID, admit bool) error {
	room, role, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return err
	}
	if !role.CanModerate() {
		return domain.ErrForbidden
	}
	req, err := s.repo.LobbyInRoom(ctx, room.ID, requestID)
	if err != nil {
		return err
	}
	now := s.now()
	if admit {
		err = req.Admit(actor, now)
	} else {
		err = req.Deny(actor, now)
	}
	if err != nil {
		if errors.Is(err, domain.ErrLobbyExpired) {
			_ = s.repo.SaveLobbyRequest(ctx, req)
		}
		return err
	}
	return internal("save lobby", s.repo.SaveLobbyRequest(ctx, req))
}

// LobbyRequests lists the requests waiting in the lobby of a room, oldest first. Only host and cohost see them. A
// request past its deadline is left out, even when it is still stored as pending.
func (s *Service) LobbyRequests(ctx context.Context, actor uuid.UUID, slug string) ([]port.LobbyRequestRow, error) {
	room, role, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return nil, err
	}
	if !role.CanModerate() {
		return nil, domain.ErrForbidden
	}
	rows, err := s.repo.PendingLobby(ctx, room.ID)
	if err != nil {
		return nil, internal("pending lobby", err)
	}
	now := s.now()
	out := make([]port.LobbyRequestRow, 0, len(rows))
	for _, row := range rows {
		if row.EffectiveStatus(now) == domain.LobbyPending {
			out = append(out, row)
		}
	}
	return out, nil
}

// Participants lists the people in the open session of a room. Any member of the organization may see the list.
func (s *Service) Participants(ctx context.Context, actor uuid.UUID, slug string) ([]port.ParticipantView, error) {
	if err := s.requireMedia(); err != nil {
		return nil, err
	}
	room, _, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return nil, err
	}
	session, err := s.repo.OpenSession(ctx, room.ID)
	if err != nil {
		return nil, internal("open session", err)
	}
	if session == nil {
		return []port.ParticipantView{}, nil
	}
	rows, err := s.repo.ActiveParticipants(ctx, session.ID)
	if err != nil {
		return nil, internal("active participants", err)
	}
	connected, err := s.media.ListConnected(ctx, room.ID.String())
	if err != nil {
		return nil, internal("list connected", err)
	}
	live := make(map[string]bool, len(connected))
	for _, id := range connected {
		live[id] = true
	}
	out := make([]port.ParticipantView, 0, len(rows))
	for _, row := range rows {
		out = append(out, port.ParticipantView{
			ID:        row.ID,
			Name:      row.Name,
			Role:      row.Role,
			IsGuest:   row.UserID == nil,
			JoinedAt:  row.JoinedAt,
			Connected: live[row.ID.String()],
		})
	}
	return out, nil
}

// activeTarget loads a present participant of the room for a moderation action.
func (s *Service) activeTarget(ctx context.Context, room *domain.Room, participantID uuid.UUID) (domain.Participant, error) {
	p, err := s.repo.ParticipantInRoom(ctx, room.ID, participantID)
	if err != nil {
		return domain.Participant{}, err
	}
	if !p.Present() {
		return domain.Participant{}, domain.ErrParticipantNotFound
	}
	return p, nil
}

// ChangeRole sets the role of a participant. Only the host changes roles, and the host role is never assigned.
func (s *Service) ChangeRole(ctx context.Context, actor uuid.UUID, slug string, participantID uuid.UUID,
	role domain.Role) error {
	if err := s.requireMedia(); err != nil {
		return err
	}
	room, actorRole, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return err
	}
	if !actorRole.CanEnd() {
		return domain.ErrForbidden
	}
	if !domain.AssignableByHost(role) {
		return domain.InvalidInput("El rol indicado no se puede asignar")
	}
	p, err := s.activeTarget(ctx, room, participantID)
	if err != nil {
		return err
	}
	if p.Role == domain.RoleHost {
		return domain.ErrHostProtected
	}
	if err := s.repo.SetParticipantRole(ctx, p.ID, role); err != nil {
		return internal("set role", err)
	}
	if p.UserID != nil {
		if err := s.repo.UpsertUserInvitation(ctx, room.ID, *p.UserID, role); err != nil {
			return internal("invitation role", err)
		}
	}
	if err := s.media.UpdateGrant(ctx, room.ID.String(), p.ID.String(), domain.GrantsFor(role)); err != nil {
		return internal("update grant", err)
	}
	return nil
}

// Mute mutes a track of a participant. Host and cohost may do it.
func (s *Service) Mute(ctx context.Context, actor uuid.UUID, slug string, participantID uuid.UUID,
	req port.MuteRequest) error {
	if err := s.requireMedia(); err != nil {
		return err
	}
	room, role, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return err
	}
	if !role.CanModerate() {
		return domain.ErrForbidden
	}
	if !req.Source.Valid() {
		return domain.InvalidInput("La fuente de pista indicada no es válida")
	}
	p, err := s.activeTarget(ctx, room, participantID)
	if err != nil {
		return err
	}
	return internal("mute track", s.media.MuteTrack(ctx, room.ID.String(), p.ID.String(), req.Source, true))
}

// Remove disconnects a participant and records the departure. A cohost cannot remove another cohost, and nobody
// removes the host.
func (s *Service) Remove(ctx context.Context, actor uuid.UUID, slug string, participantID uuid.UUID) error {
	if err := s.requireMedia(); err != nil {
		return err
	}
	room, role, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return err
	}
	if !role.CanModerate() {
		return domain.ErrForbidden
	}
	p, err := s.activeTarget(ctx, room, participantID)
	if err != nil {
		return err
	}
	if p.Role == domain.RoleHost {
		return domain.ErrHostProtected
	}
	if role == domain.RoleCohost && p.Role == domain.RoleCohost {
		return domain.ErrForbidden
	}
	if err := s.media.RemoveParticipant(ctx, room.ID.String(), p.ID.String()); err != nil {
		return internal("remove participant", err)
	}
	return internal("mark left", s.repo.MarkLeft(ctx, p.ID, s.now()))
}

// SetLocked locks or unlocks the room. Host and cohost may do it.
func (s *Service) SetLocked(ctx context.Context, actor uuid.UUID, slug string, locked bool) error {
	room, role, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return err
	}
	if !role.CanModerate() {
		return domain.ErrForbidden
	}
	if room.Ended() {
		return domain.ErrEnded
	}
	room.Locked = locked
	room.UpdatedAt = s.now()
	return internal("save room", s.repo.SaveRoom(ctx, room))
}

// End ends the meeting for everyone. Only the host may. The media room is deleted first: if that fails, nothing has
// changed and the host can retry.
func (s *Service) End(ctx context.Context, actor uuid.UUID, slug string) error {
	if err := s.requireMedia(); err != nil {
		return err
	}
	room, role, err := s.memberRoom(ctx, actor, slug)
	if err != nil {
		return err
	}
	if !role.CanEnd() {
		return domain.ErrForbidden
	}
	if room.Ended() {
		return domain.ErrEnded
	}
	if err := s.media.DeleteRoom(ctx, room.ID.String()); err != nil {
		return internal("delete media room", err)
	}
	now := s.now()
	return internal("end meeting", s.tx.InTx(ctx, func(ctx context.Context) error {
		room.EndedAt = &now
		room.UpdatedAt = now
		if err := s.repo.SaveRoom(ctx, room); err != nil {
			return err
		}
		session, err := s.repo.OpenSession(ctx, room.ID)
		if err != nil {
			return err
		}
		if session == nil {
			return nil
		}
		if err := s.repo.LeaveAll(ctx, session.ID, now); err != nil {
			return err
		}
		if err := s.repo.CloseSession(ctx, session.ID, now, domain.EndByHost); err != nil {
			return err
		}
		return s.publish(ctx, room, domain.EventEnded, "meeting_session", &session.ID, &actor,
			map[string]any{"room_id": room.ID, "session_id": session.ID, "end_reason": domain.EndByHost})
	}))
}

// HandleWebhook verifies a LiveKit webhook and applies it. Every transition is idempotent, so a redelivery is harmless.
func (s *Service) HandleWebhook(ctx context.Context, body []byte, authorization string) error {
	if err := s.requireMedia(); err != nil {
		return err
	}
	ev, err := s.media.ParseWebhook(body, authorization)
	if err != nil {
		return domain.ErrWebhookSignature
	}
	switch ev.Kind {
	case port.MediaParticipantJoined:
		if id, err := uuid.Parse(ev.Identity); err == nil {
			return internal("mark joined", s.repo.MarkJoined(ctx, id, ev.At))
		}
	case port.MediaParticipantLeft:
		if id, err := uuid.Parse(ev.Identity); err == nil {
			return internal("mark left", s.repo.MarkLeft(ctx, id, ev.At))
		}
	case port.MediaRoomFinished:
		roomID, err := uuid.Parse(ev.Room)
		if err != nil {
			return nil
		}
		return internal("room finished", s.tx.InTx(ctx, func(ctx context.Context) error {
			room, err := s.repo.RoomByID(ctx, roomID)
			if errors.Is(err, domain.ErrNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			session, err := s.repo.OpenSession(ctx, roomID)
			if err != nil || session == nil {
				return err
			}
			if err := s.repo.LeaveAll(ctx, session.ID, ev.At); err != nil {
				return err
			}
			if err := s.repo.CloseSession(ctx, session.ID, ev.At, domain.EndEmpty); err != nil {
				return err
			}
			return s.publish(ctx, room, domain.EventEnded, "meeting_session", &session.ID, nil,
				map[string]any{"room_id": roomID, "session_id": session.ID, "end_reason": domain.EndEmpty})
		}))
	}
	return nil
}
