package port

import (
	"context"
	"io"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/issue/domain"
)

type Repository interface {
	Save(ctx context.Context, t *domain.Issue) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Issue, error)
	FindAll(ctx context.Context, filter ListFilter) ([]*domain.Issue, error)
	Count(ctx context.Context, filter ListFilter) (int, error)
	Update(ctx context.Context, t *domain.Issue) error
	// FindKeyCandidates returns the issues numbered number in live projects with the given key that the user can
	// reach (organization member, project member or team grant; allOrgs skips that test for platform admins).
	// orgID, when not uuid.Nil, restricts the search to one organization. Visibility is applied by the caller.
	FindKeyCandidates(ctx context.Context, projectKey string, number int, orgID, userID uuid.UUID, allOrgs bool) ([]*domain.Issue, error)
}

type UserDirectory interface {
	// SharesTeam says whether the two users belong to at least one common team.
	SharesTeam(ctx context.Context, userA, userB uuid.UUID) (bool, error)
	NamesOf(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error)
}

type CollaborationRepository interface {
	// SaveComment stores a public comment written by a workflow transition, with its activity in the same transaction.
	SaveComment(ctx context.Context, comment *domain.Comment) error
	SaveActivity(ctx context.Context, activity *domain.Activity) error
	FindActivities(ctx context.Context, issueID uuid.UUID) ([]*domain.Activity, error)
}

// ActionManageWorkflow is the authorizer action to edit the workflow of a project.
const ActionManageWorkflow = "manage_workflow"

// ActionMoveCards is the authorizer action to move issues (columns and backlog).
const ActionMoveCards = "move_cards"

type IssueWatcherRepository interface {
	State(context.Context, uuid.UUID, uuid.UUID) (WatcherState, error)
	Add(context.Context, uuid.UUID, uuid.UUID) error
	Remove(context.Context, uuid.UUID, uuid.UUID) error
}

type AssigneeWatcherRepository interface {
	UpdateAndWatchAssignee(context.Context, *domain.Issue, uuid.UUID) error
}

// AssigneeClaimRepository assigns an issue in one conditional write, so two concurrent claims cannot both win.
type AssigneeClaimRepository interface {
	// ClaimIssue sets userID as assignee only if the issue has none. It reports false, without writing, when
	// the issue already has an assignee or does not exist. It uses the ctx transaction if there is one.
	ClaimIssue(ctx context.Context, issueID, userID uuid.UUID) (bool, error)
}

type SavedFilterRepository interface {
	SaveSavedFilter(context.Context, *domain.SavedFilter) error
	ListSavedFilters(context.Context, uuid.UUID) ([]*domain.SavedFilter, error)
	DeleteSavedFilter(context.Context, uuid.UUID, uuid.UUID) error
}

type WatcherState struct {
	IsWatching bool
	Count      int
}

type AttachmentRepository interface {
	SaveAttachment(context.Context, *domain.Attachment) error
	FindAttachment(context.Context, uuid.UUID, uuid.UUID) (*domain.Attachment, error)
	ListAttachments(context.Context, uuid.UUID) ([]*domain.Attachment, error)
	DeleteAttachment(context.Context, uuid.UUID, uuid.UUID) error
}

type FileStorage interface {
	Save(context.Context, string, io.Reader) (int64, error)
	Open(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}

// ProjectAuthorizer decides whether an actor can run an action on a project. Actions
// use the names of the permission matrix (view_project, create_issue, edit_issue, comment).
type ProjectAuthorizer interface {
	Authorize(ctx context.Context, action string, actorID uuid.UUID, globalRole string, projectID uuid.UUID) error
}

type ProjectRoleResolver interface {
	FindRole(ctx context.Context, projectID, userID uuid.UUID) (*string, error)
	ListProjectIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
}

// BacklogRepository orders the issues of a project by rank and stores the new order.
type BacklogRepository interface {
	ListBacklog(ctx context.Context, projectID uuid.UUID) ([]*domain.Issue, error)
	SaveRanks(ctx context.Context, projectID uuid.UUID, ranks map[uuid.UUID]string) error
}

// Notifier tells a person about an issue module event. The notification module implements it.
type Notifier interface {
	Notify(ctx context.Context, userID uuid.UUID, kind, message, link string) error
}
