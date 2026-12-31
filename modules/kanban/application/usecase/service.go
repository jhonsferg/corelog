// Package usecase implements the Kanban operations. Every change runs in a transaction that locks its board.
package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/application/port"
	"github.com/jhonsferg/corelog/modules/kanban/domain"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/orgscope"
)

// Service is the application service of the module.
type Service struct {
	repo     port.Repository
	tx       database.TxManager
	clock    clock.Clock
	files    port.Files
	notifier port.Notifier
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
		return fn(ctx)
	})
}
