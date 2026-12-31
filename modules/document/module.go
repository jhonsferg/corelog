// Package document is the module that generates PDF and XLSX documents from tables sent by the caller.
// It is stateless: no database and no object store. See INTEGRATION.md for the routes and the limits.
package document

import (
	httpadapter "github.com/jhonsferg/corelog/modules/document/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/document/adapter/out/pdf"
	"github.com/jhonsferg/corelog/modules/document/adapter/out/xlsx"
	"github.com/jhonsferg/corelog/modules/document/application/usecase"
	"github.com/jhonsferg/corelog/modules/document/domain"
)

// Module wires the document hexagon.
type Module struct {
	Handler *httpadapter.Handler
}

// NewModule builds the module with the default limits. jwtSecret verifies the access tokens of the
// callers; the module keeps no state, so it needs no database, object store or file directory.
func NewModule(jwtSecret string) *Module {
	service := usecase.NewService(domain.DefaultLimits(), pdf.NewReport(), xlsx.NewWorkbook())
	return &Module{Handler: httpadapter.NewHandler(service, jwtSecret)}
}
