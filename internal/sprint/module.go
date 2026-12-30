package sprint

import (
	httpadapter "github.com/jhonsferg/corelog/internal/sprint/adapter/in/http"
	"github.com/jhonsferg/corelog/internal/sprint/application/port"
	"github.com/jhonsferg/corelog/internal/sprint/application/usecase"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/events"
)

type Module struct {
	Service port.Service
	Handler *httpadapter.Handler
	service *usecase.SprintService
}

// NewModule wires the repository, the project authorizer, the transaction manager and the clock.
func NewModule(repo port.Repository, authorizer port.Authorizer, tx database.TxManager, clk clock.Clock, jwtSecret string) *Module {
	service := usecase.NewSprintService(repo, authorizer, tx, clk)
	return &Module{Service: service, Handler: httpadapter.NewHandler(service, jwtSecret), service: service}
}

// WithEvents connects the publisher of sprint lifecycle events. Without it, starting and completing a sprint
// publishes nothing.
func (m *Module) WithEvents(pub events.Publisher) *Module {
	m.service.WithEvents(pub)
	return m
}
