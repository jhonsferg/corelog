// Package usecase implements the chat operations. Every operation resolves the actor, loads the conversation scoped to
// the actor's organization, checks the authorization matrix of the domain, and only then reads or writes.
package usecase

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jhonsferg/corelog/platform/apperror"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/domain"
)

const (
	defaultListLimit = 50
	maxListLimit     = 100
	maxDirectoryList = 100
	maxMentionsList  = 100
)

// Service is the chat application service.
type Service struct {
	store       port.Store
	broadcaster port.Broadcaster
	now         port.Clock
	newID       port.NewID
	log         *slog.Logger
}

// Options configures a Service. Zero values fall back to the production defaults.
type Options struct {
	// Broadcaster receives the live events. Nil disables the live stream; the writes are unaffected.
	Broadcaster port.Broadcaster
	Now         port.Clock
	NewID       port.NewID
	Logger      *slog.Logger
}

// New builds the service over a store.
func New(store port.Store, opts Options) *Service {
	s := &Service{store: store, broadcaster: opts.Broadcaster, now: opts.Now, newID: opts.NewID, log: opts.Logger}
	if s.now == nil {
		s.now = func() time.Time { return time.Now().UTC() }
	}
	if s.newID == nil {
		s.newID = uuid.New
	}
	if s.log == nil {
		s.log = slog.Default()
	}
	return s
}

// resolve fills the organization role of the actor and rejects users who are not active members of the organization.
func (s *Service) resolve(ctx context.Context, a domain.Actor) (domain.Actor, error) {
	if a.UserID == uuid.Nil || a.OrgID == uuid.Nil {
		return a, apperror.New(apperror.KindForbidden, "La sesión no tiene una organización activa")
	}
	role, ok, err := s.store.OrgRole(ctx, a.OrgID, a.UserID)
	if err != nil {
		return a, internal(err)
	}
	if !ok {
		return a, apperror.New(apperror.KindForbidden, "No perteneces a esta organización")
	}
	a.Org = role
	return a, nil
}

// loadConversation loads a conversation by id and the actor's state in it. The organization is taken from the
// conversation row, never from the client: membership and role checks use that organization. A conversation the
// actor cannot see, and an actor who is not an active member of its organization, are both not found.
func (s *Service) loadConversation(ctx context.Context, a *domain.Actor, id uuid.UUID) (domain.Conversation, *domain.Membership, error) {
	c, err := s.store.ConversationByID(ctx, id)
	if errors.Is(err, port.ErrNotFound) {
		return c, nil, notFound("Conversación no encontrada")
	}
	if err != nil {
		return c, nil, internal(err)
	}
	role, ok, err := s.store.OrgRole(ctx, c.OrganizationID, a.UserID)
	if err != nil {
		return c, nil, internal(err)
	}
	if !ok {
		return c, nil, notFound("Conversación no encontrada")
	}
	a.OrgID = c.OrganizationID
	a.Org = role
	m, err := s.store.Membership(ctx, id, a.UserID)
	if err != nil {
		return c, nil, internal(err)
	}
	return c, m, nil
}

// OpenDirect opens the direct conversation between the actor and another member of the organization, or returns the
// existing one. The boolean is true when this call created it.
func (s *Service) OpenDirect(ctx context.Context, in domain.Actor, target uuid.UUID) (port.ConversationView, bool, error) {
	a, err := s.resolve(ctx, in)
	if err != nil {
		return port.ConversationView{}, false, err
	}
	if err := domain.CanCreate(domain.KindDM, a); err != nil {
		return port.ConversationView{}, false, err
	}
	key, err := domain.DMKey(a.UserID, target)
	if err != nil {
		return port.ConversationView{}, false, err
	}
	users, err := s.store.ActiveUsers(ctx, a.OrgID, []uuid.UUID{target})
	if err != nil {
		return port.ConversationView{}, false, internal(err)
	}
	if _, ok := users[target]; !ok {
		return port.ConversationView{}, false, notFound("Usuario no encontrado en la organización")
	}
	if existing, ok, err := s.store.FindDirect(ctx, a.OrgID, key); err != nil {
		return port.ConversationView{}, false, internal(err)
	} else if ok {
		v, err := s.view(ctx, a, existing)
		return v, false, err
	}

	now := s.now()
	c := domain.Conversation{
		ID: s.newID(), OrganizationID: a.OrgID, Kind: domain.KindDM, Visibility: domain.VisibilityPrivate,
		DMKey: key, CreatedBy: a.UserID, CreatedAt: now, UpdatedAt: now,
	}
	members := []domain.Membership{
		newMembership(c.ID, a.UserID, domain.RoleMember, domain.SourceManual, now),
		newMembership(c.ID, target, domain.RoleMember, domain.SourceManual, now),
	}
	var evs []event
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		if err := s.store.InsertConversation(ctx, c); err != nil {
			return err
		}
		if err := s.store.InsertMemberships(ctx, members); err != nil {
			return err
		}
		evs = append(evs, event{conversationID: c.ID, typ: EventConversationCreated, payload: map[string]any{
			"conversation_id": c.ID.String(), "kind": string(c.Kind), "member_count": 2,
		}})
		return nil
	})
	if errors.Is(err, port.ErrDuplicate) {
		// A concurrent request created it first: return that one.
		existing, ok, ferr := s.store.FindDirect(ctx, a.OrgID, key)
		if ferr != nil || !ok {
			return port.ConversationView{}, false, internal(errors.Join(err, ferr))
		}
		v, verr := s.view(ctx, a, existing)
		return v, false, verr
	}
	if err != nil {
		return port.ConversationView{}, false, internal(err)
	}
	s.fanout(ctx, evs)
	v, err := s.view(ctx, a, c)
	return v, true, err
}

// GroupInput is the body of a group creation.
type GroupInput struct {
	Name      string
	MemberIDs []uuid.UUID
}

// CreateGroup creates a private group with the actor as owner and the listed members.
func (s *Service) CreateGroup(ctx context.Context, in domain.Actor, req GroupInput) (port.ConversationView, error) {
	a, err := s.resolve(ctx, in)
	if err != nil {
		return port.ConversationView{}, err
	}
	if err := domain.CanCreate(domain.KindGroup, a); err != nil {
		return port.ConversationView{}, err
	}
	name, err := domain.NormalizeGroupName(req.Name)
	if err != nil {
		return port.ConversationView{}, err
	}
	ids := uniqueExcept(req.MemberIDs, a.UserID)
	if len(ids)+1 > domain.MaxGroupMembersOnCreate {
		return port.ConversationView{}, apperror.New(apperror.KindValidation, "Un grupo admite como máximo 50 miembros al crearlo")
	}
	if err := s.requireOrgUsers(ctx, a, ids); err != nil {
		return port.ConversationView{}, err
	}

	now := s.now()
	c := domain.Conversation{
		ID: s.newID(), OrganizationID: a.OrgID, Kind: domain.KindGroup, Visibility: domain.VisibilityPrivate,
		Name: name, CreatedBy: a.UserID, CreatedAt: now, UpdatedAt: now,
	}
	members := []domain.Membership{newMembership(c.ID, a.UserID, domain.RoleOwner, domain.SourceManual, now)}
	for _, id := range ids {
		members = append(members, newMembership(c.ID, id, domain.RoleMember, domain.SourceManual, now))
	}
	evs := []event{{conversationID: c.ID, typ: EventConversationCreated, payload: map[string]any{
		"conversation_id": c.ID.String(), "kind": string(c.Kind), "member_count": len(members),
	}}}
	evs = append(evs, membersAdded(c.ID, ids)...)
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		if err := s.store.InsertConversation(ctx, c); err != nil {
			return err
		}
		return s.store.InsertMemberships(ctx, members)
	})
	if err != nil {
		return port.ConversationView{}, internal(err)
	}
	s.fanout(ctx, evs)
	return s.view(ctx, a, c)
}

// ChannelInput is the body of a channel creation.
type ChannelInput struct {
	Name       string
	Topic      string
	Visibility string
	TeamID     *uuid.UUID
	ProjectID  *uuid.UUID
}

// CreateChannel creates a channel owned by the actor, optionally linked to a team or a project the actor belongs to.
func (s *Service) CreateChannel(ctx context.Context, in domain.Actor, req ChannelInput) (port.ConversationView, error) {
	a, err := s.resolve(ctx, in)
	if err != nil {
		return port.ConversationView{}, err
	}
	if err := domain.CanCreate(domain.KindChannel, a); err != nil {
		return port.ConversationView{}, err
	}
	name, err := domain.NormalizeChannelName(req.Name)
	if err != nil {
		return port.ConversationView{}, err
	}
	topic, err := domain.NormalizeTopic(req.Topic)
	if err != nil {
		return port.ConversationView{}, err
	}
	vis, err := domain.ParseVisibility(req.Visibility)
	if err != nil {
		return port.ConversationView{}, err
	}
	if req.TeamID != nil && req.ProjectID != nil {
		return port.ConversationView{}, apperror.New(apperror.KindValidation, "Un canal solo puede vincularse a un equipo o a un proyecto")
	}
	if err := s.checkSource(ctx, a, req); err != nil {
		return port.ConversationView{}, err
	}

	now := s.now()
	c := domain.Conversation{
		ID: s.newID(), OrganizationID: a.OrgID, Kind: domain.KindChannel, Visibility: vis, Name: name, Topic: topic,
		TeamID: req.TeamID, ProjectID: req.ProjectID, CreatedBy: a.UserID, CreatedAt: now, UpdatedAt: now,
	}
	var evs []event
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		if err := s.store.InsertConversation(ctx, c); err != nil {
			return err
		}
		if err := s.store.InsertMemberships(ctx, []domain.Membership{
			newMembership(c.ID, a.UserID, domain.RoleOwner, domain.SourceManual, now),
		}); err != nil {
			return err
		}
		evs = append(evs, event{conversationID: c.ID, typ: EventConversationCreated, payload: map[string]any{
			"conversation_id": c.ID.String(), "kind": string(c.Kind), "visibility": string(c.Visibility),
			"team_id": optionalID(c.TeamID), "project_id": optionalID(c.ProjectID), "member_count": 1,
		}})
		return nil
	})
	if errors.Is(err, port.ErrDuplicate) {
		return port.ConversationView{}, apperror.New(apperror.KindConflict, "Ya existe un canal con ese nombre")
	}
	if err != nil {
		return port.ConversationView{}, internal(err)
	}
	s.fanout(ctx, evs)
	return s.view(ctx, a, c)
}

// checkSource verifies that the actor may link a channel to the team or project it names.
func (s *Service) checkSource(ctx context.Context, a domain.Actor, req ChannelInput) error {
	if req.TeamID != nil {
		ok, err := s.store.TeamMember(ctx, a.OrgID, *req.TeamID, a.UserID)
		if err != nil {
			return internal(err)
		}
		if !ok {
			return apperror.New(apperror.KindForbidden, "Debe ser miembro del equipo para vincular el canal")
		}
	}
	if req.ProjectID != nil {
		ok, err := s.store.ProjectMember(ctx, a.OrgID, *req.ProjectID, a.UserID)
		if err != nil {
			return internal(err)
		}
		if !ok {
			return apperror.New(apperror.KindForbidden, "Debe ser miembro del proyecto para vincular el canal")
		}
	}
	return nil
}

// ListConversations returns the active conversations of the actor with unread and mention counts. The organization is
// optional: given, the actor must be an active member of it (403 otherwise); absent, every organization where the
// actor is an active member is listed. Each item carries its organization. The cursor is the id of the last item.
func (s *Service) ListConversations(ctx context.Context, in domain.Actor, orgID *uuid.UUID, afterID *uuid.UUID, limit int) ([]port.ConversationView, error) {
	if orgID != nil {
		a := in
		a.OrgID = *orgID
		resolved, err := s.resolve(ctx, a)
		if err != nil {
			return nil, err
		}
		orgID = &resolved.OrgID
	}
	rows, err := s.store.ListConversations(ctx, orgID, in.UserID, afterID, clampLimit(limit, defaultListLimit, maxListLimit))
	if err != nil {
		return nil, internal(err)
	}
	return rows, nil
}

// Conversation returns one conversation the actor belongs to.
func (s *Service) Conversation(ctx context.Context, in domain.Actor, id uuid.UUID) (port.ConversationView, error) {
	a := in
	c, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return port.ConversationView{}, err
	}
	if !domain.CanRead(m) {
		return port.ConversationView{}, notFound("Conversación no encontrada")
	}
	return port.ConversationView{Conversation: c, Membership: *m, UnreadCount: unread(c, *m)}, nil
}

// ConversationPatch changes the name or the topic of a channel. Nil fields are left unchanged.
type ConversationPatch struct {
	Name  *string
	Topic *string
}

// UpdateConversation changes the name or topic of a channel; channel owners only.
func (s *Service) UpdateConversation(ctx context.Context, in domain.Actor, id uuid.UUID, p ConversationPatch) (port.ConversationView, error) {
	a := in
	c, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return port.ConversationView{}, err
	}
	if err := domain.CanRename(c, m); err != nil {
		return port.ConversationView{}, err
	}
	var name, topic *string
	if p.Name != nil {
		n, err := domain.NormalizeChannelName(*p.Name)
		if err != nil {
			return port.ConversationView{}, err
		}
		name = &n
	}
	if p.Topic != nil {
		t, err := domain.NormalizeTopic(*p.Topic)
		if err != nil {
			return port.ConversationView{}, err
		}
		topic = &t
	}
	if name == nil && topic == nil {
		return s.view(ctx, a, c)
	}
	now := s.now()
	evs := []event{{conversationID: c.ID, typ: EventConversationUpdated, payload: map[string]any{
		"conversation_id": c.ID.String(),
	}}}
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		return s.store.UpdateConversationText(ctx, c.ID, name, topic, now)
	})
	if errors.Is(err, port.ErrDuplicate) {
		return port.ConversationView{}, apperror.New(apperror.KindConflict, "Ya existe un canal con ese nombre")
	}
	if err != nil {
		return port.ConversationView{}, internal(err)
	}
	s.fanout(ctx, evs)
	c, _, err = s.loadConversation(ctx, &a, id)
	if err != nil {
		return port.ConversationView{}, err
	}
	return s.view(ctx, a, c)
}

// Archive archives a channel. The owner of the channel and the owners and admins of the organization may do it; they
// never read the content of a conversation they do not belong to.
func (s *Service) Archive(ctx context.Context, in domain.Actor, id uuid.UUID) error {
	a := in
	c, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return err
	}
	if err := domain.CanArchive(c, m, a); err != nil {
		return err
	}
	now := s.now()
	evs := []event{{conversationID: c.ID, typ: EventConversationArchived, payload: map[string]any{
		"conversation_id": c.ID.String(),
	}}}
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		return s.store.SetArchived(ctx, c.ID, now)
	})
	if err != nil {
		return internal(err)
	}
	s.fanout(ctx, evs)
	return nil
}

// Members returns the active members of a conversation the actor belongs to.
func (s *Service) Members(ctx context.Context, in domain.Actor, id uuid.UUID) ([]port.MemberView, error) {
	a := in
	_, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return nil, err
	}
	if !domain.CanRead(m) {
		return nil, notFound("Conversación no encontrada")
	}
	members, err := s.store.ActiveMembers(ctx, id)
	if err != nil {
		return nil, internal(err)
	}
	return members, nil
}

// AddMembers adds users of the organization to a group or channel. Users already active are skipped.
func (s *Service) AddMembers(ctx context.Context, in domain.Actor, id uuid.UUID, userIDs []uuid.UUID) ([]port.MemberView, error) {
	a := in
	c, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return nil, err
	}
	if err := domain.CanAddMembers(c, m, a); err != nil {
		return nil, err
	}
	ids := uniqueExcept(userIDs, uuid.Nil)
	if len(ids) == 0 {
		return nil, apperror.New(apperror.KindValidation, "Indique al menos un usuario")
	}
	if err := s.requireOrgUsers(ctx, a, ids); err != nil {
		return nil, err
	}
	active, err := s.store.ActiveAmong(ctx, c.ID, ids)
	if err != nil {
		return nil, internal(err)
	}
	already := make(map[uuid.UUID]bool, len(active))
	for _, id := range active {
		already[id] = true
	}
	var fresh []uuid.UUID
	for _, id := range ids {
		if !already[id] {
			fresh = append(fresh, id)
		}
	}
	if len(fresh) > 0 {
		now := s.now()
		err = s.store.Transact(ctx, func(ctx context.Context) error {
			for _, uid := range fresh {
				if err := s.store.UpsertMembership(ctx, newMembership(c.ID, uid, domain.RoleMember, domain.SourceManual, now)); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return nil, internal(err)
		}
		s.fanout(ctx, membersAdded(c.ID, fresh))
	}
	return s.store.ActiveMembers(ctx, c.ID)
}

// RemoveMember removes another member (owner only) or, when the target is the actor, leaves the conversation.
func (s *Service) RemoveMember(ctx context.Context, in domain.Actor, id, target uuid.UUID) error {
	a := in
	c, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return err
	}
	if err := domain.CanRemoveMember(c, m, target, a); err != nil {
		return err
	}
	if target == a.UserID {
		return s.leave(ctx, a, c, m)
	}
	tm, err := s.store.Membership(ctx, c.ID, target)
	if err != nil {
		return internal(err)
	}
	if !domain.CanRead(tm) {
		return notFound("El usuario no es miembro de la conversación")
	}
	return s.endMembership(ctx, c, target, tm, "removed")
}

// Leave leaves a group or channel. The last owner is replaced by the oldest remaining member.
func (s *Service) Leave(ctx context.Context, in domain.Actor, id uuid.UUID) error {
	a := in
	c, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return err
	}
	if err := domain.CanLeave(c, m); err != nil {
		return err
	}
	return s.leave(ctx, a, c, m)
}

func (s *Service) leave(ctx context.Context, a domain.Actor, c domain.Conversation, m *domain.Membership) error {
	if !domain.CanRead(m) {
		return notFound("Conversación no encontrada")
	}
	return s.endMembership(ctx, c, a.UserID, m, "left")
}

// endMembership marks the membership as left, promotes a successor when an owner leaves, and publishes the change.
// The departing user still receives the event, so an open stream learns that it lost the conversation.
func (s *Service) endMembership(ctx context.Context, c domain.Conversation, target uuid.UUID, tm *domain.Membership, reason string) error {
	now := s.now()
	evs := []event{{conversationID: c.ID, typ: EventMemberRemoved, extra: []uuid.UUID{target}, payload: map[string]any{
		"conversation_id": c.ID.String(), "user_id": target.String(), "reason": reason,
	}}}
	err := s.store.Transact(ctx, func(ctx context.Context) error {
		if tm.Role == domain.RoleOwner {
			members, err := s.store.ActiveMembers(ctx, c.ID)
			if err != nil {
				return err
			}
			list := make([]domain.Membership, 0, len(members))
			for _, mv := range members {
				list = append(list, mv.Membership)
			}
			if succ := domain.SuccessorOnLeave(list, target); succ != nil {
				if err := s.store.SetRole(ctx, c.ID, *succ, domain.RoleOwner); err != nil {
					return err
				}
			}
		}
		return s.store.MarkLeft(ctx, c.ID, target, now)
	})
	if err != nil {
		return internal(err)
	}
	s.fanout(ctx, evs)
	return nil
}

// Preferences is the change of the actor's own settings in a conversation. Nil fields are left unchanged.
type Preferences struct {
	NotifyLevel *domain.NotifyLevel
	// MutedUntil, when ClearMute is false and the pointer is set, silences notifications until that instant.
	MutedUntil *time.Time
	ClearMute  bool
}

// UpdatePreferences changes the notification level or the mute of the actor in a conversation it belongs to.
func (s *Service) UpdatePreferences(ctx context.Context, in domain.Actor, id uuid.UUID, p Preferences) (port.ConversationView, error) {
	a := in
	c, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return port.ConversationView{}, err
	}
	if !domain.CanRead(m) {
		return port.ConversationView{}, notFound("Conversación no encontrada")
	}
	if p.NotifyLevel != nil {
		switch *p.NotifyLevel {
		case domain.NotifyAll, domain.NotifyMentions, domain.NotifyNone:
		default:
			return port.ConversationView{}, apperror.New(apperror.KindValidation, "El nivel de notificación no es válido")
		}
	}
	if err := s.store.UpdatePreferences(ctx, c.ID, a.UserID, p.NotifyLevel, p.MutedUntil, p.ClearMute); err != nil {
		return port.ConversationView{}, internal(err)
	}
	c, m, err = s.loadConversation(ctx, &a, id)
	if err != nil {
		return port.ConversationView{}, err
	}
	return port.ConversationView{Conversation: c, Membership: *m, UnreadCount: unread(c, *m)}, nil
}

// Join adds the actor to a public channel. Joining twice is harmless.
func (s *Service) Join(ctx context.Context, in domain.Actor, id uuid.UUID) (port.ConversationView, error) {
	a := in
	c, m, err := s.loadConversation(ctx, &a, id)
	if err != nil {
		return port.ConversationView{}, err
	}
	if domain.CanRead(m) {
		return s.view(ctx, a, c)
	}
	if err := domain.CanJoinPublic(c, a); err != nil {
		return port.ConversationView{}, err
	}
	now := s.now()
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		return s.store.UpsertMembership(ctx, newMembership(c.ID, a.UserID, domain.RoleMember, domain.SourceManual, now))
	})
	if err != nil {
		return port.ConversationView{}, internal(err)
	}
	s.fanout(ctx, membersAdded(c.ID, []uuid.UUID{a.UserID}))
	return s.view(ctx, a, c)
}

// PublicChannels lists the public channels of the organization that match the query.
func (s *Service) PublicChannels(ctx context.Context, in domain.Actor, query string, limit int) ([]domain.Conversation, error) {
	a, err := s.resolve(ctx, in)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListPublicChannels(ctx, a.OrgID, query, clampLimit(limit, defaultListLimit, maxDirectoryList))
	if err != nil {
		return nil, internal(err)
	}
	return rows, nil
}

// view builds the conversation view of the actor, failing when the actor has no active membership.
func (s *Service) view(ctx context.Context, a domain.Actor, c domain.Conversation) (port.ConversationView, error) {
	m, err := s.store.Membership(ctx, c.ID, a.UserID)
	if err != nil {
		return port.ConversationView{}, internal(err)
	}
	if !domain.CanRead(m) {
		return port.ConversationView{}, notFound("Conversación no encontrada")
	}
	return port.ConversationView{Conversation: c, Membership: *m, UnreadCount: unread(c, *m)}, nil
}

// requireOrgUsers checks that every id is an active user of the actor's organization.
func (s *Service) requireOrgUsers(ctx context.Context, a domain.Actor, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	users, err := s.store.ActiveUsers(ctx, a.OrgID, ids)
	if err != nil {
		return internal(err)
	}
	for _, id := range ids {
		if _, ok := users[id]; !ok {
			return apperror.New(apperror.KindValidation, "Hay usuarios que no pertenecen a la organización")
		}
	}
	return nil
}

func newMembership(conversationID, userID uuid.UUID, role domain.Role, source domain.MembershipSource, now time.Time) domain.Membership {
	return domain.Membership{
		ConversationID: conversationID, UserID: userID, Role: role, Source: source,
		NotifyLevel: domain.NotifyAll, JoinedAt: now,
	}
}

// unread is the number of messages after the read marker. It is O(1): the conversation counter minus the marker.
func unread(c domain.Conversation, m domain.Membership) int64 {
	if d := c.LastMessageSeq - m.LastReadSeq; d > 0 {
		return d
	}
	return 0
}

func uniqueExcept(ids []uuid.UUID, except uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil || id == except || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func clampLimit(n, def, max int) int {
	if n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

func optionalID(id *uuid.UUID) any {
	if id == nil {
		return nil
	}
	return id.String()
}

func notFound(msg string) error { return apperror.New(apperror.KindNotFound, msg) }

// internal wraps a storage failure without exposing its text.
func internal(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperror.Error
	if errors.As(err, &ae) {
		return err
	}
	return apperror.Wrap(apperror.KindInternal, "Error interno del servicio de chat", err)
}
