package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/sprint/domain"
)

// Legacy closing options (unfinished field) that are still accepted.
const (
	UnfinishedToBacklog = "backlog"
	UnfinishedToSprint  = "sprint"
)

// CompleteInput says where the unfinished issues go: Destination is "backlog", "new" or
// "sprint:<id>". The Unfinished and TargetSprintID fields are the old form and are translated to Destination.
type CompleteInput struct {
	Destination    string
	Unfinished     string
	TargetSprintID *uuid.UUID
	NewSprintName  string
}

// CloseInput is kept as an alias of the completion input.
type CloseInput = CompleteInput

// StartInput is the data confirmed on start. Force allows starting a sprint without issues.
type StartInput struct {
	Name      *string
	Goal      *string
	StartDate *time.Time
	EndDate   *time.Time
	Force     bool
}

// BurndownPoint is one day of the burndown: actual remaining work against the ideal line.
type BurndownPoint struct {
	Date      time.Time
	Ideal     float64
	Remaining float64
}

// CompleteResult is the closed sprint and what happened to its issues.
type CompleteResult struct {
	Sprint          *domain.Sprint
	NextSprint      *domain.Sprint
	CompletedIssues int
	MovedIssues     int
	CompletedPoints float64
	CommittedPoints float64
}

// SprintReport is the report of a sprint plus the recent velocity of the project.
type SprintReport struct {
	*domain.Report
	Velocity []VelocityPoint
}

// RankInput moves a set of issues to a section. A nil TargetSprintID means backlog.
type RankInput struct {
	ProjectID      *uuid.UUID
	IssueIDs       []uuid.UUID
	TargetSprintID *uuid.UUID
	BeforeIssueID  *uuid.UUID
	AfterIssueID   *uuid.UUID
}

// BacklogSection is a backlog container: active sprint, planned sprint or the backlog without sprint.
type BacklogSection struct {
	Kind   string // active, planned, backlog
	Sprint *domain.Sprint
	Issues []BacklogIssue
	Totals SectionTotals
}

// CategoryTotals accumulates issues, points and estimate of a status category.
type CategoryTotals struct {
	Issues          int
	Points          float64
	EstimateSeconds int64
}

// SectionTotals are the totals of a section, broken down by status category.
type SectionTotals struct {
	CategoryTotals
	ByCategory map[string]CategoryTotals
}

// Backlog is the response of reading a project's backlog.
type Backlog struct {
	ProjectID       uuid.UUID
	Sections        []BacklogSection
	Epics           []BacklogEpic
	CanManageSprint bool
	CanMoveCards    bool
	Truncated       bool
}

// Service is the sprint and backlog use case. Permissions are decided here with the authorizer.
type Service interface {
	Create(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, name, goal string, start, end *time.Time) (*domain.Sprint, error)
	List(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID) ([]*domain.Sprint, error)
	Get(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) (*domain.Sprint, error)
	Update(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID, patch domain.Patch) (*domain.Sprint, error)
	Delete(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) error
	Start(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID, input StartInput) (*domain.Sprint, error)
	Complete(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID, input CompleteInput) (*CompleteResult, error)
	Report(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) (*SprintReport, error)
	// ResolveSprintProject returns the project of a sprint, for routes that do not carry project_id.
	ResolveSprintProject(ctx context.Context, sprintID uuid.UUID) (uuid.UUID, error)
	ListIssues(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) ([]IssueRef, error)
	AssignIssue(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID, issueID uuid.UUID) error
	RemoveIssue(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID, issueID uuid.UUID) error
	Burndown(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) ([]BurndownPoint, error)
	Velocity(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, limit int) ([]VelocityPoint, error)

	Backlog(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, filter BacklogFilter) (*Backlog, error)
	// Rank moves issues to a section and returns the affected project.
	Rank(ctx context.Context, actorID uuid.UUID, globalRole string, input RankInput) (uuid.UUID, error)
}
