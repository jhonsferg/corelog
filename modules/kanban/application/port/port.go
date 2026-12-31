// Package port declares what the Kanban use cases need from storage.
package port

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

// Position is the order key of a list or a card among its siblings.
type Position struct {
	ID   uuid.UUID `db:"id"`
	Rank string    `db:"rank"`
}

// BoardWithGrant is a board and the strongest explicit role of the user on it, given directly or through a team.
type BoardWithGrant struct {
	Board domain.Board
	Grant domain.Role
}

// Repository stores boards, lists and cards. Every method joins the transaction of the context.
type Repository interface {
	Details
	History
	Reminders

	OrgRole(ctx context.Context, organizationID, userID uuid.UUID) (string, error)

	ListBoards(ctx context.Context, organizationID, userID uuid.UUID, archived bool) ([]BoardWithGrant, error)
	// Board returns domain.ErrBoardNotFound. With lock it holds the row until the transaction ends, which
	// serialises every change of a board.
	Board(ctx context.Context, id uuid.UUID, lock bool) (domain.Board, error)
	InsertBoard(ctx context.Context, board domain.Board, creator uuid.UUID) error
	UpdateBoard(ctx context.Context, board domain.Board) error
	DeleteBoard(ctx context.Context, id uuid.UUID) error

	// Grant returns the direct role of the user on the board, without the roles of their teams.
	Grant(ctx context.Context, boardID, userID uuid.UUID) (domain.Role, error)
	// TeamGrant returns the strongest role that a team of the user gives on the board, among the teams of the
	// board's organization that are not deleted. It is RoleNone when no such team grants one.
	TeamGrant(ctx context.Context, boardID, userID uuid.UUID) (domain.Role, error)
	Members(ctx context.Context, boardID uuid.UUID) ([]domain.Member, error)
	SetMember(ctx context.Context, boardID, userID uuid.UUID, role domain.Role) error
	RemoveMember(ctx context.Context, boardID, userID uuid.UUID) error

	// TeamOrganization returns the organization of a team that is not deleted, or domain.ErrTeamNotFound.
	TeamOrganization(ctx context.Context, teamID uuid.UUID) (uuid.UUID, error)
	TeamGrants(ctx context.Context, boardID uuid.UUID) ([]domain.TeamGrant, error)
	SetTeamGrant(ctx context.Context, boardID, teamID uuid.UUID, role domain.Role) error
	// RemoveTeamGrant returns domain.ErrTeamGrantNotFound when the team has no role on the board.
	RemoveTeamGrant(ctx context.Context, boardID, teamID uuid.UUID) error

	Lists(ctx context.Context, boardID uuid.UUID) ([]domain.List, error)
	List(ctx context.Context, id uuid.UUID) (domain.List, error)
	InsertList(ctx context.Context, list domain.List) error
	UpdateList(ctx context.Context, list domain.List) error

	Cards(ctx context.Context, boardID uuid.UUID) ([]domain.Card, error)
	Card(ctx context.Context, id uuid.UUID) (domain.Card, error)
	CardPositions(ctx context.Context, listID uuid.UUID) ([]Position, error)
	SetCardRank(ctx context.Context, id uuid.UUID, rank string) error
	InsertCard(ctx context.Context, card domain.Card, creator uuid.UUID) error
	UpdateCard(ctx context.Context, card domain.Card) error
	DeleteCard(ctx context.Context, id uuid.UUID) error

	SetListRank(ctx context.Context, id uuid.UUID, rank string) error
}
