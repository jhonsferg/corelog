package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/jhonsferg/corelog/internal/board/domain"
)

type Repository interface {
	FindDefaultByProject(ctx context.Context, projectID uuid.UUID) (*domain.Board, error)
	UpdateWIPLimit(ctx context.Context, columnID uuid.UUID, limit *int) error
}

// ActionManageBoard is the authorizer action to manage boards and columns.
const ActionManageBoard = "manage_board"

// ActionMoveCards is the authorizer action to move cards between columns.
const ActionMoveCards = "move_cards"

// Authorizer decides whether an actor can run an action on a project (permission matrix).
type Authorizer interface {
	Authorize(ctx context.Context, action string, actorID uuid.UUID, globalRole string, projectID uuid.UUID) error
}

// IssueMover moves a project issue to a column: the issue module resolves the transition that leads to the column statuses. The issue module implements it
// through an adapter in the composition root, so the board does not import issue types.
type IssueMover interface {
	MoveIssue(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, issueID, columnID uuid.UUID) error
}
