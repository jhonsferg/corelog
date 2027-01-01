// Package http exposes the git integration: connection management per project, the issue link listing and the
// public webhook receiver of the providers.
package http

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/git/application/port"
	"github.com/jhonsferg/corelog/modules/git/application/usecase"
	"github.com/jhonsferg/corelog/modules/git/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/httpresponse"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/validation"
)

// MaxBodyBytes caps the body of a provider delivery. Push events with many commits are the largest ones.
const MaxBodyBytes = 1 << 20

// Handler serves the git integration routes.
type Handler struct {
	service   *usecase.Service
	jwtSecret string
	publicURL string
}

// NewHandler returns the handler. publicURL is the address the providers reach the API at, used to show the
// webhook URL of a new connection; it may be empty, in which case the path alone is returned.
func NewHandler(service *usecase.Service, jwtSecret, publicURL string) *Handler {
	return &Handler{service: service, jwtSecret: jwtSecret, publicURL: strings.TrimRight(publicURL, "/")}
}

// RegisterRoutes mounts the routes with their full paths.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/projects/{project}/git/connections", func(r chi.Router) {
		r.Use(appmw.Authenticate(h.jwtSecret))
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Delete("/{id}", h.Delete)
	})
	r.Route("/issues/{issue}/git-links", func(r chi.Router) {
		r.Use(appmw.Authenticate(h.jwtSecret))
		r.Get("/", h.Links)
	})
	// Public: the providers call it without a CoreLog token. The signature or token is checked by the use case.
	r.Post("/git/connections/{connection}/webhook", h.Receive)
}

var errProject = apperror.WithCode(apperror.KindNotFound, "project.not_found", "Proyecto no encontrado")

// caller reads the authenticated user and the global role from the request context.
func caller(w http.ResponseWriter, r *http.Request) (uuid.UUID, string, bool) {
	actor, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpresponse.Error(w, apperror.New(apperror.KindUnauthorized, "No autenticado"))
		return uuid.Nil, "", false
	}
	role, _ := appmw.RoleFromContext(r.Context())
	return actor, role, true
}

func uuidParam(w http.ResponseWriter, r *http.Request, name string, notFound error) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		httpresponse.Error(w, notFound)
		return uuid.Nil, false
	}
	return id, true
}

type connectionDTO struct {
	ID        uuid.UUID  `json:"id"`
	ProjectID uuid.UUID  `json:"project_id"`
	Provider  string     `json:"provider"`
	Name      string     `json:"name"`
	CreatedBy *uuid.UUID `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
}

func toConnectionDTO(c domain.Connection) connectionDTO {
	return connectionDTO{ID: c.ID, ProjectID: c.ProjectID, Provider: string(c.Provider), Name: c.Name,
		CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt}
}

// createdDTO is returned once, when a connection is created: it carries the webhook URL and the secret.
type createdDTO struct {
	connectionDTO
	WebhookURL string `json:"webhook_url"`
	Secret     string `json:"secret"`
}

type createRequest struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
}

// Create serves POST /projects/{project}/git/connections. The secret is shown in this response only.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	actor, role, ok := caller(w, r)
	if !ok {
		return
	}
	project, ok := uuidParam(w, r, "project", errProject)
	if !ok {
		return
	}
	var in createRequest
	if err := validation.DecodeStrict(io.LimitReader(r.Body, MaxBodyBytes), &in); err != nil {
		httpresponse.Error(w, apperror.WithCode(apperror.KindValidation, "git.invalid_body", "El cuerpo de la peticion no es valido"))
		return
	}
	res, err := h.service.CreateConnection(r.Context(), actor, role, project, in.Provider, in.Name)
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusCreated, createdDTO{
		connectionDTO: toConnectionDTO(res.Connection),
		WebhookURL:    h.webhookURL(res.Connection.ID),
		Secret:        res.Secret,
	})
}

// List serves GET /projects/{project}/git/connections. Secrets are never listed.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	actor, role, ok := caller(w, r)
	if !ok {
		return
	}
	project, ok := uuidParam(w, r, "project", errProject)
	if !ok {
		return
	}
	list, err := h.service.ListConnections(r.Context(), actor, role, project)
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	out := make([]connectionDTO, 0, len(list))
	for _, c := range list {
		out = append(out, toConnectionDTO(c))
	}
	httpresponse.JSON(w, http.StatusOK, out)
}

// Delete serves DELETE /projects/{project}/git/connections/{id}. The links of the connection are removed with it.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	actor, role, ok := caller(w, r)
	if !ok {
		return
	}
	project, ok := uuidParam(w, r, "project", errProject)
	if !ok {
		return
	}
	id, ok := uuidParam(w, r, "id", domain.ErrConnectionNotFound)
	if !ok {
		return
	}
	if err := h.service.DeleteConnection(r.Context(), actor, role, project, id); err != nil {
		httpresponse.Error(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusNoContent, nil)
}

type linkDTO struct {
	ID           uuid.UUID `json:"id"`
	IssueID      uuid.UUID `json:"issue_id"`
	ConnectionID uuid.UUID `json:"connection_id"`
	Provider     string    `json:"provider"`
	Kind         string    `json:"kind"`
	Ref          string    `json:"ref"`
	Title        string    `json:"title"`
	URL          *string   `json:"url"`
	CreatedAt    time.Time `json:"created_at"`
}

func toLinkDTO(l port.Link) linkDTO {
	var url *string
	if l.URL != "" {
		u := l.URL
		url = &u
	}
	return linkDTO{ID: l.ID, IssueID: l.IssueID, ConnectionID: l.ConnectionID, Provider: string(l.Provider),
		Kind: string(l.Kind), Ref: l.Ref, Title: l.Title, URL: url, CreatedAt: l.CreatedAt}
}

// Links serves GET /issues/{issue}/git-links: the commits, branches and requests linked to an issue the caller can
// see. An issue the caller cannot see is not found.
func (h *Handler) Links(w http.ResponseWriter, r *http.Request) {
	actor, role, ok := caller(w, r)
	if !ok {
		return
	}
	issue, ok := uuidParam(w, r, "issue", domain.ErrIssueNotFound)
	if !ok {
		return
	}
	links, err := h.service.ListIssueLinks(r.Context(), actor, role, issue)
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	out := make([]linkDTO, 0, len(links))
	for _, l := range links {
		out = append(out, toLinkDTO(l))
	}
	httpresponse.JSON(w, http.StatusOK, out)
}

type receiveDTO struct {
	Status string `json:"status"`
	Links  int    `json:"links"`
}

// Receive serves POST /git/connections/{connection}/webhook. The provider headers are copied as they arrived; the use
// case reads the ones of the provider of the connection. A body over MaxBodyBytes is refused before it is read.
func (h *Handler) Receive(w http.ResponseWriter, r *http.Request) {
	connection, err := uuid.Parse(chi.URLParam(r, "connection"))
	if err != nil {
		httpresponse.Error(w, domain.ErrInvalidSignature)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		httpresponse.Error(w, domain.ErrInvalidPayload)
		return
	}
	headers := map[string]string{}
	for _, name := range []string{domain.GitHubCredentialHdr, domain.GitHubDeliveryHdr, domain.GitHubEventHeader,
		domain.GitLabCredentialHdr, domain.GitLabDeliveryHdr, domain.GitLabEventHeader} {
		headers[name] = r.Header.Get(name)
	}
	res, err := h.service.Receive(r.Context(), usecase.ReceiveInput{ConnectionID: connection, Headers: headers, Body: body})
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusAccepted, receiveDTO{Status: res.Status, Links: res.Links})
}

func (h *Handler) webhookURL(id uuid.UUID) string {
	path := "/api/v1/git/connections/" + id.String() + "/webhook"
	return h.publicURL + path
}
