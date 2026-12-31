// Package http exposes the chat under /chat: REST routes for conversations, members, messages, reactions and read
// state, and a Server-Sent Events stream for the live events. Handlers parse and render; every rule lives in the use
// cases.
package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/application/usecase"
	"github.com/jhonsferg/corelog/modules/chat/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/httpresponse"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/sse"
	"github.com/jhonsferg/corelog/platform/validation"
)

// maxBodyBytes bounds a JSON body: the largest body is a message of 4000 characters plus its mentions.
const maxBodyBytes = 64 << 10

// defaultLimit is the page size of the list routes when the client sends none.
const defaultLimit = 50

// Handler serves the chat routes over the use cases.
type Handler struct {
	svc       *usecase.Service
	hub       *sse.Hub
	jwtSecret string
	heartbeat time.Duration
}

// NewHandler builds the handler. The hub feeds the stream route; it must be the hub the broadcaster publishes to.
func NewHandler(svc *usecase.Service, hub *sse.Hub, jwtSecret string) *Handler {
	return &Handler{svc: svc, hub: hub, jwtSecret: jwtSecret, heartbeat: 20 * time.Second}
}

// RegisterRoutes mounts the routes under /chat. Every route requires the bearer token.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/chat", func(r chi.Router) {
		r.Use(appmw.Authenticate(h.jwtSecret))

		r.Get("/stream", h.stream)

		r.Post("/conversations/direct", h.createDirect)
		r.Post("/conversations/groups", h.createGroup)
		r.Post("/conversations/channels", h.createChannel)
		r.Get("/conversations", h.listConversations)
		r.Get("/conversations/public", h.publicChannels)
		r.Get("/conversations/{id}", h.getConversation)
		r.Patch("/conversations/{id}", h.updateConversation)
		r.Post("/conversations/{id}/archive", h.archiveConversation)
		r.Get("/conversations/{id}/members", h.listMembers)
		r.Post("/conversations/{id}/members", h.addMembers)
		r.Delete("/conversations/{id}/members/{user_id}", h.removeMember)
		r.Patch("/conversations/{id}/me", h.updateMyMembership)
		r.Post("/conversations/{id}/join", h.join)
		r.Post("/conversations/{id}/leave", h.leave)

		r.Post("/conversations/{id}/messages", h.send)
		r.Get("/conversations/{id}/messages", h.listMessages)
		r.Get("/conversations/{id}/messages/{message_id}/replies", h.listReplies)
		r.Patch("/conversations/{id}/messages/{message_id}", h.editMessage)
		r.Delete("/conversations/{id}/messages/{message_id}", h.deleteMessage)
		r.Put("/conversations/{id}/messages/{message_id}/reactions/{emoji}", h.react(true))
		r.Delete("/conversations/{id}/messages/{message_id}/reactions/{emoji}", h.react(false))

		r.Put("/conversations/{id}/read", h.markRead)
		r.Get("/mentions", h.mentions)
	})
}

// actor returns the authenticated user. The organization is never taken from the token: each operation names it in
// the body or query, or derives it from the conversation row.
func actor(r *http.Request) (domain.Actor, error) {
	id, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		return domain.Actor{}, apperror.New(apperror.KindUnauthorized, "No autenticado")
	}
	return domain.Actor{UserID: id}, nil
}

// requiredOrg parses the organization a request names. Absent or malformed is a validation error.
func requiredOrg(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperror.New(apperror.KindValidation, "El identificador de la organización es obligatorio y debe ser válido")
	}
	return id, nil
}

// pathUUID reads a route parameter. A malformed id cannot match a resource: the caller answers 404.
func pathUUID(r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	return id, err == nil
}

// decodeJSON reads one strict JSON object: unknown fields and trailing data are refused.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := validation.DecodeStrict(body, dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return apperror.New(apperror.KindValidation, "El cuerpo de la petición supera el tamaño permitido")
		}
		return apperror.New(apperror.KindValidation, "El cuerpo de la petición no es un JSON válido")
	}
	return nil
}

// queryInt reads an integer query parameter. Absent means def; a malformed value is a validation error.
func queryInt(r *http.Request, name string, def int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, apperror.New(apperror.KindValidation, "El parámetro "+name+" debe ser un número entero")
	}
	return n, nil
}

// queryInt64Ptr reads an optional int64 query parameter.
func queryInt64Ptr(r *http.Request, name string) (*int64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, apperror.New(apperror.KindValidation, "El parámetro "+name+" debe ser un número entero")
	}
	return &n, nil
}

// parseIDs parses a list of user ids.
func parseIDs(raw []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, apperror.New(apperror.KindValidation, "Hay un identificador de usuario no válido")
		}
		out = append(out, id)
	}
	return out, nil
}

// parseOptionalID parses an optional id; empty or null is nil.
func parseOptionalID(raw *string) (*uuid.UUID, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(*raw)
	if err != nil {
		return nil, apperror.New(apperror.KindValidation, "El identificador no es válido")
	}
	return &id, nil
}

// fail renders an error through the platform envelope.
func fail(w http.ResponseWriter, err error) {
	httpresponse.Error(w, err)
}

// clampedLimit applies the default and the maximum page size of the list routes.
func clampedLimit(n int) int {
	if n <= 0 {
		return defaultLimit
	}
	if n > 100 {
		return 100
	}
	return n
}

// listPayload is the data of a list response: the items and the cursor for the next page.
type listPayload struct {
	Items any      `json:"items"`
	Meta  listMeta `json:"meta"`
}

type listMeta struct {
	NextCursor *string `json:"next_cursor"`
	Limit      int     `json:"limit"`
}

func writeList(w http.ResponseWriter, data any, nextCursor *string, limit int) {
	httpresponse.JSON(w, http.StatusOK, listPayload{Items: data, Meta: listMeta{NextCursor: nextCursor, Limit: limit}})
}

func (h *Handler) createDirect(w http.ResponseWriter, r *http.Request) {
	a, err := actor(r)
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		OrganizationID string `json:"organization_id"`
		UserID         string `json:"user_id"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	if a.OrgID, err = requiredOrg(req.OrganizationID); err != nil {
		fail(w, err)
		return
	}
	target, err := uuid.Parse(req.UserID)
	if err != nil {
		fail(w, apperror.New(apperror.KindValidation, "El identificador del usuario no es válido"))
		return
	}
	v, created, err := h.svc.OpenDirect(r.Context(), a, target)
	if err != nil {
		fail(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpresponse.JSON(w, status, toConversationDTO(v))
}

func (h *Handler) createGroup(w http.ResponseWriter, r *http.Request) {
	a, err := actor(r)
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		OrganizationID string   `json:"organization_id"`
		Name           string   `json:"name"`
		MemberIDs      []string `json:"member_ids"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	if a.OrgID, err = requiredOrg(req.OrganizationID); err != nil {
		fail(w, err)
		return
	}
	ids, err := parseIDs(req.MemberIDs)
	if err != nil {
		fail(w, err)
		return
	}
	v, err := h.svc.CreateGroup(r.Context(), a, usecase.GroupInput{Name: req.Name, MemberIDs: ids})
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusCreated, toConversationDTO(v))
}

func (h *Handler) createChannel(w http.ResponseWriter, r *http.Request) {
	a, err := actor(r)
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		OrganizationID string  `json:"organization_id"`
		Name           string  `json:"name"`
		Topic          string  `json:"topic"`
		Visibility     string  `json:"visibility"`
		TeamID         *string `json:"team_id"`
		ProjectID      *string `json:"project_id"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	if a.OrgID, err = requiredOrg(req.OrganizationID); err != nil {
		fail(w, err)
		return
	}
	teamID, err := parseOptionalID(req.TeamID)
	if err != nil {
		fail(w, err)
		return
	}
	projectID, err := parseOptionalID(req.ProjectID)
	if err != nil {
		fail(w, err)
		return
	}
	v, err := h.svc.CreateChannel(r.Context(), a, usecase.ChannelInput{
		Name: req.Name, Topic: req.Topic, Visibility: req.Visibility, TeamID: teamID, ProjectID: projectID,
	})
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusCreated, toConversationDTO(v))
}

func (h *Handler) listConversations(w http.ResponseWriter, r *http.Request) {
	a, err := actor(r)
	if err != nil {
		fail(w, err)
		return
	}
	var orgID *uuid.UUID
	if raw := r.URL.Query().Get("organization_id"); raw != "" {
		id, err := requiredOrg(raw)
		if err != nil {
			fail(w, err)
			return
		}
		orgID = &id
	}
	limit, err := queryInt(r, "limit", defaultLimit)
	if err != nil {
		fail(w, err)
		return
	}
	var after *uuid.UUID
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			fail(w, apperror.New(apperror.KindValidation, "El cursor no es válido"))
			return
		}
		after = &id
	}
	rows, err := h.svc.ListConversations(r.Context(), a, orgID, after, limit)
	if err != nil {
		fail(w, err)
		return
	}
	items := make([]conversationListItemDTO, 0, len(rows))
	for _, v := range rows {
		items = append(items, toListItemDTO(v))
	}
	var next *string
	if len(rows) > 0 && len(rows) == clampedLimit(limit) {
		last := rows[len(rows)-1].Conversation.ID.String()
		next = &last
	}
	writeList(w, items, next, clampedLimit(limit))
}

func (h *Handler) publicChannels(w http.ResponseWriter, r *http.Request) {
	a, err := actor(r)
	if err != nil {
		fail(w, err)
		return
	}
	if a.OrgID, err = requiredOrg(r.URL.Query().Get("organization_id")); err != nil {
		fail(w, err)
		return
	}
	limit, err := queryInt(r, "limit", defaultLimit)
	if err != nil {
		fail(w, err)
		return
	}
	rows, err := h.svc.PublicChannels(r.Context(), a, r.URL.Query().Get("q"), limit)
	if err != nil {
		fail(w, err)
		return
	}
	items := make([]publicChannelDTO, 0, len(rows))
	for _, c := range rows {
		items = append(items, toPublicChannelDTO(c))
	}
	writeList(w, items, nil, clampedLimit(limit))
}

// conversationID reads the {id} of the path with the caller. A malformed id is not found.
func conversationID(w http.ResponseWriter, r *http.Request) (domain.Actor, uuid.UUID, bool) {
	a, err := actor(r)
	if err != nil {
		fail(w, err)
		return a, uuid.Nil, false
	}
	id, ok := pathUUID(r, "id")
	if !ok {
		fail(w, apperror.New(apperror.KindNotFound, "Conversación no encontrada"))
		return a, uuid.Nil, false
	}
	return a, id, true
}

// messageTarget reads the {id} and {message_id} of the path. A malformed id is not found.
func messageTarget(w http.ResponseWriter, r *http.Request) (domain.Actor, uuid.UUID, uuid.UUID, bool) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return a, uuid.Nil, uuid.Nil, false
	}
	msgID, ok := pathUUID(r, "message_id")
	if !ok {
		fail(w, apperror.New(apperror.KindNotFound, "Mensaje no encontrado"))
		return a, uuid.Nil, uuid.Nil, false
	}
	return a, id, msgID, true
}

func (h *Handler) getConversation(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	v, err := h.svc.Conversation(r.Context(), a, id)
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toConversationDTO(v))
}

func (h *Handler) updateConversation(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	var req struct {
		Name  *string `json:"name"`
		Topic *string `json:"topic"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	v, err := h.svc.UpdateConversation(r.Context(), a, id, usecase.ConversationPatch{Name: req.Name, Topic: req.Topic})
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toConversationDTO(v))
}

func (h *Handler) archiveConversation(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Archive(r.Context(), a, id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listMembers(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	ms, err := h.svc.Members(r.Context(), a, id)
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toMemberDTOs(ms))
}

func (h *Handler) addMembers(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	var req struct {
		UserIDs []string `json:"user_ids"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	ids, err := parseIDs(req.UserIDs)
	if err != nil {
		fail(w, err)
		return
	}
	ms, err := h.svc.AddMembers(r.Context(), a, id, ids)
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toMemberDTOs(ms))
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	target, ok := pathUUID(r, "user_id")
	if !ok {
		fail(w, apperror.New(apperror.KindNotFound, "El usuario no es miembro de la conversación"))
		return
	}
	if err := h.svc.RemoveMember(r.Context(), a, id, target); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) updateMyMembership(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	var req struct {
		NotifyLevel *string    `json:"notify_level"`
		MutedUntil  *time.Time `json:"muted_until"`
		ClearMute   bool       `json:"clear_mute"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	p := usecase.Preferences{MutedUntil: req.MutedUntil, ClearMute: req.ClearMute}
	if req.NotifyLevel != nil {
		lvl := domain.NotifyLevel(*req.NotifyLevel)
		p.NotifyLevel = &lvl
	}
	v, err := h.svc.UpdatePreferences(r.Context(), a, id, p)
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toConversationDTO(v))
}

func (h *Handler) join(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	v, err := h.svc.Join(r.Context(), a, id)
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toConversationDTO(v))
}

func (h *Handler) leave(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Leave(r.Context(), a, id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) send(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	var req struct {
		Body     string   `json:"body"`
		ParentID *string  `json:"parent_id"`
		UserIDs  []string `json:"user_ids"`
		Special  string   `json:"special"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	parent, err := parseOptionalID(req.ParentID)
	if err != nil {
		fail(w, err)
		return
	}
	mentions, err := parseIDs(req.UserIDs)
	if err != nil {
		fail(w, err)
		return
	}
	res, err := h.svc.Send(r.Context(), a, id, usecase.SendInput{
		Body: req.Body, ParentID: parent, UserIDs: mentions, Special: domain.Special(req.Special),
		IdempotencyKey: r.Header.Get("Idempotency-Key"),
	})
	if err != nil {
		fail(w, err)
		return
	}
	status := http.StatusCreated
	if res.Replayed {
		status = http.StatusOK
		w.Header().Set("Idempotent-Replayed", "true")
	}
	httpresponse.JSON(w, status, toMessageDTO(res.Message))
}

func (h *Handler) listMessages(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	before, err := queryInt64Ptr(r, "before_seq")
	if err != nil {
		fail(w, err)
		return
	}
	after, err := queryInt64Ptr(r, "after_seq")
	if err != nil {
		fail(w, err)
		return
	}
	limit, err := queryInt(r, "limit", defaultLimit)
	if err != nil {
		fail(w, err)
		return
	}
	views, err := h.svc.Messages(r.Context(), a, id, port.MessageQuery{BeforeSeq: before, AfterSeq: after, Limit: limit})
	if err != nil {
		fail(w, err)
		return
	}
	writeList(w, toMessageDTOs(views), nil, clampedLimit(limit))
}

func (h *Handler) listReplies(w http.ResponseWriter, r *http.Request) {
	a, id, msgID, ok := messageTarget(w, r)
	if !ok {
		return
	}
	after, err := queryInt64Ptr(r, "after_seq")
	if err != nil {
		fail(w, err)
		return
	}
	var afterSeq int64
	if after != nil {
		afterSeq = *after
	}
	limit, err := queryInt(r, "limit", defaultLimit)
	if err != nil {
		fail(w, err)
		return
	}
	views, err := h.svc.Replies(r.Context(), a, id, msgID, afterSeq, limit)
	if err != nil {
		fail(w, err)
		return
	}
	writeList(w, toMessageDTOs(views), nil, clampedLimit(limit))
}

func (h *Handler) editMessage(w http.ResponseWriter, r *http.Request) {
	a, id, msgID, ok := messageTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	v, err := h.svc.Edit(r.Context(), a, id, msgID, req.Body)
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toMessageDTO(v))
}

func (h *Handler) deleteMessage(w http.ResponseWriter, r *http.Request) {
	a, id, msgID, ok := messageTarget(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), a, id, msgID); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// react returns the handler that adds or removes the reaction of the path.
func (h *Handler) react(add bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, id, msgID, ok := messageTarget(w, r)
		if !ok {
			return
		}
		if err := h.svc.React(r.Context(), a, id, msgID, chi.URLParam(r, "emoji"), add); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handler) markRead(w http.ResponseWriter, r *http.Request) {
	a, id, ok := conversationID(w, r)
	if !ok {
		return
	}
	var req struct {
		Seq int64 `json:"seq"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	if _, err := h.svc.MarkRead(r.Context(), a, id, req.Seq); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) mentions(w http.ResponseWriter, r *http.Request) {
	a, err := actor(r)
	if err != nil {
		fail(w, err)
		return
	}
	limit, err := queryInt(r, "limit", defaultLimit)
	if err != nil {
		fail(w, err)
		return
	}
	rows, err := h.svc.Mentions(r.Context(), a, limit)
	if err != nil {
		fail(w, err)
		return
	}
	writeList(w, toMentionDTOs(rows), nil, clampedLimit(limit))
}
