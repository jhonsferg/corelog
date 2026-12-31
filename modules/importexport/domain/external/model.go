// Package external is the neutral model of data exported by another tool. Every source parser produces it and
// the import job consumes it, so parsers stay independent of CoreLog's own entities.
package external

import "time"

// Source names the tool an export comes from.
type Source string

// The supported sources.
const (
	SourceJira    Source = "jira"
	SourceTrello  Source = "trello"
	SourceLinear  Source = "linear"
	SourceAsana   Source = "asana"
	SourceClickUp Source = "clickup"
)

// StatusCategory groups the statuses of any tool.
type StatusCategory string

// The status categories.
const (
	CategoryTodo       StatusCategory = "todo"
	CategoryInProgress StatusCategory = "in_progress"
	CategoryDone       StatusCategory = "done"
)

// Workspace is everything read from one export.
type Workspace struct {
	Source   Source
	Projects []Project
	// Users are the people referenced by issues and comments, one per Ref.
	Users []User
	// Warnings report what was skipped or could not be read.
	Warnings []string
}

// Project is a project, board or list space of the source tool.
type Project struct {
	// Key is the short key of the source, empty when the tool has none.
	Key         string
	Name        string
	Description string
	// Statuses are listed in workflow order.
	Statuses []Status
	Issues   []Issue
}

// Status is a workflow state or a board column.
type Status struct {
	Name     string
	Category StatusCategory
}

// User is a person of the source tool. Ref is how issues point at the person.
type User struct {
	Ref   string
	Name  string
	Email string
}

// Issue is a ticket, card or task.
type Issue struct {
	// Ref is unique inside the export; ParentRef points at another Ref.
	Ref         string
	ParentRef   string
	Title       string
	Description string
	// Type and Priority keep the names of the source tool.
	Type         string
	Priority     string
	Status       string
	AssigneeRefs []string
	ReporterRef  string
	Labels       []string
	Created      *time.Time
	Updated      *time.Time
	// Due and Start are calendar days at 00:00 UTC.
	Due         *time.Time
	Start       *time.Time
	Comments    []Comment
	Attachments []Attachment
}

// Comment is a comment of an issue.
type Comment struct {
	AuthorRef string
	Body      string
	Created   *time.Time
}

// Attachment is listed only: files are never downloaded from the source.
type Attachment struct {
	Name string
	URL  string
}
