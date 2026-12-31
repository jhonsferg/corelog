package port

import (
	"context"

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
