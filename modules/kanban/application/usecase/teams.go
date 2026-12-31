package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

// TeamGrants returns the teams with a role on the board. Anyone who can see the board may read them.
func (s *Service) TeamGrants(ctx context.Context, userID, boardID uuid.UUID) ([]domain.TeamGrant, error) {
	if _, _, err := s.access(ctx, userID, boardID, domain.RoleViewer, false); err != nil {
		return nil, err
	}
	return s.repo.TeamGrants(ctx, boardID)
}

// SetTeamGrant gives every member of a team of the board's organization a role on the board. Only owners may.
// A team that is deleted or belongs to another organization is reported as not found. A team never owns a board.
func (s *Service) SetTeamGrant(ctx context.Context, userID, boardID, teamID uuid.UUID, roleName string) error {
	role, ok := domain.ParseRole(roleName)
	if !ok || !domain.GrantableToTeam(role) {
		return domain.Invalid("role", "debe ser viewer, commenter o editor")
	}
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		board, _, err := s.access(ctx, userID, boardID, domain.RoleOwner, true)
		if err != nil {
			return err
		}
		org, err := s.repo.TeamOrganization(ctx, teamID)
		if err != nil {
			return err
		}
		if org != board.OrganizationID {
			return domain.ErrTeamNotFound
		}
		return s.repo.SetTeamGrant(ctx, boardID, teamID, role)
	})
}

// RemoveTeamGrant takes the role of a team away from the board. Only owners may.
func (s *Service) RemoveTeamGrant(ctx context.Context, userID, boardID, teamID uuid.UUID) error {
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		if _, _, err := s.access(ctx, userID, boardID, domain.RoleOwner, true); err != nil {
			return err
		}
		return s.repo.RemoveTeamGrant(ctx, boardID, teamID)
	})
}
