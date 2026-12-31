// Package http exposes the Kanban boards under /kanban.
package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/application/usecase"
	"github.com/jhonsferg/corelog/modules/kanban/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/httpresponse"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/validation"
)

// maxBody bounds the request bodies of the module.
const maxBody = 64 << 10

// Handler serves the routes of the module.
type Handler struct {
	service   *usecase.Service
	jwtSecret string
}

// NewHandler builds the handler.
func NewHandler(service *usecase.Service, jwtSecret string) *Handler {
	return &Handler{service: service, jwtSecret: jwtSecret}
}

// RegisterRoutes mounts the routes.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/kanban", func(r chi.Router) {
		r.Use(appmw.Authenticate(h.jwtSecret))
		r.Get("/boards", h.listBoards)
		r.Post("/boards", h.createBoard)
		r.Get("/boards/{id}", h.getBoard)
		r.Patch("/boards/{id}", h.updateBoard)
		r.Delete("/boards/{id}", h.deleteBoard)
		r.Get("/boards/{id}/members", h.listMembers)
		r.Put("/boards/{id}/members/{userID}", h.setMember)
		r.Delete("/boards/{id}/members/{userID}", h.removeMember)
		r.Get("/boards/{id}/teams", h.listTeams)
		r.Put("/boards/{id}/teams/{team_id}", h.setTeam)
		r.Delete("/boards/{id}/teams/{team_id}", h.removeTeam)
		r.Post("/boards/{id}/lists", h.createList)
		r.Patch("/lists/{id}", h.updateList)
		r.Post("/lists/{id}/move", h.moveList)
		r.Post("/lists/{id}/cards", h.createCard)
		r.Get("/cards/{id}", h.getCard)
		r.Patch("/cards/{id}", h.updateCard)
		r.Delete("/cards/{id}", h.deleteCard)
		r.Post("/cards/{id}/move", h.moveCard)
		h.detailRoutes(r)
		h.fileRoutes(r)
	})
}

// target returns the caller and the {id} of the path. notFound is the answer to a malformed id.
func target(w http.ResponseWriter, r *http.Request, notFound error) (user, id uuid.UUID, ok bool) {
	if user, ok = caller(w, r); !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpresponse.Error(w, notFound)
		return user, id, false
	}
	return user, id, true
}

func caller(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpresponse.Error(w, apperror.New(apperror.KindUnauthorized, "not authenticated"))
	}
	return id, ok
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := validation.DecodeStrict(http.MaxBytesReader(w, r.Body, maxBody), dst); err != nil {
		httpresponse.Error(w, domain.Invalid("body", "no es un JSON válido para esta operación"))
		return false
	}
	return true
}

// answer writes the result of a use case.
func answer(w http.ResponseWriter, status int, data any, err error) {
	switch {
	case err != nil:
		httpresponse.Error(w, err)
	case status == http.StatusNoContent:
		w.WriteHeader(status)
	default:
		httpresponse.JSON(w, status, data)
	}
}

func (h *Handler) listBoards(w http.ResponseWriter, r *http.Request) {
	user, ok := caller(w, r)
	if !ok {
		return
	}
	views, err := h.service.ListBoards(r.Context(), user, r.URL.Query().Get("archived") == "true")
	boards := make([]boardResponse, len(views))
	for i, v := range views {
		boards[i] = toBoard(v)
	}
	answer(w, http.StatusOK, boards, err)
}

func (h *Handler) createBoard(w http.ResponseWriter, r *http.Request) {
	user, ok := caller(w, r)
	if !ok {
		return
	}
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Visibility  string `json:"visibility"`
		Background  string `json:"background"`
		Template    string `json:"template"`
	}
	if !decode(w, r, &in) {
		return
	}
	view, err := h.service.CreateBoard(r.Context(), user, usecase.NewBoard(in))
	answer(w, http.StatusCreated, toBoard(view), err)
}

func (h *Handler) getBoard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	if !ok {
		return
	}
	content, err := h.service.Board(r.Context(), user, id, r.URL.Query().Get("include_archived") == "true")
	answer(w, http.StatusOK, toContent(content), err)
}

func (h *Handler) updateBoard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	if !ok {
		return
	}
	var in struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Visibility  *string `json:"visibility"`
		Background  *string `json:"background"`
		Archived    *bool   `json:"archived"`
		Version     int     `json:"version"`
	}
	if !decode(w, r, &in) {
		return
	}
	view, err := h.service.UpdateBoard(r.Context(), user, id, usecase.BoardChange(in))
	answer(w, http.StatusOK, toBoard(view), err)
}

func (h *Handler) deleteBoard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	if !ok {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.DeleteBoard(r.Context(), user, id))
}

func (h *Handler) listMembers(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	if !ok {
		return
	}
	members, err := h.service.Members(r.Context(), user, id)
	out := make([]memberResponse, len(members))
	for i, m := range members {
		out[i] = memberResponse{UserID: m.UserID, Name: m.Name, Role: m.Role.String()}
	}
	answer(w, http.StatusOK, out, err)
}

func (h *Handler) member(w http.ResponseWriter, r *http.Request) (user, board, member uuid.UUID, ok bool) {
	if user, board, ok = target(w, r, domain.ErrBoardNotFound); !ok {
		return
	}
	member, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		httpresponse.Error(w, domain.ErrMemberNotFound)
		return user, board, member, false
	}
	return user, board, member, true
}

func (h *Handler) setMember(w http.ResponseWriter, r *http.Request) {
	user, board, member, ok := h.member(w, r)
	if !ok {
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if !decode(w, r, &in) {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.SetMember(r.Context(), user, board, member, in.Role))
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	user, board, member, ok := h.member(w, r)
	if !ok {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.RemoveMember(r.Context(), user, board, member))
}

func (h *Handler) createList(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	if !ok {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	list, err := h.service.CreateList(r.Context(), user, id, in.Name)
	answer(w, http.StatusCreated, toList(list), err)
}

func (h *Handler) updateList(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrListNotFound)
	if !ok {
		return
	}
	var in struct {
		Name     *string `json:"name"`
		Archived *bool   `json:"archived"`
	}
	if !decode(w, r, &in) {
		return
	}
	list, err := h.service.UpdateList(r.Context(), user, id, in.Name, in.Archived)
	answer(w, http.StatusOK, toList(list), err)
}

func (h *Handler) moveList(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrListNotFound)
	if !ok {
		return
	}
	var in struct {
		AfterID *uuid.UUID `json:"after_id"`
	}
	if !decode(w, r, &in) {
		return
	}
	list, err := h.service.MoveList(r.Context(), user, id, in.AfterID)
	answer(w, http.StatusOK, toList(list), err)
}

func (h *Handler) createCard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrListNotFound)
	if !ok {
		return
	}
	var in struct {
		Title string `json:"title"`
	}
	if !decode(w, r, &in) {
		return
	}
	card, err := h.service.CreateCard(r.Context(), user, id, in.Title)
	answer(w, http.StatusCreated, toCard(card), err)
}

func (h *Handler) getCard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	if !ok {
		return
	}
	detail, err := h.service.CardDetail(r.Context(), user, id)
	answer(w, http.StatusOK, toDetail(detail), err)
}

func (h *Handler) updateCard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	if !ok {
		return
	}
	var in struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Archived    *bool   `json:"archived"`
		Version     int     `json:"version"`
	}
	if !decode(w, r, &in) {
		return
	}
	card, err := h.service.UpdateCard(r.Context(), user, id, usecase.CardChange(in))
	answer(w, http.StatusOK, toCard(card), err)
}

func (h *Handler) deleteCard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	if !ok {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.DeleteCard(r.Context(), user, id))
}

func (h *Handler) moveCard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	if !ok {
		return
	}
	var in struct {
		ListID  uuid.UUID  `json:"list_id"`
		AfterID *uuid.UUID `json:"after_id"`
	}
	if !decode(w, r, &in) {
		return
	}
	card, err := h.service.MoveCard(r.Context(), user, id, in.ListID, in.AfterID)
	answer(w, http.StatusOK, toCard(card), err)
}
