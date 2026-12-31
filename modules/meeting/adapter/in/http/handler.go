package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	apperror "github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/httpresponse"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/orgscope"
	"github.com/jhonsferg/corelog/platform/ratelimit"
	"github.com/jhonsferg/corelog/platform/validation"

	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

// Body limits. JSON requests are small; webhook bodies from the media server are small too.
const (
	maxJSONBody    = 64 << 10
	maxWebhookBody = 64 << 10
)

// TicketHeader carries the lobby ticket of a waiting guest on the status and cancel endpoints.
const TicketHeader = "X-Lobby-Ticket"

// Limits are the rate limits of the public and join endpoints. A nil limiter allows everything, which is how tests and
// local development run. The limiters are process-local: each replica counts on its own.
type Limits struct {
	// Preflight limits GET /meetings/{slug} per client address.
	Preflight *ratelimit.Limiter
	// KnockIP limits knocks per client address; KnockRoom limits them per room.
	KnockIP   *ratelimit.Limiter
	KnockRoom *ratelimit.Limiter
	// Ticket limits the status and cancel calls per lobby ticket.
	Ticket *ratelimit.Limiter
	// LobbyJoin limits the ticket exchange per client address.
	LobbyJoin *ratelimit.Limiter
	// Join limits joins per signed-in account.
	Join *ratelimit.Limiter
}

// Handler serves the meeting routes.
type Handler struct {
	svc       port.Service
	jwtSecret string
	limits    Limits
}

// NewHandler builds the handler over the meeting use cases. jwtSecret verifies the access tokens of the authenticated
// routes; limits are the rate limits of the public routes (zero values disable them).
func NewHandler(svc port.Service, jwtSecret string, limits Limits) *Handler {
	return &Handler{svc: svc, jwtSecret: jwtSecret, limits: limits}
}

// actor returns the account of the authenticated caller, or answers 401.
func actor(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		fail(w, apperror.New(apperror.KindUnauthorized, "No autenticado"))
	}
	return id, ok
}

// fail answers an error. A missing media provider is 503 with the Spanish message of the domain; every other error goes
// through the shared error envelope.
func fail(w http.ResponseWriter, err error) {
	if !errors.Is(err, domain.ErrMediaUnavailable) {
		httpresponse.Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{
		"message": err.Error(),
		"code":    apperror.CodeOf(err),
	}})
}

// decode reads one JSON object with no unknown members. A failure answers 422 and reports false.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	if err := validation.DecodeStrict(r.Body, dst); err != nil {
		fail(w, apperror.New(apperror.KindValidation, "El cuerpo de la solicitud no es válido"))
		return false
	}
	return true
}

// uuidParam reads a UUID path parameter. A malformed value is treated as an unknown participant or request.
func uuidParam(r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	return id, err == nil
}

// slugOf returns the slug of the path. Validation happens in the use case, where unknown slugs are not found.
func slugOf(r *http.Request) string { return chi.URLParam(r, "slug") }

// CreateRoom handles POST /meetings.
func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body createRoomRequest
	if !decode(w, r, &body) {
		return
	}
	in, err := toCreateInput(body)
	if err != nil {
		fail(w, err)
		return
	}
	view, err := h.svc.CreateRoom(r.Context(), actorID, in)
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusCreated, toRoomResponse(view))
}

func toCreateInput(b createRoomRequest) (port.CreateRoomInput, error) {
	orgID, err := uuid.Parse(b.OrganizationID)
	if err != nil {
		return port.CreateRoomInput{}, domain.InvalidInput("La organización indicada no es válida")
	}
	in := port.CreateRoomInput{
		OrganizationID:  orgID,
		Kind:            domain.Kind(b.Kind),
		Title:           b.Title,
		StartsAt:        b.StartsAt,
		EndsAt:          b.EndsAt,
		LobbyPolicy:     domain.LobbyPolicy(b.LobbyPolicy),
		GuestPolicy:     domain.GuestPolicy(b.GuestPolicy),
		Passcode:        b.Passcode,
		Locked:          b.Locked,
		MaxParticipants: b.MaxParticipants,
	}
	if b.ProjectID != "" {
		id, err := uuid.Parse(b.ProjectID)
		if err != nil {
			return port.CreateRoomInput{}, domain.InvalidInput("El proyecto indicado no es válido")
		}
		in.ProjectID = &id
	}
	if b.CalendarEventID != "" {
		id, err := uuid.Parse(b.CalendarEventID)
		if err != nil {
			return port.CreateRoomInput{}, domain.InvalidInput("El evento de calendario indicado no es válido")
		}
		in.CalendarEventID = &id
	}
	return in, nil
}

// ListRooms handles GET /meetings. The organization is named in the X-Organization-ID header; a missing or malformed
// header is a validation error, and a caller outside the organization gets 403 from the use case.
func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	orgID, err := uuid.Parse(r.Header.Get(orgscope.Header))
	if err != nil {
		fail(w, domain.InvalidInput("La organización indicada no es válida"))
		return
	}
	views, err := h.svc.ListRooms(r.Context(), actorID, orgID)
	if err != nil {
		fail(w, err)
		return
	}
	rooms := make([]roomResponse, 0, len(views))
	for _, v := range views {
		rooms = append(rooms, toRoomResponse(v))
	}
	httpresponse.JSON(w, http.StatusOK, rooms)
}

// Preflight handles GET /meetings/{slug}. It is public and returns the limited view.
func (h *Handler) Preflight(w http.ResponseWriter, r *http.Request) {
	pre, err := h.svc.Preflight(r.Context(), slugOf(r))
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, preflightResponse{
		Title:            pre.Title,
		Kind:             string(pre.Kind),
		Status:           string(pre.Status),
		RequiresLogin:    pre.RequiresLogin,
		RequiresPasscode: pre.RequiresPasscode,
		AcceptsGuests:    pre.AcceptsGuests,
		LobbyRequired:    pre.LobbyRequired,
	})
}

// Join handles POST /meetings/{slug}/join for signed-in members.
func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	res, err := h.svc.Join(r.Context(), actorID, slugOf(r))
	if err != nil {
		fail(w, err)
		return
	}
	status, body := toJoinResponse(res)
	httpresponse.JSON(w, status, body)
}

// Knock handles POST /meetings/{slug}/knock for link visitors.
func (h *Handler) Knock(w http.ResponseWriter, r *http.Request) {
	var body knockRequest
	if !decode(w, r, &body) {
		return
	}
	res, err := h.svc.Knock(r.Context(), slugOf(r), port.KnockInput{Name: body.Name, Passcode: body.Passcode})
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusAccepted, knockResponse{
		RequestID:   res.RequestID,
		LobbyTicket: res.Ticket,
		Status:      string(res.Status),
	})
}

// LobbyStatus handles GET /meetings/{slug}/lobby with the ticket header.
func (h *Handler) LobbyStatus(w http.ResponseWriter, r *http.Request) {
	view, err := h.svc.LobbyStatus(r.Context(), slugOf(r), r.Header.Get(TicketHeader))
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, lobbyStatusResponse{Status: string(view.Status)})
}

// CancelLobby handles DELETE /meetings/{slug}/lobby: the waiting guest leaves the lobby.
func (h *Handler) CancelLobby(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.CancelLobby(r.Context(), slugOf(r), r.Header.Get(TicketHeader)); err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusNoContent, nil)
}

// LobbyJoin handles POST /meetings/{slug}/lobby/join: an admitted guest exchanges the ticket for a token.
func (h *Handler) LobbyJoin(w http.ResponseWriter, r *http.Request) {
	var body lobbyJoinRequest
	if !decode(w, r, &body) {
		return
	}
	res, err := h.svc.LobbyJoin(r.Context(), slugOf(r), body.LobbyTicket)
	if err != nil {
		fail(w, err)
		return
	}
	status, out := toJoinResponse(res)
	httpresponse.JSON(w, status, out)
}

// LobbyRequests handles GET /meetings/{slug}/lobby/requests: the host and co-host list who is waiting.
func (h *Handler) LobbyRequests(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	rows, err := h.svc.LobbyRequests(r.Context(), actorID, slugOf(r))
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toLobbyRequestResponses(rows))
}

// Decide handles the admit and deny endpoints of the lobby.
func (h *Handler) Decide(admit bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actorID, ok := actor(w, r)
		if !ok {
			return
		}
		requestID, ok := uuidParam(r, "requestID")
		if !ok {
			fail(w, domain.ErrNotFound)
			return
		}
		if err := h.svc.Decide(r.Context(), actorID, slugOf(r), requestID, admit); err != nil {
			fail(w, err)
			return
		}
		httpresponse.JSON(w, http.StatusNoContent, nil)
	}
}

// Participants handles GET /meetings/{slug}/participants.
func (h *Handler) Participants(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	list, err := h.svc.Participants(r.Context(), actorID, slugOf(r))
	if err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toParticipantResponses(list))
}

// ChangeRole handles PUT /meetings/{slug}/participants/{participantID}/role.
func (h *Handler) ChangeRole(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	participantID, ok := uuidParam(r, "participantID")
	if !ok {
		fail(w, domain.ErrParticipantNotFound)
		return
	}
	var body roleRequest
	if !decode(w, r, &body) {
		return
	}
	if err := h.svc.ChangeRole(r.Context(), actorID, slugOf(r), participantID, domain.Role(body.Role)); err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusNoContent, nil)
}

// Mute handles POST /meetings/{slug}/participants/{participantID}/mute.
func (h *Handler) Mute(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	participantID, ok := uuidParam(r, "participantID")
	if !ok {
		fail(w, domain.ErrParticipantNotFound)
		return
	}
	var body muteRequest
	if !decode(w, r, &body) {
		return
	}
	req := port.MuteRequest{Source: domain.TrackSource(body.Source)}
	if err := h.svc.Mute(r.Context(), actorID, slugOf(r), participantID, req); err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusNoContent, nil)
}

// Remove handles DELETE /meetings/{slug}/participants/{participantID}.
func (h *Handler) Remove(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	participantID, ok := uuidParam(r, "participantID")
	if !ok {
		fail(w, domain.ErrParticipantNotFound)
		return
	}
	if err := h.svc.Remove(r.Context(), actorID, slugOf(r), participantID); err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusNoContent, nil)
}

// SetLocked handles the lock and unlock endpoints.
func (h *Handler) SetLocked(locked bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actorID, ok := actor(w, r)
		if !ok {
			return
		}
		if err := h.svc.SetLocked(r.Context(), actorID, slugOf(r), locked); err != nil {
			fail(w, err)
			return
		}
		httpresponse.JSON(w, http.StatusNoContent, nil)
	}
}

// End handles POST /meetings/{slug}/end.
func (h *Handler) End(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	if err := h.svc.End(r.Context(), actorID, slugOf(r)); err != nil {
		fail(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusNoContent, nil)
}

// Webhook handles POST /api/v1/meetings/livekit/webhook. It is not authenticated by JWT: the LiveKit signature in the
// Authorization header is the credential, verified against the body.
func (h *Handler) Webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBody))
	if err != nil {
		fail(w, apperror.New(apperror.KindValidation, "El cuerpo de la solicitud no es válido"))
		return
	}
	if err := h.svc.HandleWebhook(r.Context(), body, r.Header.Get("Authorization")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}
