package usecase

import (
	"context"

	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

// CardDetail returns a card with its checklists and comments.
func (s *Service) CardDetail(ctx context.Context, userID, cardID uuid.UUID) (domain.CardDetail, error) {
	card, err := s.Card(ctx, userID, cardID)
	if err != nil {
		return domain.CardDetail{}, err
	}
	checklists, err := s.repo.Checklists(ctx, cardID)
	if err != nil {
		return domain.CardDetail{}, err
	}
	comments, err := s.repo.Comments(ctx, cardID)
	if err != nil {
		return domain.CardDetail{}, err
	}
	attachments, err := s.repo.Attachments(ctx, cardID)
	if err != nil {
		return domain.CardDetail{}, err
	}
	return domain.CardDetail{Card: card, Checklists: checklists, Comments: comments, Attachments: attachments}, nil
}

func checkLabel(name, color string) (string, error) {
	name = strings.TrimSpace(name)
	if err := domain.CheckText("name", name, domain.MaxLabelNameLen); err != nil {
		return "", err
	}
	if !domain.ValidColor(color) {
		return "", domain.Invalid("color", "no es un color válido")
	}
	return name, nil
}

// CreateLabel adds a label to a board.
func (s *Service) CreateLabel(ctx context.Context, userID, boardID uuid.UUID, name, color string) (domain.Label, error) {
	name, err := checkLabel(name, color)
	if err != nil {
		return domain.Label{}, err
	}
	label := domain.Label{ID: uuid.New(), BoardID: boardID, Name: name, Color: color}
	err = s.write(ctx, userID, boardID, func(ctx context.Context) error {
		labels, err := s.repo.Labels(ctx, boardID)
		if err != nil {
			return err
		}
		if len(labels) >= domain.MaxLabelsPerBoard {
			return domain.ErrLimit
		}
		return s.repo.InsertLabel(ctx, label)
	})
	return label, err
}

// onLabel runs fn with the board of the label locked and the user allowed to edit it.
func (s *Service) onLabel(ctx context.Context, userID, labelID uuid.UUID, fn func(context.Context, domain.Label) error) error {
	label, err := s.repo.Label(ctx, labelID)
	if err != nil {
		return err
	}
	return hide(s.write(ctx, userID, label.BoardID, func(ctx context.Context) error {
		return fn(ctx, label)
	}), domain.ErrLabelNotFound)
}

// UpdateLabel renames or recolours a label.
func (s *Service) UpdateLabel(ctx context.Context, userID, labelID uuid.UUID, name, color string) (domain.Label, error) {
	name, err := checkLabel(name, color)
	if err != nil {
		return domain.Label{}, err
	}
	var out domain.Label
	err = s.onLabel(ctx, userID, labelID, func(ctx context.Context, label domain.Label) error {
		label.Name, label.Color = name, color
		out = label
		return s.repo.UpdateLabel(ctx, label)
	})
	return out, err
}

// DeleteLabel removes a label from the board and from its cards.
func (s *Service) DeleteLabel(ctx context.Context, userID, labelID uuid.UUID) error {
	return s.onLabel(ctx, userID, labelID, func(ctx context.Context, label domain.Label) error {
		return s.repo.DeleteLabel(ctx, label.ID)
	})
}

// SetCardLabels replaces the labels of a card with labels of its board.
func (s *Service) SetCardLabels(ctx context.Context, userID, cardID uuid.UUID, ids []uuid.UUID) error {
	ids = unique(ids)
	_, err := s.withCard(ctx, userID, cardID, func(ctx context.Context, card *domain.Card) error {
		labels, err := s.repo.Labels(ctx, card.BoardID)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if !slices.ContainsFunc(labels, func(l domain.Label) bool { return l.ID == id }) {
				return domain.Invalid("label_ids", "no es una etiqueta de este tablero")
			}
		}
		return s.repo.SetCardLabels(ctx, cardID, ids)
	})
	return err
}

// SetCardAssignees replaces the people in charge of a card. Each of them must be able to see the board.
func (s *Service) SetCardAssignees(ctx context.Context, userID, cardID uuid.UUID, ids []uuid.UUID) error {
	ids = unique(ids)
	if len(ids) > domain.MaxAssigneesPerCard {
		return domain.ErrLimit
	}
	var added []uuid.UUID
	card, err := s.withCard(ctx, userID, cardID, func(ctx context.Context, card *domain.Card) error {
		for _, id := range ids {
			if _, _, err := s.access(ctx, id, card.BoardID, domain.RoleViewer, false); err == domain.ErrBoardNotFound {
				return domain.Invalid("user_ids", "la persona no puede ver el tablero")
			} else if err != nil {
				return err
			}
		}
		added = newcomers(card.AssigneeIDs, ids, userID)
		if err := s.repo.SetCardAssignees(ctx, cardID, ids); err != nil {
			return err
		}
		return s.record(ctx, card.BoardID, &card.ID, userID, domain.ActionCardAssigned, card.Title)
	})
	if err != nil {
		return err
	}
	s.notifyUsers(ctx, added, kindAssigned, cardMessage(assignedPrefix, card.Title), cardLink(card.BoardID, card.ID))
	return nil
}

// newcomers returns the people of ids who are not in before and are not the actor.
func newcomers(before, ids []uuid.UUID, actor uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range ids {
		if id != actor && !slices.Contains(before, id) {
			out = append(out, id)
		}
	}
	return out
}

// without returns the people of ids except the one named by skip.
func without(ids []uuid.UUID, skip uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id != skip {
			out = append(out, id)
		}
	}
	return out
}

// SetCardDue sets or clears the due date of a card and whether it is done.
func (s *Service) SetCardDue(ctx context.Context, userID, cardID uuid.UUID, due *string, done bool) error {
	if due != nil {
		if _, err := time.Parse(domain.DateLayout, *due); err != nil {
			return domain.Invalid("due_date", "debe tener el formato aaaa-mm-dd")
		}
	}
	_, err := s.withCard(ctx, userID, cardID, func(ctx context.Context, card *domain.Card) error {
		if err := s.repo.SetCardDue(ctx, cardID, due, done); err != nil {
			return err
		}
		return s.record(ctx, card.BoardID, &card.ID, userID, domain.ActionCardDue, card.Title)
	})
	return err
}

// CreateChecklist adds a list of tasks to a card.
func (s *Service) CreateChecklist(ctx context.Context, userID, cardID uuid.UUID, title string) (domain.Checklist, error) {
	title, err := domain.CleanName("title", title, domain.MaxChecklistTitleLen)
	if err != nil {
		return domain.Checklist{}, err
	}
	checklist := domain.Checklist{ID: uuid.New(), CardID: cardID, Title: title}
	_, err = s.withCard(ctx, userID, cardID, func(ctx context.Context, _ *domain.Card) error {
		existing, err := s.repo.Checklists(ctx, cardID)
		if err != nil {
			return err
		}
		if len(existing) >= domain.MaxChecklistsPerCard {
			return domain.ErrLimit
		}
		return s.repo.InsertChecklist(ctx, checklist)
	})
	return checklist, err
}

// onChecklist runs fn with the board of the checklist locked and the user allowed to edit it.
func (s *Service) onChecklist(ctx context.Context, userID, checklistID uuid.UUID, fn func(context.Context) error) error {
	checklist, err := s.repo.Checklist(ctx, checklistID)
	if err != nil {
		return err
	}
	_, err = s.withCard(ctx, userID, checklist.CardID, func(ctx context.Context, _ *domain.Card) error {
		return fn(ctx)
	})
	if err == domain.ErrCardNotFound {
		return domain.ErrChecklistNotFound
	}
	return err
}

// DeleteChecklist removes a checklist with its tasks.
func (s *Service) DeleteChecklist(ctx context.Context, userID, checklistID uuid.UUID) error {
	return s.onChecklist(ctx, userID, checklistID, func(ctx context.Context) error {
		return s.repo.DeleteChecklist(ctx, checklistID)
	})
}

// CreateItem adds a task at the end of a checklist.
func (s *Service) CreateItem(ctx context.Context, userID, checklistID uuid.UUID, text string) (domain.ChecklistItem, error) {
	text, err := domain.CleanName("text", text, domain.MaxItemLen)
	if err != nil {
		return domain.ChecklistItem{}, err
	}
	item := domain.ChecklistItem{ID: uuid.New(), ChecklistID: checklistID, Text: text}
	err = s.onChecklist(ctx, userID, checklistID, func(ctx context.Context) error {
		checklist, err := s.repo.Checklist(ctx, checklistID)
		if err != nil {
			return err
		}
		if len(checklist.Items) >= domain.MaxItemsPerList {
			return domain.ErrLimit
		}
		return s.repo.InsertItem(ctx, item)
	})
	return item, err
}

// onItem runs fn on a task with its board locked and the user allowed to edit it.
func (s *Service) onItem(ctx context.Context, userID, itemID uuid.UUID, fn func(context.Context, domain.ChecklistItem) error) error {
	item, err := s.repo.Item(ctx, itemID)
	if err != nil {
		return err
	}
	err = s.onChecklist(ctx, userID, item.ChecklistID, func(ctx context.Context) error {
		if item, err = s.repo.Item(ctx, itemID); err != nil {
			return err
		}
		return fn(ctx, item)
	})
	if err == domain.ErrChecklistNotFound {
		return domain.ErrItemNotFound
	}
	return err
}

// UpdateItem changes the text of a task or marks it done. Nil fields are kept.
func (s *Service) UpdateItem(ctx context.Context, userID, itemID uuid.UUID, text *string, done *bool) (domain.ChecklistItem, error) {
	var out domain.ChecklistItem
	err := s.onItem(ctx, userID, itemID, func(ctx context.Context, item domain.ChecklistItem) error {
		if text != nil {
			cleaned, err := domain.CleanName("text", *text, domain.MaxItemLen)
			if err != nil {
				return err
			}
			item.Text = cleaned
		}
		if done != nil {
			item.Done = *done
		}
		out = item
		return s.repo.UpdateItem(ctx, item)
	})
	return out, err
}

// DeleteItem removes a task.
func (s *Service) DeleteItem(ctx context.Context, userID, itemID uuid.UUID) error {
	return s.onItem(ctx, userID, itemID, func(ctx context.Context, item domain.ChecklistItem) error {
		return s.repo.DeleteItem(ctx, item.ID)
	})
}

// CreateComment adds a comment to a card. Commenters and everyone above them may.
func (s *Service) CreateComment(ctx context.Context, userID, cardID uuid.UUID, body string) (domain.Comment, error) {
	body, err := domain.CleanName("body", body, domain.MaxCommentLen)
	if err != nil {
		return domain.Comment{}, err
	}
	now := s.clock.Now()
	comment := domain.Comment{ID: uuid.New(), CardID: cardID, AuthorID: &userID, Body: body, CreatedAt: now, UpdatedAt: now}
	var target domain.Card
	_, err = s.withCardAt(ctx, userID, cardID, domain.RoleCommenter, func(ctx context.Context, card *domain.Card) error {
		if err := s.repo.InsertComment(ctx, comment); err != nil {
			return err
		}
		if err := s.record(ctx, card.BoardID, &card.ID, userID, domain.ActionCommentAdded, card.Title); err != nil {
			return err
		}
		target = *card
		comment, err = s.repo.Comment(ctx, comment.ID)
		return err
	})
	if err != nil {
		return comment, err
	}
	others := s.visibleTo(ctx, target.BoardID, without(target.AssigneeIDs, userID))
	s.notifyUsers(ctx, others, kindComment, cardMessage(commentPrefix, target.Title), cardLink(target.BoardID, target.ID))
	return comment, nil
}

// onComment runs fn on a comment. Authors manage their own, as commenters and above; with ownerToo, board owners
// may manage any comment.
func (s *Service) onComment(ctx context.Context, userID, commentID uuid.UUID, ownerToo bool, fn func(context.Context, domain.Comment) error) error {
	comment, err := s.repo.Comment(ctx, commentID)
	if err != nil {
		return err
	}
	_, err = s.withCardAt(ctx, userID, comment.CardID, domain.RoleCommenter, func(ctx context.Context, card *domain.Card) error {
		if comment.AuthorID == nil || *comment.AuthorID != userID {
			if !ownerToo {
				return domain.ErrForbidden
			}
			if _, _, err := s.access(ctx, userID, card.BoardID, domain.RoleOwner, false); err != nil {
				return err
			}
		}
		return fn(ctx, comment)
	})
	if err == domain.ErrCardNotFound {
		return domain.ErrCommentNotFound
	}
	return err
}

// UpdateComment changes the text of a comment of the caller.
func (s *Service) UpdateComment(ctx context.Context, userID, commentID uuid.UUID, body string) (domain.Comment, error) {
	body, err := domain.CleanName("body", body, domain.MaxCommentLen)
	if err != nil {
		return domain.Comment{}, err
	}
	var out domain.Comment
	err = s.onComment(ctx, userID, commentID, false, func(ctx context.Context, c domain.Comment) error {
		c.Body, c.UpdatedAt = body, s.clock.Now()
		out = c
		return s.repo.UpdateComment(ctx, c)
	})
	return out, err
}

// DeleteComment removes a comment of the caller, or any comment for a board owner.
func (s *Service) DeleteComment(ctx context.Context, userID, commentID uuid.UUID) error {
	return s.onComment(ctx, userID, commentID, true, func(ctx context.Context, c domain.Comment) error {
		return s.repo.DeleteComment(ctx, c.ID)
	})
}

func unique(ids []uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}
