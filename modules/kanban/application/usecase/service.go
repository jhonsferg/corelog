// Package usecase implements the Kanban operations. Every change runs in a transaction that locks its board.
package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/application/port"
	"github.com/jhonsferg/corelog/modules/kanban/domain"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/events"
	"github.com/jhonsferg/corelog/platform/orgscope"
)

// BoardChangedEvent is the domain event published after every change of a board. Its payload names the board,
// so the live stream can tell the members who see the board to reload it.
const BoardChangedEvent = "kanban.board_changed"

// Service is the application service of the module.
type Service struct {
	repo     port.Repository
	tx       database.TxManager
	clock    clock.Clock
	files    port.Files
	notifier port.Notifier
	events   events.Publisher
}

// NewService builds the service.
func NewService(repo port.Repository, tx database.TxManager, clk clock.Clock, files port.Files) *Service {
	return &Service{repo: repo, tx: tx, clock: clk, files: files}
}

// WithNotifier sets where the in-app notifications go. Without one, nothing is notified.
func (s *Service) WithNotifier(notifier port.Notifier) *Service {
	s.notifier = notifier
	return s
}

// WithEvents sets where the change events of the boards go. Each change publishes its event in the transaction
// of the change. Without a publisher, no event is published.
func (s *Service) WithEvents(publisher events.Publisher) *Service {
	s.events = publisher
	return s
}

// CanView reports whether the user may see the board: a member with any role, or someone the board is shared with.
// A missing board or one the user cannot see answers false; any other failure is returned.
func (s *Service) CanView(ctx context.Context, userID, boardID uuid.UUID) (bool, error) {
	_, _, err := s.access(ctx, userID, boardID, domain.RoleViewer, false)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, domain.ErrBoardNotFound), errors.Is(err, domain.ErrForbidden):
		return false, nil
	default:
		return false, err
	}
}

// publishChanged records the change of the board in the outbox. It runs inside the transaction of the change.
func (s *Service) publishChanged(ctx context.Context, board domain.Board, actorID uuid.UUID) error {
	if s.events == nil {
		return nil
	}
	orgID, boardID, actor := board.OrganizationID, board.ID, actorID
	return s.events.Publish(ctx, events.Event{
		OrgID:      &orgID,
		EntityID:   &boardID,
		ActorID:    &actor,
		Type:       BoardChangedEvent,
		EntityType: "board",
		Payload:    map[string]any{"board_id": boardID.String()},
		CreatedAt:  s.clock.Now(),
	})
}

// access loads the board and the role of the user on it, and requires at least the given role. A board of
// another organization than the active one, or one the user cannot see, is reported as not found.
func (s *Service) access(ctx context.Context, userID, boardID uuid.UUID, need domain.Role, lock bool) (domain.Board, domain.Role, error) {
	board, err := s.repo.Board(ctx, boardID, lock)
	if err != nil {
		return domain.Board{}, domain.RoleNone, err
	}
	if active, ok := orgscope.From(ctx); ok && active != board.OrganizationID {
		return domain.Board{}, domain.RoleNone, domain.ErrBoardNotFound
	}
	orgRole, err := s.repo.OrgRole(ctx, board.OrganizationID, userID)
	if err != nil {
		return domain.Board{}, domain.RoleNone, err
	}
	grant, err := s.repo.Grant(ctx, boardID, userID)
	if err != nil {
		return domain.Board{}, domain.RoleNone, err
	}
	teamGrant, err := s.repo.TeamGrant(ctx, boardID, userID)
	if err != nil {
		return domain.Board{}, domain.RoleNone, err
	}
	role := domain.EffectiveRole(board.Visibility, orgRole, max(grant, teamGrant))
	switch {
	case role == domain.RoleNone:
		return domain.Board{}, role, domain.ErrBoardNotFound
	case role < need:
		return domain.Board{}, role, domain.ErrForbidden
	}
	return board, role, nil
}

// write runs fn in a transaction with the board locked, for an editor. Archived boards cannot change their content.
func (s *Service) write(ctx context.Context, userID, boardID uuid.UUID, fn func(ctx context.Context) error) error {
	return s.writeAt(ctx, userID, boardID, domain.RoleEditor, fn)
}

// writeAt is write for a user who needs at least the given role, such as a commenter for comments.
func (s *Service) writeAt(ctx context.Context, userID, boardID uuid.UUID, need domain.Role, fn func(ctx context.Context) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		board, _, err := s.access(ctx, userID, boardID, need, true)
		if err != nil {
			return err
		}
		if board.ArchivedAt != nil {
			return domain.ErrArchived
		}
		if err := fn(ctx); err != nil {
			return err
		}
		return s.publishChanged(ctx, board, userID)
	})
}
