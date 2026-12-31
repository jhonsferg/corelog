package http

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

type labelResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Color string    `json:"color"`
}

type itemResponse struct {
	ID   uuid.UUID `json:"id"`
	Text string    `json:"text"`
	Done bool      `json:"done"`
}

type checklistResponse struct {
	ID    uuid.UUID      `json:"id"`
	Title string         `json:"title"`
	Items []itemResponse `json:"items"`
}

type commentResponse struct {
	ID         uuid.UUID  `json:"id"`
	AuthorID   *uuid.UUID `json:"author_id"`
	AuthorName string     `json:"author_name"`
	Body       string     `json:"body"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type cardDetailResponse struct {
	cardResponse
	Checklists  []checklistResponse  `json:"checklists"`
	Comments    []commentResponse    `json:"comments"`
	Attachments []attachmentResponse `json:"attachments"`
}

func toLabel(l domain.Label) labelResponse {
	return labelResponse{ID: l.ID, Name: l.Name, Color: l.Color}
}

func toItem(i domain.ChecklistItem) itemResponse {
	return itemResponse{ID: i.ID, Text: i.Text, Done: i.Done}
}

func toChecklist(c domain.Checklist) checklistResponse {
	out := checklistResponse{ID: c.ID, Title: c.Title, Items: make([]itemResponse, len(c.Items))}
	for i, item := range c.Items {
		out.Items[i] = toItem(item)
	}
	return out
}

func toComment(c domain.Comment) commentResponse {
	return commentResponse{ID: c.ID, AuthorID: c.AuthorID, AuthorName: c.AuthorName, Body: c.Body, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
}

func toDetail(d domain.CardDetail) cardDetailResponse {
	out := cardDetailResponse{cardResponse: toCard(d.Card), Checklists: make([]checklistResponse, len(d.Checklists)), Comments: make([]commentResponse, len(d.Comments))}
	for i, c := range d.Checklists {
		out.Checklists[i] = toChecklist(c)
	}
	for i, c := range d.Comments {
		out.Comments[i] = toComment(c)
	}
	out.Attachments = make([]attachmentResponse, len(d.Attachments))
	for i, a := range d.Attachments {
		out.Attachments[i] = toAttachment(a)
	}
	return out
}

func (h *Handler) detailRoutes(r chi.Router) {
	r.Post("/boards/{id}/labels", h.createLabel)
	r.Patch("/labels/{id}", h.updateLabel)
	r.Delete("/labels/{id}", h.deleteLabel)
	r.Put("/cards/{id}/labels", h.setCardLabels)
	r.Put("/cards/{id}/assignees", h.setCardAssignees)
	r.Put("/cards/{id}/due", h.setCardDue)
	r.Post("/cards/{id}/checklists", h.createChecklist)
	r.Delete("/checklists/{id}", h.deleteChecklist)
	r.Post("/checklists/{id}/items", h.createItem)
	r.Patch("/checklist-items/{id}", h.updateItem)
	r.Delete("/checklist-items/{id}", h.deleteItem)
	r.Post("/cards/{id}/comments", h.createComment)
	r.Patch("/comments/{id}", h.updateComment)
	r.Delete("/comments/{id}", h.deleteComment)
}

type labelBody struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (h *Handler) createLabel(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	var in labelBody
	if !ok || !decode(w, r, &in) {
		return
	}
	label, err := h.service.CreateLabel(r.Context(), user, id, in.Name, in.Color)
	answer(w, http.StatusCreated, toLabel(label), err)
}

func (h *Handler) updateLabel(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrLabelNotFound)
	var in labelBody
	if !ok || !decode(w, r, &in) {
		return
	}
	label, err := h.service.UpdateLabel(r.Context(), user, id, in.Name, in.Color)
	answer(w, http.StatusOK, toLabel(label), err)
}

func (h *Handler) deleteLabel(w http.ResponseWriter, r *http.Request) {
	if user, id, ok := target(w, r, domain.ErrLabelNotFound); ok {
		answer(w, http.StatusNoContent, nil, h.service.DeleteLabel(r.Context(), user, id))
	}
}

func (h *Handler) setCardLabels(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	var in struct {
		LabelIDs []uuid.UUID `json:"label_ids"`
	}
	if !ok || !decode(w, r, &in) {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.SetCardLabels(r.Context(), user, id, in.LabelIDs))
}

func (h *Handler) setCardAssignees(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	var in struct {
		UserIDs []uuid.UUID `json:"user_ids"`
	}
	if !ok || !decode(w, r, &in) {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.SetCardAssignees(r.Context(), user, id, in.UserIDs))
}

func (h *Handler) setCardDue(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	var in struct {
		DueDate *string `json:"due_date"`
		Done    bool    `json:"done"`
	}
	if !ok || !decode(w, r, &in) {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.SetCardDue(r.Context(), user, id, in.DueDate, in.Done))
}

func (h *Handler) createChecklist(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	var in struct {
		Title string `json:"title"`
	}
	if !ok || !decode(w, r, &in) {
		return
	}
	checklist, err := h.service.CreateChecklist(r.Context(), user, id, in.Title)
	answer(w, http.StatusCreated, toChecklist(checklist), err)
}

func (h *Handler) deleteChecklist(w http.ResponseWriter, r *http.Request) {
	if user, id, ok := target(w, r, domain.ErrChecklistNotFound); ok {
		answer(w, http.StatusNoContent, nil, h.service.DeleteChecklist(r.Context(), user, id))
	}
}

func (h *Handler) createItem(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrChecklistNotFound)
	var in struct {
		Text string `json:"text"`
	}
	if !ok || !decode(w, r, &in) {
		return
	}
	item, err := h.service.CreateItem(r.Context(), user, id, in.Text)
	answer(w, http.StatusCreated, toItem(item), err)
}

func (h *Handler) updateItem(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrItemNotFound)
	var in struct {
		Text *string `json:"text"`
		Done *bool   `json:"done"`
	}
	if !ok || !decode(w, r, &in) {
		return
	}
	item, err := h.service.UpdateItem(r.Context(), user, id, in.Text, in.Done)
	answer(w, http.StatusOK, toItem(item), err)
}

func (h *Handler) deleteItem(w http.ResponseWriter, r *http.Request) {
	if user, id, ok := target(w, r, domain.ErrItemNotFound); ok {
		answer(w, http.StatusNoContent, nil, h.service.DeleteItem(r.Context(), user, id))
	}
}

type commentBody struct {
	Body string `json:"body"`
}

func (h *Handler) createComment(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	var in commentBody
	if !ok || !decode(w, r, &in) {
		return
	}
	comment, err := h.service.CreateComment(r.Context(), user, id, in.Body)
	answer(w, http.StatusCreated, toComment(comment), err)
}

func (h *Handler) updateComment(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCommentNotFound)
	var in commentBody
	if !ok || !decode(w, r, &in) {
		return
	}
	comment, err := h.service.UpdateComment(r.Context(), user, id, in.Body)
	answer(w, http.StatusOK, toComment(comment), err)
}

func (h *Handler) deleteComment(w http.ResponseWriter, r *http.Request) {
	if user, id, ok := target(w, r, domain.ErrCommentNotFound); ok {
		answer(w, http.StatusNoContent, nil, h.service.DeleteComment(r.Context(), user, id))
	}
}
