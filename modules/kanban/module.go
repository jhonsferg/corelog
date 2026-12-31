// Package kanban is the module of the lightweight boards of an organization.
package kanban

import (
	"github.com/jmoiron/sqlx"

	httpadapter "github.com/jhonsferg/corelog/modules/kanban/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/kanban/adapter/out/postgres"
	"github.com/jhonsferg/corelog/modules/kanban/application/usecase"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
)

// Module wires the Kanban hexagon.
type Module struct {
	Handler *httpadapter.Handler
}

// NewModule builds the module on the shared database.
func NewModule(db *sqlx.DB, jwtSecret string) *Module {
	service := usecase.NewService(postgres.NewRepository(db), database.NewTxManager(db), clock.RealClock{})
	return &Module{Handler: httpadapter.NewHandler(service, jwtSecret)}
}
