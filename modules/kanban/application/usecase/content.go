package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/application/port"
	"github.com/jhonsferg/corelog/modules/kanban/domain"
	"github.com/jhonsferg/corelog/platform/rank"
)

// CardChange are the fields of a card to change. Nil fields are kept.
type CardChange struct {
	Title       *string
	Description *string
	Archived    *bool
	Version     int
}

// place returns the rank of an item put after the sibling named by after, or first when after is nil.
// The siblings are in order and do not contain the item. When ranks grow too long, all are spread again.
func place(ctx context.Context, siblings []port.Position, after *uuid.UUID, setRank func(context.Context, uuid.UUID, string) error) (string, error) {
	index := 0
	if after != nil {
		index = -1
		for i, p := range siblings {
			if p.ID == *after {
				index = i + 1
				break
			}
		}
		if index < 0 {
			return "", domain.Invalid("after_id", "no está en la lista de destino")
		}
	}
	lower, upper := "", ""
	if index > 0 {
		lower = siblings[index-1].Rank
	}
	if index < len(siblings) {
		upper = siblings[index].Rank
	}
	key, err := rank.Between(lower, upper)
	if err != nil {
		return "", err
	}
	if !rank.NeedsRebalance(key) {
		return key, nil
	}
	keys := rank.Rebalance(len(siblings) + 1)
	for i, p := range siblings {
		j := i
		if i >= index {
			j++
		}
		if err := setRank(ctx, p.ID, keys[j]); err != nil {
			return "", err
		}
	}
	return keys[index], nil
}

func last(siblings []port.Position) *uuid.UUID {
	if len(siblings) == 0 {
		return nil
	}
	return &siblings[len(siblings)-1].ID
}

func listPositions(lists []domain.List, except uuid.UUID) []port.Position {
	positions := make([]port.Position, 0, len(lists))
	for _, l := range lists {
		if l.ID != except {
			positions = append(positions, port.Position{ID: l.ID, Rank: l.Rank})
		}
	}
	return positions
}

// CreateList adds a list at the end of the board.
func (s *Service) CreateList(ctx context.Context, userID, boardID uuid.UUID, name string) (domain.List, error) {
	name, err := domain.CleanName("name", name, domain.MaxNameLen)
	if err != nil {
		return domain.List{}, err
	}
	list := domain.List{ID: uuid.New(), BoardID: boardID, Name: name}
	err = s.write(ctx, userID, boardID, func(ctx context.Context) error {
		lists, err := s.repo.Lists(ctx, boardID)
		if err != nil {
			return err
		}
		if len(lists) >= domain.MaxListsPerBoard {
			return domain.ErrLimit
		}
		siblings := listPositions(lists, list.ID)
		if list.Rank, err = place(ctx, siblings, last(siblings), s.repo.SetListRank); err != nil {
			return err
		}
		if err := s.repo.InsertList(ctx, list); err != nil {
			return err
		}
		return s.record(ctx, boardID, nil, userID, domain.ActionListCreated, list.Name)
	})
	return list, err
}

// withList runs fn on a list, with its board locked and the user allowed to edit it.
func (s *Service) withList(ctx context.Context, userID, listID uuid.UUID, fn func(context.Context, *domain.List) error) (domain.List, error) {
	list, err := s.repo.List(ctx, listID)
	if err != nil {
		return domain.List{}, err
	}
	err = s.write(ctx, userID, list.BoardID, func(ctx context.Context) error {
		if list, err = s.repo.List(ctx, listID); err != nil {
			return err
		}
		return fn(ctx, &list)
	})
	return list, hide(err, domain.ErrListNotFound)
}

// hide reports a board that the user cannot see as the missing list or card that was asked for.
func hide(err, notFound error) error {
	if err == domain.ErrBoardNotFound {
		return notFound
	}
	return err
}

// UpdateList renames, archives or restores a list.
func (s *Service) UpdateList(ctx context.Context, userID, listID uuid.UUID, name *string, archived *bool) (domain.List, error) {
	return s.withList(ctx, userID, listID, func(ctx context.Context, list *domain.List) error {
		if name != nil {
			cleaned, err := domain.CleanName("name", *name, domain.MaxNameLen)
			if err != nil {
				return err
			}
			list.Name = cleaned
		}
		if archived != nil {
			list.ArchivedAt = nil
			if *archived {
				now := s.clock.Now()
				list.ArchivedAt = &now
			}
		}
		return s.repo.UpdateList(ctx, *list)
	})
}

// MoveList puts a list after another one, or first.
func (s *Service) MoveList(ctx context.Context, userID, listID uuid.UUID, after *uuid.UUID) (domain.List, error) {
	return s.withList(ctx, userID, listID, func(ctx context.Context, list *domain.List) error {
		lists, err := s.repo.Lists(ctx, list.BoardID)
		if err != nil {
			return err
		}
		if list.Rank, err = place(ctx, listPositions(lists, list.ID), after, s.repo.SetListRank); err != nil {
			return err
		}
		return s.repo.SetListRank(ctx, list.ID, list.Rank)
	})
}

// cardsOf returns the positions of the cards of a list, without the given card.
func (s *Service) cardsOf(ctx context.Context, listID, except uuid.UUID) ([]port.Position, error) {
	all, err := s.repo.CardPositions(ctx, listID)
	if err != nil {
		return nil, err
	}
	positions := all[:0]
	for _, p := range all {
		if p.ID != except {
			positions = append(positions, p)
		}
	}
	if len(positions) >= domain.MaxCardsPerList {
		return nil, domain.ErrLimit
	}
	return positions, nil
}

// CreateCard adds a card at the end of a list.
func (s *Service) CreateCard(ctx context.Context, userID, listID uuid.UUID, title string) (domain.Card, error) {
	title, err := domain.CleanName("title", title, domain.MaxCardTitleLen)
	if err != nil {
		return domain.Card{}, err
	}
	var card domain.Card
	_, err = s.withList(ctx, userID, listID, func(ctx context.Context, list *domain.List) error {
		if list.ArchivedAt != nil {
			return domain.ErrArchived
		}
		siblings, err := s.cardsOf(ctx, listID, uuid.Nil)
		if err != nil {
			return err
		}
		key, err := place(ctx, siblings, last(siblings), s.repo.SetCardRank)
		if err != nil {
			return err
		}
		now := s.clock.Now()
		card = domain.Card{ID: uuid.New(), BoardID: list.BoardID, ListID: listID, Rank: key, Title: title, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.InsertCard(ctx, card, userID); err != nil {
			return err
		}
		return s.record(ctx, card.BoardID, &card.ID, userID, domain.ActionCardCreated, card.Title)
	})
	return card, err
}

// Card returns one card to any user that can see its board.
func (s *Service) Card(ctx context.Context, userID, cardID uuid.UUID) (domain.Card, error) {
	card, err := s.repo.Card(ctx, cardID)
	if err != nil {
		return domain.Card{}, err
	}
	if _, _, err := s.access(ctx, userID, card.BoardID, domain.RoleViewer, false); err != nil {
		return domain.Card{}, hide(err, domain.ErrCardNotFound)
	}
	return card, nil
}

// withCard runs fn on a card, with its board locked and the user allowed to edit it.
func (s *Service) withCard(ctx context.Context, userID, cardID uuid.UUID, fn func(context.Context, *domain.Card) error) (domain.Card, error) {
	return s.withCardAt(ctx, userID, cardID, domain.RoleEditor, fn)
}

// withCardAt is withCard for a user who needs at least the given role.
func (s *Service) withCardAt(ctx context.Context, userID, cardID uuid.UUID, need domain.Role, fn func(context.Context, *domain.Card) error) (domain.Card, error) {
	card, err := s.repo.Card(ctx, cardID)
	if err != nil {
		return domain.Card{}, err
	}
	err = s.writeAt(ctx, userID, card.BoardID, need, func(ctx context.Context) error {
		if card, err = s.repo.Card(ctx, cardID); err != nil {
			return err
		}
		return fn(ctx, &card)
	})
	return card, hide(err, domain.ErrCardNotFound)
}

// UpdateCard changes the text of a card, or archives or restores it.
func (s *Service) UpdateCard(ctx context.Context, userID, cardID uuid.UUID, in CardChange) (domain.Card, error) {
	return s.withCard(ctx, userID, cardID, func(ctx context.Context, card *domain.Card) error {
		if in.Version != card.Version {
			return domain.ErrVersion
		}
		before := *card
		if in.Title != nil {
			title, err := domain.CleanName("title", *in.Title, domain.MaxCardTitleLen)
			if err != nil {
				return err
			}
			card.Title = title
		}
		if in.Description != nil {
			if err := domain.CheckText("description", *in.Description, domain.MaxCardDescriptionLen); err != nil {
				return err
			}
			card.Description = *in.Description
		}
		now := s.clock.Now()
		if in.Archived != nil {
			card.ArchivedAt = nil
			if *in.Archived {
				card.ArchivedAt = &now
			}
		}
		card.Version++
		card.UpdatedAt = now
		if err := s.repo.UpdateCard(ctx, *card); err != nil {
			return err
		}
		action := ""
		switch {
		case before.ArchivedAt == nil && card.ArchivedAt != nil:
			action = domain.ActionCardArchived
		case before.ArchivedAt != nil && card.ArchivedAt == nil:
			action = domain.ActionCardRestored
		case before.Title != card.Title:
			action = domain.ActionCardRenamed
		default:
			return nil
		}
		return s.record(ctx, card.BoardID, &card.ID, userID, action, card.Title)
	})
}

// MoveCard puts a card in a list of the same board, after another card or first. Moves do not need the
// version of the card: the last one wins.
func (s *Service) MoveCard(ctx context.Context, userID, cardID, listID uuid.UUID, after *uuid.UUID) (domain.Card, error) {
	return s.withCard(ctx, userID, cardID, func(ctx context.Context, card *domain.Card) error {
		list, err := s.repo.List(ctx, listID)
		if err != nil {
			return err
		}
		if list.BoardID != card.BoardID {
			return domain.ErrListNotFound
		}
		if list.ArchivedAt != nil {
			return domain.ErrArchived
		}
		siblings, err := s.cardsOf(ctx, listID, cardID)
		if err != nil {
			return err
		}
		if card.Rank, err = place(ctx, siblings, after, s.repo.SetCardRank); err != nil {
			return err
		}
		moved := card.ListID != listID
		card.ListID = listID
		card.UpdatedAt = s.clock.Now()
		if err := s.repo.UpdateCard(ctx, *card); err != nil || !moved {
			return err
		}
		return s.record(ctx, card.BoardID, &card.ID, userID, domain.ActionCardMoved, list.Name)
	})
}

// DeleteCard removes a card for good.
func (s *Service) DeleteCard(ctx context.Context, userID, cardID uuid.UUID) error {
	var keys []string
	_, err := s.withCard(ctx, userID, cardID, func(ctx context.Context, card *domain.Card) error {
		var err error
		if keys, err = s.repo.StorageKeys(ctx, card.BoardID, &card.ID); err != nil {
			return err
		}
		if err := s.repo.DeleteCard(ctx, card.ID); err != nil {
			return err
		}
		return s.record(ctx, card.BoardID, &card.ID, userID, domain.ActionCardDeleted, card.Title)
	})
	if err == nil {
		s.discard(ctx, keys...)
	}
	return err
}
