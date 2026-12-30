package port

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/authorization/domain"
)

// Action is a sensitive operation on a project or its issues.
type Action string

const (
	ActionViewProject    Action = "view_project"
	ActionEditProject    Action = "edit_project"
	ActionDeleteProject  Action = "delete_project"
	ActionManageMembers  Action = "manage_members"
	ActionCreateIssue    Action = "create_issue"
	ActionEditIssue      Action = "edit_issue"
	ActionComment        Action = "comment"
	ActionWatchIssue     Action = "watch_issue"
	ActionMoveCards      Action = "move_cards"
	ActionManageBoard    Action = "manage_board"
	ActionManageWorkflow Action = "manage_workflow"
	ActionManageSprints  Action = "manage_sprint"
	ActionArchiveProject Action = "archive_project"
	ActionRestoreProject Action = "restore_project"
)

// Actions lists all the actions of the permission matrix.
var Actions = []Action{
	ActionViewProject,
	ActionEditProject,
	ActionDeleteProject,
	ActionManageMembers,
	ActionCreateIssue,
	ActionEditIssue,
	ActionComment,
	ActionWatchIssue,
	ActionMoveCards,
	ActionManageBoard,
	ActionManageWorkflow,
	ActionManageSprints,
	ActionArchiveProject,
	ActionRestoreProject,
}

// RoleLookup is the output port that returns the explicit project role of a user.
// It returns nil if the user is not a member of the project. It is kept for adapters that
// only know project membership; the use case prefers AccessLookup when it exists.
type RoleLookup interface {
	FindRole(ctx context.Context, projectID, userID uuid.UUID) (*domain.ProjectRole, error)
}

// AccessLookup returns the effective context of the user on a project: project membership,
// role in the owning organization (deleted organization = no role) and project visibility.
// A missing project returns an empty Access without error.
type AccessLookup interface {
	FindAccess(ctx context.Context, projectID, userID uuid.UUID) (domain.Access, error)
}

// SchemeRepository stores the permission schemes edited per project. A project without rows
// uses the default scheme: Load returns nil in that case.
type SchemeRepository interface {
	Load(ctx context.Context, projectID uuid.UUID) (*domain.Scheme, error)
	Replace(ctx context.Context, projectID uuid.UUID, scheme domain.Scheme) error
	Reset(ctx context.Context, projectID uuid.UUID) error
}
