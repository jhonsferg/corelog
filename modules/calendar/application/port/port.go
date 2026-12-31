package port

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Project authorizer actions used by the calendar.
const ActionViewProject = "view_project"

// Authorizer decides whether an actor can view a project. The composition root implements it.
type Authorizer interface {
	Authorize(ctx context.Context, action string, actorID uuid.UUID, globalRole string, projectID uuid.UUID) error
}

// Event is a milestone of the project calendar: sprint start or end, or issue due date.
type Event struct {
	Kind     string
	Date     time.Time
	Title    string
	SourceID uuid.UUID
	Link     string
	// ProjectID and ProjectKey are filled by the multi-project reader.
	ProjectID  uuid.UUID
	ProjectKey string
}

// Repository reads the project events within a date range (both ends inclusive).
type Repository interface {
	Events(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]Event, error)
}

// Service is the calendar use case.
type Service interface {
	Events(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, from, to time.Time) ([]Event, error)
}
