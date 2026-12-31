// Package kanban is the module of the lightweight boards of an organization.
package kanban

import (
	"github.com/jmoiron/sqlx"

	httpadapter "github.com/jhonsferg/corelog/modules/kanban/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/kanban/adapter/out/postgres"
	"github.com/jhonsferg/corelog/modules/kanban/application/port"
	"github.com/jhonsferg/corelog/modules/kanban/application/usecase"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/filestorage"
)

// Module wires the Kanban hexagon.
type Module struct {
	Handler *httpadapter.Handler
	// Service runs the use cases outside HTTP, such as the due date reminders.
	Service *usecase.Service
}

// NewModule builds the module on the shared database.
// The files of the attachments are kept in filesDir. The notifier receives the in-app notifications
// (assignments, comments and due dates); a nil notifier disables them.
func NewModule(db *sqlx.DB, jwtSecret, filesDir string, notifier port.Notifier) *Module {
	service := usecase.NewService(postgres.NewRepository(db), database.NewTxManager(db), clock.RealClock{}, filestorage.NewDiskStorage(filesDir)).
		WithNotifier(notifier)
	return &Module{Handler: httpadapter.NewHandler(service, jwtSecret), Service: service}
}
