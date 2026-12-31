// Package importexport is the CSV import and project export hexagon.
package importexport

import (
	httpadapter "github.com/jhonsferg/corelog/modules/importexport/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/importexport/adapter/out/source"
	"github.com/jhonsferg/corelog/modules/importexport/application/usecase"
)

// Module bundles the service (which also runs the queued imports) and the handler.
type Module struct {
	Service *usecase.Service
	Handler *httpadapter.Handler
}

// NewModule wires the use cases. Without an explicit source parser, the exports of the supported tools are read by
// the built-in registry.
func NewModule(deps usecase.Deps, jwtSecret string) *Module {
	if deps.Sources == nil {
		deps.Sources = source.Registry{}
	}
	service := usecase.NewService(deps)
	return &Module{Service: service, Handler: httpadapter.NewHandler(service, jwtSecret)}
}
