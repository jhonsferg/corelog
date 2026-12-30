package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/sprint/domain"
)

// Project authorizer actions used by the sprint module (names of the permission matrix).
const (
	ActionViewProject   = "view_project"
	ActionManageSprints = "manage_sprint"
	ActionMoveCards     = "move_cards"
)

// Authorizer decides whether an actor can run an action on a project. The root implements it.
type Authorizer interface {
	Authorize(ctx context.Context, action string, actorID uuid.UUID, globalRole string, projectID uuid.UUID) error
}

// IssueState is the state of a live issue of the project, locked for the current transaction.
type IssueState struct {
	ID       uuid.UUID
	SprintID *uuid.UUID
	Points   *float64
	Category string
}

// Repository persists sprints, their scope history and the assignment of issues (issues.sprint_id).
// All methods join the context transaction if there is one.
type Repository interface {
	Save(ctx context.Context, sprint *domain.Sprint) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Sprint, error)
	// FindByIDForUpdate locks the sprint row until the end of the transaction.
	FindByIDForUpdate(ctx context.Context, id uuid.UUID) (*domain.Sprint, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.Sprint, error)
	Update(ctx context.Context, sprint *domain.Sprint) error
	Delete(ctx context.Context, id uuid.UUID) error
	HasActive(ctx context.Context, projectID, exceptID uuid.UUID) (bool, error)

	// SetIssueSprint assigns the project issue to the sprint, or removes it if nil.
	SetIssueSprint(ctx context.Context, projectID, issueID uuid.UUID, sprintID *uuid.UUID) error
	RemoveIssueFromSprint(ctx context.Context, projectID, sprintID, issueID uuid.UUID) error
	// IssueProjects returns the project of each live issue given.
	IssueProjects(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]uuid.UUID, error)
	// LockIssues loads and locks the given live issues of the project.
	LockIssues(ctx context.Context, projectID uuid.UUID, ids []uuid.UUID) ([]IssueState, error)
	// LockMembers loads and locks the live issues of the sprint.
	LockMembers(ctx context.Context, sprintID uuid.UUID) ([]domain.Member, error)
	// PlaceIssues sets sprint and rank of each issue.
	PlaceIssues(ctx context.Context, projectID uuid.UUID, sprintID *uuid.UUID, ranks map[uuid.UUID]string) error
	// MoveIssues changes the sprint of the issues without touching their rank.
	MoveIssues(ctx context.Context, ids []uuid.UUID, sprintID *uuid.UUID) error
	// SectionRanks lists, by rank, the issues of a section (sprint or backlog) of the project, without the excluded ones.
	SectionRanks(ctx context.Context, projectID uuid.UUID, sprintID *uuid.UUID, exclude []uuid.UUID) ([]domain.RankedID, error)

	AddEvents(ctx context.Context, events []domain.Event) error
	Events(ctx context.Context, sprintID uuid.UUID) ([]domain.Event, error)
	// LiveCategories gives the current category of the given live (not deleted) issues.
	LiveCategories(ctx context.Context, issueIDs []uuid.UUID) (map[uuid.UUID]string, error)
	DoneTimelines(ctx context.Context, issueIDs []uuid.UUID) (map[uuid.UUID]domain.DoneTimeline, error)

	ListIssues(ctx context.Context, sprintID uuid.UUID) ([]IssueRef, error)
	Velocity(ctx context.Context, projectID uuid.UUID, limit int) ([]VelocityPoint, error)
	Backlog(ctx context.Context, projectID uuid.UUID, filter BacklogFilter) (*BacklogData, error)
}

// IssueRef is the view of an issue within a sprint, with what the burndown needs.
type IssueRef struct {
	ID          uuid.UUID
	Title       string
	Status      string
	Priority    string
	StoryPoints *float64
	ClosedAt    *time.Time
}

// VelocityPoint is the completed points of a closed sprint.
type VelocityPoint struct {
	SprintID uuid.UUID
	Name     string
	Points   float64
}

// BacklogFilter are the filters of the backlog read. Version is accepted but does not filter yet.
type BacklogFilter struct {
	EpicID  *uuid.UUID
	Version string
	Query   string
}

// BacklogLabel is a label of a backlog issue.
type BacklogLabel struct {
	ID    uuid.UUID
	Name  string
	Color string
}

// BacklogIssue is a row of the backlog.
type BacklogIssue struct {
	ID                      uuid.UUID
	Key                     string
	Summary                 string
	IssueType               string
	IssueTypeName           string
	IssueTypeIcon           string
	IssueTypeColor          string
	Status                  string
	StatusName              string
	StatusCategory          string
	Priority                string
	PriorityName            string
	PriorityIcon            string
	PriorityColor           string
	AssigneeID              *uuid.UUID
	AssigneeName            string
	StoryPoints             *float64
	OriginalEstimateSeconds *int64
	Rank                    string
	EpicID                  *uuid.UUID
	EpicKey                 string
	EpicSummary             string
	Flagged                 bool
	SprintID                *uuid.UUID
	Labels                  []BacklogLabel
}

// BacklogEpic summarizes an epic with the progress of its child issues.
type BacklogEpic struct {
	ID         uuid.UUID
	Key        string
	Summary    string
	Status     string
	Total      int
	Done       int
	Points     float64
	DonePoints float64
}

// BacklogData is what the repository reads: open sprints, issues ordered by rank and epics.
type BacklogData struct {
	Sprints   []*domain.Sprint
	Issues    []BacklogIssue
	Epics     []BacklogEpic
	Truncated bool
}
