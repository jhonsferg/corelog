package domain

import (
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/apperror"
)

// Limits of the card details.
const (
	MaxLabelNameLen      = 40
	MaxLabelsPerBoard    = 50
	MaxChecklistTitleLen = 120
	MaxItemLen           = 500
	MaxChecklistsPerCard = 20
	MaxItemsPerList      = 100
	MaxCommentLen        = 2000
	MaxAssigneesPerCard  = 20
)

// DateLayout is the format of due dates.
const DateLayout = "2006-01-02"

// Label is a coloured tag that the cards of a board can carry.
type Label struct {
	ID      uuid.UUID
	BoardID uuid.UUID
	Name    string
	Color   string
}

// ValidColor reports whether the colour is one of the palette.
func ValidColor(color string) bool { return backgrounds[color] }

// Checklist is a titled list of tasks of a card.
type Checklist struct {
	ID     uuid.UUID
	CardID uuid.UUID
	Title  string
	Items  []ChecklistItem
}

// ChecklistItem is one task.
type ChecklistItem struct {
	ID          uuid.UUID
	ChecklistID uuid.UUID
	Text        string
	Done        bool
}

// Comment is a comment on a card. AuthorID is nil when the account no longer exists.
type Comment struct {
	ID         uuid.UUID
	CardID     uuid.UUID
	AuthorID   *uuid.UUID
	AuthorName string
	Body       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// CardDetail is a card with everything that hangs from it.
type CardDetail struct {
	Card        Card
	Checklists  []Checklist
	Comments    []Comment
	Attachments []Attachment
}

// Errors of the card details.
var (
	ErrLabelNotFound     = apperror.WithCode(apperror.KindNotFound, "kanban.label_not_found", "La etiqueta no existe")
	ErrChecklistNotFound = apperror.WithCode(apperror.KindNotFound, "kanban.checklist_not_found", "La lista de tareas no existe")
	ErrItemNotFound      = apperror.WithCode(apperror.KindNotFound, "kanban.item_not_found", "La tarea no existe")
	ErrCommentNotFound   = apperror.WithCode(apperror.KindNotFound, "kanban.comment_not_found", "El comentario no existe")
)
