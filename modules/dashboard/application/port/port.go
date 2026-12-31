package port

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// SprintRef is an active sprint of one of the user's projects.
type SprintRef struct {
	ID         uuid.UUID
	Name       string
	ProjectKey string
	EndDate    *time.Time
}

// IssueRef is an open issue assigned to the user.
type IssueRef struct {
	ID         uuid.UUID
	Title      string
	Status     string
	Priority   string
	ProjectKey string
	DueDate    *time.Time
}

// Summary is the personal summary: assigned work, delays, projects and active sprints.
type Summary struct {
	AssignedOpen     int
	AssignedByStatus map[string]int
	Overdue          int
	ProjectCount     int
	ActiveSprints    []SprintRef
	RecentIssues     []IssueRef
}

// Reader reads the user summary. It only sees data of the user and their projects.
type Reader interface {
	Summary(ctx context.Context, userID uuid.UUID, now time.Time) (Summary, error)
}

// Service is the personal dashboard use case.
type Service interface {
	Me(ctx context.Context, userID uuid.UUID) (Summary, error)
}
