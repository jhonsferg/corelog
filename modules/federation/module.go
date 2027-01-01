// Package federation is the optional sign-in with GitHub, Google, Microsoft and GitLab. It owns the pending records
// and the identities; the accounts, consents, second factor and sessions come from the other modules through ports
// whose adapters live in cmd/internal/app.
package federation

import (
	httpadapter "github.com/jhonsferg/corelog/modules/federation/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/federation/application/usecase"
)

// Module bundles the use case and the HTTP handler.
type Module struct {
	Service *usecase.Service
	Handler *httpadapter.Handler
}

// NewModule wires the federated sign-in from its use case dependencies and the HTTP options.
func NewModule(deps usecase.Deps, sessions httpadapter.SessionWriter, opts httpadapter.Options) *Module {
	service := usecase.New(deps)
	return &Module{Service: service, Handler: httpadapter.NewHandler(service, sessions, opts)}
}
