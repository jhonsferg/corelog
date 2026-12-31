package port

import (
	"context"
	"io"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

// Details stores what hangs from boards and cards. Missing rows are reported with the domain errors.
type Details interface {
	Labels(ctx context.Context, boardID uuid.UUID) ([]domain.Label, error)
	Label(ctx context.Context, id uuid.UUID) (domain.Label, error)
	InsertLabel(ctx context.Context, label domain.Label) error
	UpdateLabel(ctx context.Context, label domain.Label) error
	DeleteLabel(ctx context.Context, id uuid.UUID) error

	SetCardLabels(ctx context.Context, cardID uuid.UUID, labelIDs []uuid.UUID) error
	SetCardAssignees(ctx context.Context, cardID uuid.UUID, userIDs []uuid.UUID) error
	SetCardDue(ctx context.Context, cardID uuid.UUID, due *string, done bool) error

	Checklists(ctx context.Context, cardID uuid.UUID) ([]domain.Checklist, error)
	Checklist(ctx context.Context, id uuid.UUID) (domain.Checklist, error)
	InsertChecklist(ctx context.Context, checklist domain.Checklist) error
	DeleteChecklist(ctx context.Context, id uuid.UUID) error
	Item(ctx context.Context, id uuid.UUID) (domain.ChecklistItem, error)
	InsertItem(ctx context.Context, item domain.ChecklistItem) error
	UpdateItem(ctx context.Context, item domain.ChecklistItem) error
	DeleteItem(ctx context.Context, id uuid.UUID) error

	Comments(ctx context.Context, cardID uuid.UUID) ([]domain.Comment, error)
	Comment(ctx context.Context, id uuid.UUID) (domain.Comment, error)
	InsertComment(ctx context.Context, comment domain.Comment) error
	UpdateComment(ctx context.Context, comment domain.Comment) error
	DeleteComment(ctx context.Context, id uuid.UUID) error
}

// Files stores the bytes of the attachments.
type Files interface {
	Save(ctx context.Context, key string, r io.Reader) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// History stores attachments and the activity of the boards.
type History interface {
	Attachments(ctx context.Context, cardID uuid.UUID) ([]domain.Attachment, error)
	Attachment(ctx context.Context, id uuid.UUID) (domain.Attachment, error)
	InsertAttachment(ctx context.Context, attachment domain.Attachment) error
	DeleteAttachment(ctx context.Context, id uuid.UUID) error
	// StorageKeys returns the keys of the files of a board, or of one card when cardID is not nil.
	StorageKeys(ctx context.Context, boardID uuid.UUID, cardID *uuid.UUID) ([]string, error)

	Record(ctx context.Context, activity domain.Activity) error
	// Activity returns the latest entries of a board, newest first, only of one card when cardID is not nil.
	Activity(ctx context.Context, boardID uuid.UUID, cardID *uuid.UUID, limit int) ([]domain.Activity, error)
}
