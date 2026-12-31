package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

// Export is the whole content of a board: what is shown on it and the checklists of its cards.
type Export struct {
	Content    BoardContent
	Checklists map[uuid.UUID][]domain.Checklist
}

// Export returns a board for download, archived content included. People, comments and files stay out: they
// belong to the organization, not to the document.
func (s *Service) Export(ctx context.Context, userID, boardID uuid.UUID) (Export, error) {
	content, err := s.Board(ctx, userID, boardID, true)
	if err != nil {
		return Export{}, err
	}
	out := Export{Content: content, Checklists: map[uuid.UUID][]domain.Checklist{}}
	for _, card := range content.Cards {
		if card.Tasks == 0 {
			continue
		}
		if out.Checklists[card.ID], err = s.repo.Checklists(ctx, card.ID); err != nil {
			return Export{}, err
		}
	}
	return out, nil
}
