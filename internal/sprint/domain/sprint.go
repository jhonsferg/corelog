package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/platform/apperror"
)

// Status is the state of a sprint: planned, active or closed.
type Status string

const (
	StatusPlanned Status = "planned"
	StatusActive  Status = "active"
	StatusClosed  Status = "closed"
)

// defaultSprintDays is the duration assumed when starting a sprint without end date.
const defaultSprintDays = 14

var (
	ErrInvalidSprint       = apperror.WithCode(apperror.KindValidation, "sprint.invalid", "The sprint is not valid: the name is required (80 characters at most) and the goal allows up to 500")
	ErrInvalidSprintDates  = apperror.WithCode(apperror.KindValidation, "sprint.invalid_dates", "The sprint end date cannot be before the start date")
	ErrSprintWithoutDates  = apperror.WithCode(apperror.KindValidation, "sprint.dates_required", "The sprint needs a start and an end date")
	ErrSprintEmpty         = apperror.WithCode(apperror.KindValidation, "sprint.empty", "The sprint has no issues; add some or force the start")
	ErrSprintNotFound      = apperror.WithCode(apperror.KindNotFound, "sprint.not_found", "Sprint no encontrado")
	ErrIssueNotInProject   = apperror.WithCode(apperror.KindNotFound, "sprint.issue_not_in_project", "Issue not found in this project")
	ErrSprintNotPlanned    = apperror.WithCode(apperror.KindConflict, "sprint.not_started", "Only a planned sprint can be started")
	ErrSprintNotDeletable  = apperror.WithCode(apperror.KindConflict, "sprint.not_planned", "Only a planned sprint can be deleted")
	ErrSprintNotActive     = apperror.WithCode(apperror.KindConflict, "sprint.not_active", "Only an active sprint can be completed")
	ErrActiveSprintExists  = apperror.WithCode(apperror.KindConflict, "sprint.already_active", "There is already another active sprint in this project")
	ErrSprintClosed        = apperror.WithCode(apperror.KindConflict, "sprint.closed", "A closed sprint accepts no more changes")
	ErrInvalidCloseOption  = apperror.WithCode(apperror.KindValidation, "sprint.invalid_close_option", "Closing option not valid: use backlog, new or sprint:<id>")
	ErrInvalidTargetSprint = apperror.WithCode(apperror.KindValidation, "sprint.invalid_target", "The target sprint must be planned and belong to the same project")
)

// Sprint is a work iteration of a project. It is born planned, gets started (freezing the committed
// scope) and is completed only once.
type Sprint struct {
	ID              uuid.UUID
	ProjectID       uuid.UUID
	BoardID         *uuid.UUID
	Name            string
	Goal            string
	Status          Status
	StartDate       *time.Time
	EndDate         *time.Time
	StartedAt       *time.Time
	CompletedAt     *time.Time
	ClosedAt        *time.Time
	CommittedPoints *float64
	CompletedPoints *float64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewSprint validates the data of a new sprint. It is born planned; the database assigns the id.
func NewSprint(now time.Time, projectID uuid.UUID, name, goal string, start, end *time.Time) (*Sprint, error) {
	name, goal, err := validateText(name, goal)
	if err != nil {
		return nil, err
	}
	if projectID == uuid.Nil {
		return nil, ErrInvalidSprint
	}
	if err := validateDates(start, end); err != nil {
		return nil, err
	}
	return &Sprint{
		ProjectID: projectID, Name: name, Goal: goal, Status: StatusPlanned,
		StartDate: start, EndDate: end, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Patch is the optional changes of a sprint. A pointer to zero (time.Time{}) in the dates clears them.
type Patch struct {
	Name      *string
	Goal      *string
	StartDate *time.Time
	EndDate   *time.Time
}

// Edit applies the changes. A closed sprint is not edited; an active one cannot lose its dates.
func (s *Sprint) Edit(now time.Time, p Patch) error {
	if s.Status == StatusClosed {
		return ErrSprintClosed
	}
	name, goal := s.Name, s.Goal
	if p.Name != nil {
		name = *p.Name
	}
	if p.Goal != nil {
		goal = *p.Goal
	}
	name, goal, err := validateText(name, goal)
	if err != nil {
		return err
	}
	start, end := s.StartDate, s.EndDate
	if p.StartDate != nil {
		start = zeroToNil(p.StartDate)
	}
	if p.EndDate != nil {
		end = zeroToNil(p.EndDate)
	}
	if err := validateDates(start, end); err != nil {
		return err
	}
	if s.Status == StatusActive && (start == nil || end == nil) {
		return ErrSprintWithoutDates
	}
	s.Name, s.Goal, s.StartDate, s.EndDate, s.UpdatedAt = name, goal, start, end, now
	return nil
}

// StartParams is the data confirmed when starting the sprint; nil ones keep what was planned.
type StartParams struct {
	Name      *string
	Goal      *string
	StartDate *time.Time
	EndDate   *time.Time
}

// Start activates a planned sprint with its final data. Without dates, it starts today and lasts two weeks.
func (s *Sprint) Start(now time.Time, p StartParams) error {
	if s.Status != StatusPlanned {
		return ErrSprintNotPlanned
	}
	patch := Patch(p)
	// Edit rejects closed sprints only, so it works on the planned sprint before the status changes.
	if err := s.Edit(now, patch); err != nil {
		return err
	}
	if s.StartDate == nil {
		today := dateOf(now)
		s.StartDate = &today
	}
	if s.EndDate == nil {
		end := s.StartDate.AddDate(0, 0, defaultSprintDays)
		s.EndDate = &end
	}
	if err := validateDates(s.StartDate, s.EndDate); err != nil {
		return err
	}
	s.Status = StatusActive
	s.StartedAt = &now
	return nil
}

// Complete closes an active sprint and fixes its completed points.
func (s *Sprint) Complete(now time.Time, completedPoints float64) error {
	if s.Status != StatusActive {
		return ErrSprintNotActive
	}
	s.Status = StatusClosed
	s.CompletedAt = &now
	s.ClosedAt = &now
	s.CompletedPoints = &completedPoints
	s.UpdatedAt = now
	return nil
}

// CheckDeletable says whether the sprint can be deleted: only planned ones.
func (s *Sprint) CheckDeletable() error {
	if s.Status != StatusPlanned {
		return ErrSprintNotDeletable
	}
	return nil
}

func validateText(name, goal string) (string, string, error) {
	name = strings.TrimSpace(name)
	goal = strings.TrimSpace(goal)
	if name == "" || utf8.RuneCountInString(name) > 80 || utf8.RuneCountInString(goal) > 500 {
		return "", "", ErrInvalidSprint
	}
	return name, goal, nil
}

func validateDates(start, end *time.Time) error {
	if start != nil && end != nil && end.Before(*start) {
		return ErrInvalidSprintDates
	}
	return nil
}

func zeroToNil(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	return t
}

// dateOf truncates an instant to its UTC date.
func dateOf(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
