package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/platform/database/testdb"
	"github.com/jhonsferg/corelog/internal/user/domain"
)

// TestUserRepositoryTeamMembershipPostgres checks that Save creates the team membership and that
// FindByID reads the team from team_members.
func TestUserRepositoryTeamMembershipPostgres(t *testing.T) {
	db := testdb.New(t)
	ctx := context.Background()
	org := insertOrganization(t, db, "team-membership")
	team := insertTeam(t, db, org, "Plataforma")

	repo := NewUserRepository(db)
	user, err := domain.NewUser("Ana Torres", "ana@corelog.test", "x", domain.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	user.TeamID = &team
	if err := repo.Save(ctx, user); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if user.ID == uuid.Nil {
		t.Fatal("Save did not return the generated id")
	}

	var memberships int
	if err := db.Get(&memberships, `SELECT COUNT(1) FROM team_members WHERE team_id = $1 AND user_id = $2`, team, user.ID); err != nil {
		t.Fatal(err)
	}
	if memberships != 1 {
		t.Fatalf("Save must create the team membership, found %d rows", memberships)
	}

	found, err := repo.FindByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if found.TeamID == nil || *found.TeamID != team {
		t.Fatalf("FindByID team = %v, want %s from team_members", found.TeamID, team)
	}
	if found.Role != domain.RoleUser {
		t.Errorf("role = %q, want %q", found.Role, domain.RoleUser)
	}
}

// TestUserRepositoryKeepsOtherTeamsPostgres checks that saving a user keeps every team membership, and that
// only an explicit team change replaces them.
func TestUserRepositoryKeepsOtherTeamsPostgres(t *testing.T) {
	db := testdb.New(t)
	ctx := context.Background()
	org := insertOrganization(t, db, "several-teams")
	first, second := insertTeam(t, db, org, "Plataforma"), insertTeam(t, db, org, "Soporte")

	repo := NewUserRepository(db)
	user, err := domain.NewUser("Ana Torres", "ana@corelog.test", "x", domain.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	user.TeamID = &first
	if err := repo.Save(ctx, user); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO team_members (team_id, user_id, role, created_at) VALUES ($1, $2, 'member', now())`, second, user.ID); err != nil {
		t.Fatal(err)
	}
	teams := func() (n int) {
		t.Helper()
		if err := db.Get(&n, `SELECT COUNT(1) FROM team_members WHERE user_id = $1`, user.ID); err != nil {
			t.Fatal(err)
		}
		return n
	}

	found, err := repo.FindByID(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, found); err != nil {
		t.Fatal(err)
	}
	if got := teams(); got != 2 {
		t.Fatalf("saving the user left %d memberships, want 2", got)
	}
	if err := repo.ReplaceTeam(ctx, user.ID, &second); err != nil {
		t.Fatal(err)
	}
	if got := teams(); got != 1 {
		t.Fatalf("replacing the team left %d memberships, want 1", got)
	}
	if err := repo.ReplaceTeam(ctx, user.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got := teams(); got != 0 {
		t.Fatalf("removing the team left %d memberships, want 0", got)
	}
}
