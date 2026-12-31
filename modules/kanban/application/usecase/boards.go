package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
	"github.com/jhonsferg/corelog/platform/orgscope"
	"github.com/jhonsferg/corelog/platform/rank"
)

// BoardView is a board as one user sees it.
type BoardView struct {
	Board domain.Board
	Role  domain.Role
}

// BoardContent is a board with its lists and cards, in order.
type BoardContent struct {
	BoardView
	Lists  []domain.List
	Cards  []domain.Card
	Labels []domain.Label
}

// NewBoard are the fields of a board to create.
type NewBoard struct {
	Name        string
	Description string
	Visibility  string
	Background  string
	// Template is the key of the layout the board starts with, or empty.
	Template string
}

// BoardChange are the fields of a board to change. Nil fields are kept.
type BoardChange struct {
	Name        *string
	Description *string
	Visibility  *string
	Background  *string
	Archived    *bool
	Version     int
}

func activeOrganization(ctx context.Context) (uuid.UUID, error) {
	id, ok := orgscope.From(ctx)
	if !ok {
		return uuid.Nil, domain.Invalid("organization", "selecciona una organización")
	}
	return id, nil
}

// ListBoards returns the boards of the active organization that the user can see.
func (s *Service) ListBoards(ctx context.Context, userID uuid.UUID, archived bool) ([]BoardView, error) {
	org, err := activeOrganization(ctx)
	if err != nil {
		return nil, err
	}
	orgRole, err := s.repo.OrgRole(ctx, org, userID)
	if err != nil {
		return nil, err
	}
	boards, err := s.repo.ListBoards(ctx, org, userID, archived)
	if err != nil {
		return nil, err
	}
	views := make([]BoardView, 0, len(boards))
	for _, b := range boards {
		if role := domain.EffectiveRole(b.Board.Visibility, orgRole, b.Grant); role != domain.RoleNone {
			views = append(views, BoardView{Board: b.Board, Role: role})
		}
	}
	return views, nil
}

// CreateBoard creates a board in the active organization and makes its creator an owner.
func (s *Service) CreateBoard(ctx context.Context, userID uuid.UUID, in NewBoard) (BoardView, error) {
	org, err := activeOrganization(ctx)
	if err != nil {
		return BoardView{}, err
	}
	orgRole, err := s.repo.OrgRole(ctx, org, userID)
	if err != nil {
		return BoardView{}, err
	}
	if !domain.CanCreateBoard(orgRole) {
		return BoardView{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	board := domain.Board{
		ID: uuid.New(), OrganizationID: org, Name: in.Name, Description: in.Description,
		Visibility: domain.Visibility(in.Visibility), Background: in.Background, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	if board.Visibility == "" {
		board.Visibility = domain.VisibilityOrg
	}
	if board.Background == "" {
		board.Background = domain.DefaultBackground
	}
	if err := board.Validate(); err != nil {
		return BoardView{}, err
	}
	var lists []string
	if in.Template != "" {
		template, ok := domain.FindTemplate(in.Template)
		if !ok {
			return BoardView{}, domain.Invalid("template", "no existe")
		}
		lists = template.Lists
	}
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.InsertBoard(ctx, board, userID); err != nil {
			return err
		}
		keys := rank.Rebalance(len(lists))
		for i, name := range lists {
			if err := s.repo.InsertList(ctx, domain.List{ID: uuid.New(), BoardID: board.ID, Name: name, Rank: keys[i]}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return BoardView{}, err
	}
	return BoardView{Board: board, Role: domain.RoleOwner}, nil
}

// Board returns a board with its lists and cards. Archived lists and cards are left out unless asked for.
func (s *Service) Board(ctx context.Context, userID, boardID uuid.UUID, includeArchived bool) (BoardContent, error) {
	board, role, err := s.access(ctx, userID, boardID, domain.RoleViewer, false)
	if err != nil {
		return BoardContent{}, err
	}
	lists, err := s.repo.Lists(ctx, boardID)
	if err != nil {
		return BoardContent{}, err
	}
	cards, err := s.repo.Cards(ctx, boardID)
	if err != nil {
		return BoardContent{}, err
	}
	labels, err := s.repo.Labels(ctx, boardID)
	if err != nil {
		return BoardContent{}, err
	}
	content := BoardContent{BoardView: BoardView{Board: board, Role: role}, Labels: labels}
	for _, l := range lists {
		if includeArchived || l.ArchivedAt == nil {
			content.Lists = append(content.Lists, l)
		}
	}
	for _, c := range cards {
		if includeArchived || c.ArchivedAt == nil {
			content.Cards = append(content.Cards, c)
		}
	}
	return content, nil
}

// UpdateBoard changes a board. Only owners may.
func (s *Service) UpdateBoard(ctx context.Context, userID, boardID uuid.UUID, in BoardChange) (BoardView, error) {
	var view BoardView
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		board, role, err := s.access(ctx, userID, boardID, domain.RoleOwner, true)
		if err != nil {
			return err
		}
		if in.Version != board.Version {
			return domain.ErrVersion
		}
		if in.Name != nil {
			board.Name = *in.Name
		}
		if in.Description != nil {
			board.Description = *in.Description
		}
		if in.Visibility != nil {
			board.Visibility = domain.Visibility(*in.Visibility)
		}
		if in.Background != nil {
			board.Background = *in.Background
		}
		now := s.clock.Now()
		if in.Archived != nil {
			board.ArchivedAt = nil
			if *in.Archived {
				board.ArchivedAt = &now
			}
		}
		if err := board.Validate(); err != nil {
			return err
		}
		// A board that becomes private must keep someone able to manage it.
		if board.Visibility == domain.VisibilityPrivate && role == domain.RoleOwner {
			grant, err := s.repo.Grant(ctx, boardID, userID)
			if err != nil {
				return err
			}
			if grant != domain.RoleOwner {
				if err := s.repo.SetMember(ctx, boardID, userID, domain.RoleOwner); err != nil {
					return err
				}
			}
		}
		board.Version++
		board.UpdatedAt = now
		view = BoardView{Board: board, Role: role}
		return s.repo.UpdateBoard(ctx, board)
	})
	return view, err
}

// DeleteBoard removes a board and everything in it. Only owners may.
func (s *Service) DeleteBoard(ctx context.Context, userID, boardID uuid.UUID) error {
	var keys []string
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		_, _, err := s.access(ctx, userID, boardID, domain.RoleOwner, true)
		if err != nil {
			return err
		}
		if keys, err = s.repo.StorageKeys(ctx, boardID, nil); err != nil {
			return err
		}
		return s.repo.DeleteBoard(ctx, boardID)
	})
	if err == nil {
		s.discard(ctx, keys...)
	}
	return err
}

// Members returns the users with an explicit role on the board.
func (s *Service) Members(ctx context.Context, userID, boardID uuid.UUID) ([]domain.Member, error) {
	if _, _, err := s.access(ctx, userID, boardID, domain.RoleViewer, false); err != nil {
		return nil, err
	}
	return s.repo.Members(ctx, boardID)
}

// SetMember gives a role to a member of the organization. Only owners may.
func (s *Service) SetMember(ctx context.Context, userID, boardID, memberID uuid.UUID, roleName string) error {
	role, ok := domain.ParseRole(roleName)
	if !ok {
		return domain.Invalid("role", "debe ser owner, editor, commenter o viewer")
	}
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		board, _, err := s.access(ctx, userID, boardID, domain.RoleOwner, true)
		if err != nil {
			return err
		}
		orgRole, err := s.repo.OrgRole(ctx, board.OrganizationID, memberID)
		if err != nil {
			return err
		}
		if orgRole == "" {
			return domain.Invalid("user_id", "la persona no pertenece a la organización")
		}
		if role == domain.RoleOwner && orgRole == domain.OrgGuest {
			return domain.ErrGuestOwner
		}
		if role != domain.RoleOwner {
			if err := s.keepAnOwner(ctx, boardID, memberID); err != nil {
				return err
			}
		}
		return s.repo.SetMember(ctx, boardID, memberID, role)
	})
}

// RemoveMember takes the explicit role of a user away. Only owners may.
func (s *Service) RemoveMember(ctx context.Context, userID, boardID, memberID uuid.UUID) error {
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		if _, _, err := s.access(ctx, userID, boardID, domain.RoleOwner, true); err != nil {
			return err
		}
		grant, err := s.repo.Grant(ctx, boardID, memberID)
		if err != nil {
			return err
		}
		if grant == domain.RoleNone {
			return domain.ErrMemberNotFound
		}
		if err := s.keepAnOwner(ctx, boardID, memberID); err != nil {
			return err
		}
		return s.repo.RemoveMember(ctx, boardID, memberID)
	})
}

// keepAnOwner refuses to take the ownership away from the only explicit owner.
func (s *Service) keepAnOwner(ctx context.Context, boardID, memberID uuid.UUID) error {
	members, err := s.repo.Members(ctx, boardID)
	if err != nil {
		return err
	}
	owners, isOwner := 0, false
	for _, m := range members {
		if m.Role == domain.RoleOwner {
			owners++
			isOwner = isOwner || m.UserID == memberID
		}
	}
	if isOwner && owners == 1 {
		return domain.ErrLastOwner
	}
	return nil
}
