package http

import (
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/application/usecase"
	"github.com/jhonsferg/corelog/modules/kanban/domain"
	"github.com/jhonsferg/corelog/platform/httpresponse"
)

type attachmentResponse struct {
	ID          uuid.UUID `json:"id"`
	FileName    string    `json:"file_name"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
}

type activityResponse struct {
	ID        uuid.UUID  `json:"id"`
	CardID    *uuid.UUID `json:"card_id"`
	ActorName string     `json:"actor_name"`
	Action    string     `json:"action"`
	Detail    string     `json:"detail"`
	CreatedAt time.Time  `json:"created_at"`
}

type templateResponse struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Lists       []string `json:"lists"`
}

// The export is a portable document: names instead of identifiers.
type exportDocument struct {
	Format      string        `json:"format"`
	Version     int           `json:"version"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Background  string        `json:"background"`
	Labels      []exportLabel `json:"labels"`
	Lists       []exportList  `json:"lists"`
}

type exportLabel struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type exportList struct {
	Name     string       `json:"name"`
	Archived bool         `json:"archived"`
	Cards    []exportCard `json:"cards"`
}

type exportCard struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Archived    bool              `json:"archived"`
	DueDate     *string           `json:"due_date"`
	Done        bool              `json:"done"`
	Labels      []exportLabel     `json:"labels"`
	Checklists  []exportChecklist `json:"checklists"`
}

type exportChecklist struct {
	Title string       `json:"title"`
	Items []exportItem `json:"items"`
}

type exportItem struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

func toAttachment(a domain.Attachment) attachmentResponse {
	return attachmentResponse{ID: a.ID, FileName: a.FileName, ContentType: a.ContentType, Size: a.Size, CreatedAt: a.CreatedAt}
}

func toExport(e usecase.Export) exportDocument {
	board := e.Content.Board
	doc := exportDocument{
		Format: "corelog.kanban.board", Version: 1, Name: board.Name, Description: board.Description,
		Background: board.Background, Labels: []exportLabel{}, Lists: make([]exportList, len(e.Content.Lists)),
	}
	labels := map[uuid.UUID]exportLabel{}
	for _, l := range e.Content.Labels {
		labels[l.ID] = exportLabel{Name: l.Name, Color: l.Color}
		doc.Labels = append(doc.Labels, labels[l.ID])
	}
	index := map[uuid.UUID]int{}
	for i, l := range e.Content.Lists {
		doc.Lists[i] = exportList{Name: l.Name, Archived: l.ArchivedAt != nil, Cards: []exportCard{}}
		index[l.ID] = i
	}
	for _, c := range e.Content.Cards {
		card := exportCard{
			Title: c.Title, Description: c.Description, Archived: c.ArchivedAt != nil, DueDate: c.DueDate, Done: c.Done,
			Labels: []exportLabel{}, Checklists: []exportChecklist{},
		}
		for _, id := range c.LabelIDs {
			card.Labels = append(card.Labels, labels[id])
		}
		for _, checklist := range e.Checklists[c.ID] {
			out := exportChecklist{Title: checklist.Title, Items: []exportItem{}}
			for _, item := range checklist.Items {
				out.Items = append(out.Items, exportItem{Text: item.Text, Done: item.Done})
			}
			card.Checklists = append(card.Checklists, out)
		}
		if i, ok := index[c.ListID]; ok {
			doc.Lists[i].Cards = append(doc.Lists[i].Cards, card)
		}
	}
	return doc
}

func (h *Handler) fileRoutes(r chi.Router) {
	r.Get("/templates", h.listTemplates)
	r.Get("/boards/{id}/activity", h.listActivity)
	r.Get("/boards/{id}/export", h.exportBoard)
	r.Post("/cards/{id}/attachments", h.upload)
	r.Get("/attachments/{id}", h.download)
	r.Delete("/attachments/{id}", h.removeAttachment)
}

func (h *Handler) listTemplates(w http.ResponseWriter, _ *http.Request) {
	templates := domain.Templates()
	out := make([]templateResponse, len(templates))
	for i, t := range templates {
		out[i] = templateResponse(t)
	}
	httpresponse.JSON(w, http.StatusOK, out)
}

func (h *Handler) listActivity(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	if !ok {
		return
	}
	var card *uuid.UUID
	if raw := r.URL.Query().Get("card_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			httpresponse.Error(w, domain.ErrCardNotFound)
			return
		}
		card = &parsed
	}
	entries, err := h.service.Activity(r.Context(), user, id, card)
	out := make([]activityResponse, len(entries))
	for i, a := range entries {
		out[i] = activityResponse{ID: a.ID, CardID: a.CardID, ActorName: a.ActorName, Action: a.Action, Detail: a.Detail, CreatedAt: a.CreatedAt}
	}
	answer(w, http.StatusOK, out, err)
}

func (h *Handler) exportBoard(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	if !ok {
		return
	}
	export, err := h.service.Export(r.Context(), user, id)
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, toExport(export))
}

// upload reads the multipart field "file".
func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrCardNotFound)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, domain.MaxAttachmentSize+(1<<20))
	file, header, err := r.FormFile("file")
	if err != nil {
		httpresponse.Error(w, domain.Invalid("file", "falta el archivo o supera los 10 MB"))
		return
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, domain.MaxAttachmentSize+1))
	if err != nil {
		httpresponse.Error(w, domain.Invalid("file", "no se pudo leer el archivo"))
		return
	}
	attachment, err := h.service.Upload(r.Context(), user, id, header.Filename, data)
	answer(w, http.StatusCreated, toAttachment(attachment), err)
}

// download always answers as a file to save, so nothing uploaded runs in the browser on this origin.
func (h *Handler) download(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrAttachmentNotFound)
	if !ok {
		return
	}
	attachment, file, err := h.service.Download(r.Context(), user, id)
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	defer func() { _ = file.Close() }()
	w.Header().Set("Content-Type", attachment.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(attachment.Size, 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": attachment.FileName}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, file)
}

func (h *Handler) removeAttachment(w http.ResponseWriter, r *http.Request) {
	if user, id, ok := target(w, r, domain.ErrAttachmentNotFound); ok {
		answer(w, http.StatusNoContent, nil, h.service.RemoveAttachment(r.Context(), user, id))
	}
}
