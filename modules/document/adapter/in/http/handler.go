// Package http exposes the document module under /documents. Generation is stateless: the file is built
// in memory within the limits and streamed back in the response.
package http

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/jhonsferg/corelog/modules/document/application/usecase"
	"github.com/jhonsferg/corelog/modules/document/domain"
	"github.com/jhonsferg/corelog/platform/httpresponse"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/validation"
)

// Handler serves the routes of the module.
type Handler struct {
	service   *usecase.Service
	jwtSecret string
}

// NewHandler builds the handler.
func NewHandler(service *usecase.Service, jwtSecret string) *Handler {
	return &Handler{service: service, jwtSecret: jwtSecret}
}

// RegisterRoutes mounts the routes. Every route requires a valid access token.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/documents", func(r chi.Router) {
		r.Use(appmw.Authenticate(h.jwtSecret))
		r.Get("/templates", h.listTemplates)
		r.Post("/", h.generate)
	})
}

func (h *Handler) listTemplates(w http.ResponseWriter, _ *http.Request) {
	infos := h.service.ListTemplates()
	out := make([]templateResponse, len(infos))
	for i, info := range infos {
		out[i] = toTemplateResponse(info)
	}
	httpresponse.JSON(w, http.StatusOK, out)
}

func (h *Handler) generate(w http.ResponseWriter, r *http.Request) {
	limits := h.service.Limits()
	var req generateRequest
	body := http.MaxBytesReader(w, r.Body, limits.MaxBodyBytes)
	if err := validation.DecodeStrict(body, &req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpresponse.Error(w, domain.Invalid("body", fmt.Sprintf("supera el tamaño máximo de %d bytes", limits.MaxBodyBytes)))
			return
		}
		httpresponse.Error(w, domain.Invalid("body", "no es un JSON válido para esta operación"))
		return
	}

	template, err := domain.ParseTemplate(req.TemplateID)
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	doc, err := h.service.Generate(template, domain.Table{Title: req.Title, Columns: req.Columns, Rows: req.Rows})
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	writeDocument(w, doc)
}

// writeDocument streams the file with its media type and a safe attachment name.
func writeDocument(w http.ResponseWriter, doc usecase.Document) {
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": doc.Name})
	if disposition == "" {
		disposition = "attachment"
	}
	w.Header().Set("Content-Type", doc.ContentType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", strconv.Itoa(len(doc.Body)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(doc.Body)
}
