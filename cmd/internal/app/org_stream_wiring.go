package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	authusecase "github.com/jhonsferg/corelog/modules/authorization/application/usecase"
	kanbanusecase "github.com/jhonsferg/corelog/modules/kanban/application/usecase"
	organizationhttp "github.com/jhonsferg/corelog/modules/organization/adapter/in/http"
	organizationport "github.com/jhonsferg/corelog/modules/organization/application/port"
	orgdomain "github.com/jhonsferg/corelog/modules/organization/domain"
	userpostgres "github.com/jhonsferg/corelog/modules/user/adapter/out/postgres"
	"github.com/jhonsferg/corelog/platform/events"
	"github.com/jhonsferg/corelog/platform/orgstream"
)

// orgStreamAccess answers the questions of the organization stream from the modules that own them. Every answer
// fails closed: an error from a module is returned, never read as permission.
type orgStreamAccess struct {
	orgs   organizationport.Service
	browse mentionBrowser
	boards *kanbanusecase.Service
}

var _ orgstream.Access = orgStreamAccess{}

// IsMember reports whether the user belongs to the organization. A missing organization and a non-member both
// answer false, so the stream answers them the same way.
func (a orgStreamAccess) IsMember(ctx context.Context, userID, orgID uuid.UUID) (bool, error) {
	_, err := a.orgs.RequireRole(ctx, userID, orgID, orgdomain.RoleGuest)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, orgdomain.ErrNotFound), errors.Is(err, orgdomain.ErrForbidden):
		return false, nil
	default:
		return false, err
	}
}

// CanBrowseProject asks the project permission "browse_project", the same one the mention consumer uses.
func (a orgStreamAccess) CanBrowseProject(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
	return a.browse.CanBrowse(ctx, userID, projectID)
}

// CanViewBoard asks the kanban board visibility, which includes the grants of the board.
func (a orgStreamAccess) CanViewBoard(ctx context.Context, userID, boardID uuid.UUID) (bool, error) {
	return a.boards.CanView(ctx, userID, boardID)
}

// wireOrgStream mounts GET /organizations/{org}/stream on the hub of the live stream. It runs after wireStream, which
// creates the hub and the bus.
func wireOrgStream(db *sqlx.DB, log *slog.Logger, orgs organizationport.Service, authorizer *authusecase.Authorizer, boards *kanbanusecase.Service, handler *organizationhttp.Handler) {
	rt := currentStream.Load()
	if rt == nil {
		log.Error("organization stream not wired: the live stream is missing")
		return
	}
	access := orgStreamAccess{
		orgs:   orgs,
		browse: mentionBrowser{perms: issuePermissionChecker{authorizer: authorizer}},
		boards: boards,
	}
	handler.WithStream(orgstream.NewHandler(rt.hub, access, orgstream.Options{
		Validate: userpostgres.NewSessionRepository(db).Validate,
		Logger:   log,
	}))
}

// seedOrgChangeCursor starts the cursor of the change consumer at the newest outbox event when the consumer has
// never run. Without it the first run would replay the whole history as live changes. An existing cursor is kept.
func seedOrgChangeCursor(ctx context.Context, sessionDB *sqlx.DB) error {
	_, err := sessionDB.ExecContext(ctx,
		`INSERT INTO event_cursors (consumer, last_event_id)
		 SELECT $1::text, COALESCE(MAX(id), 0) FROM domain_events
		 ON CONFLICT (consumer) DO NOTHING`, orgstream.ConsumerName)
	return err
}

// startOrgChangeDispatcher reads the outbox events of the organizations and publishes the allowed ones to the
// live streams of every instance, until ctx is done. The dispatcher keeps its cursor, so a restart resumes where it
// stopped; only one process dispatches at a time.
func startOrgChangeDispatcher(ctx context.Context, sessionDB *sqlx.DB, log *slog.Logger) error {
	rt := currentStream.Load()
	if rt == nil {
		return errors.New("the live stream is not wired")
	}
	if err := seedOrgChangeCursor(ctx, sessionDB); err != nil {
		return err
	}
	dispatcher, err := events.NewDispatcher(sessionDB, []events.Consumer{orgstream.NewConsumer(rt.bus)}, events.Options{Logger: log})
	if err != nil {
		return err
	}
	return dispatcher.Run(ctx, time.Second)
}
