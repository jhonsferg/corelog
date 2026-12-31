package domain

import (
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// EventKind is the type of an event of a sprint's scope history.
type EventKind string

const (
	EventAdded         EventKind = "added"
	EventRemoved       EventKind = "removed"
	EventCompleted     EventKind = "completed"
	EventIncomplete    EventKind = "incomplete"
	EventMovedOut      EventKind = "moved_out"
	EventPointsChanged EventKind = "points_changed"
)

// Status categories of an issue (the workflow ones).
const (
	CategoryTodo       = "todo"
	CategoryInProgress = "in_progress"
	CategoryDone       = "done"
)

// Event is a row of the scope history: what happened to an issue in the sprint and with how many points.
// Key and Summary are filled on read, for the report.
type Event struct {
	ID         int64
	SprintID   uuid.UUID
	IssueID    uuid.UUID
	Kind       EventKind
	Points     *float64
	Category   string
	HappenedAt time.Time
	ActorID    *uuid.UUID
	AfterStart bool
	Key        string
	Summary    string
}

// Member is a live issue of the sprint with its current points and status category.
type Member struct {
	IssueID  uuid.UUID
	Points   *float64
	Category string
}

// Snapshot generates the "added" events of the committed scope when starting the sprint.
func Snapshot(sprintID uuid.UUID, actor *uuid.UUID, at time.Time, members []Member) ([]Event, float64) {
	events := make([]Event, 0, len(members))
	committed := 0.0
	for _, m := range members {
		committed += pointsOf(m.Points)
		events = append(events, Event{
			SprintID: sprintID, IssueID: m.IssueID, Kind: EventAdded, Points: m.Points,
			Category: m.Category, HappenedAt: at, ActorID: actor, AfterStart: false,
		})
	}
	return events, committed
}

// Completion is the result of completing a sprint: events, completed points and issues to move.
type Completion struct {
	Events           []Event
	CompletedPoints  float64
	IncompletePoints float64
	Completed        int
	Incomplete       []uuid.UUID
}

// PlanCompletion classifies the sprint issues by status category: the "done" ones are completed
// and the rest remain incomplete and must move to the destination.
func PlanCompletion(sprintID uuid.UUID, actor *uuid.UUID, at time.Time, members []Member) Completion {
	var c Completion
	for _, m := range members {
		kind := EventIncomplete
		if m.Category == CategoryDone {
			kind = EventCompleted
			c.CompletedPoints += pointsOf(m.Points)
			c.Completed++
		} else {
			c.IncompletePoints += pointsOf(m.Points)
			c.Incomplete = append(c.Incomplete, m.IssueID)
		}
		c.Events = append(c.Events, Event{
			SprintID: sprintID, IssueID: m.IssueID, Kind: kind, Points: m.Points,
			Category: m.Category, HappenedAt: at, ActorID: actor, AfterStart: true,
		})
	}
	return c
}

// MoveEvents generates the scope events when moving an issue between containers. Only active
// sprints have a change history: planned ones have no committed scope yet. fromActive and
// toActive are the source and destination sprint when they are active (nil otherwise); leaving is the
// exit event (removed if it goes to the backlog, moved_out if it goes to another sprint).
func MoveEvents(issueID uuid.UUID, points *float64, category string, actor *uuid.UUID, at time.Time,
	fromActive, toActive *uuid.UUID, leaving EventKind) []Event {
	var events []Event
	if fromActive != nil {
		events = append(events, Event{SprintID: *fromActive, IssueID: issueID, Kind: leaving, Points: points,
			Category: category, HappenedAt: at, ActorID: actor, AfterStart: true})
	}
	if toActive != nil {
		events = append(events, Event{SprintID: *toActive, IssueID: issueID, Kind: EventAdded, Points: points,
			Category: category, HappenedAt: at, ActorID: actor, AfterStart: true})
	}
	return events
}

// DestinationKind is the destination of the unfinished issues when completing a sprint.
type DestinationKind string

const (
	DestinationBacklog DestinationKind = "backlog"
	DestinationSprint  DestinationKind = "sprint"
	DestinationNew     DestinationKind = "new"
)

// Destination is the already interpreted destination: backlog, a planned sprint or a new sprint.
type Destination struct {
	Kind     DestinationKind
	SprintID uuid.UUID
}

// ParseDestination interprets "backlog", "new" or "sprint:<uuid>". Empty equals backlog.
func ParseDestination(raw string) (Destination, error) {
	raw = strings.TrimSpace(raw)
	switch {
	case raw == "" || raw == string(DestinationBacklog):
		return Destination{Kind: DestinationBacklog}, nil
	case raw == string(DestinationNew):
		return Destination{Kind: DestinationNew}, nil
	case strings.HasPrefix(raw, "sprint:"):
		id, err := uuid.Parse(strings.TrimPrefix(raw, "sprint:"))
		if err != nil || id == uuid.Nil {
			return Destination{}, ErrInvalidCloseOption
		}
		return Destination{Kind: DestinationSprint, SprintID: id}, nil
	}
	return Destination{}, ErrInvalidCloseOption
}

// NextSprintName proposes the name of the next sprint: it increments the trailing number ("Sprint 12" becomes
// "Sprint 13") or appends " 2" if the name does not end in a number.
func NextSprintName(name string) string {
	name = strings.TrimSpace(name)
	end := len(name)
	start := end
	for start > 0 && name[start-1] >= '0' && name[start-1] <= '9' {
		start--
	}
	next := name + " 2"
	if start < end {
		if n, err := strconv.Atoi(name[start:end]); err == nil {
			next = name[:start] + strconv.Itoa(n+1)
		}
	}
	if runes := []rune(next); len(runes) > 80 {
		next = string(runes[:80])
	}
	return next
}

func pointsOf(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}
