package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jhonsferg/corelog/modules/issue/application/port"
	"github.com/jhonsferg/corelog/modules/issue/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/database"
)

// racingClaimRepo simulates a concurrent writer: its ClaimIssue lets winner take the issue first, so the
// conditional write of the caller matches nothing.
type racingClaimRepo struct {
	port.Repository
	winner uuid.UUID
}

func (r *racingClaimRepo) ClaimIssue(ctx context.Context, issueID, _ uuid.UUID) (bool, error) {
	issue, err := r.Repository.FindByID(ctx, issueID)
	if err != nil {
		return false, err
	}
	issue.AssigneeID = &r.winner
	if err := r.Repository.Update(ctx, issue); err != nil {
		return false, err
	}
	return false, nil
}

// noClaimRepo hides ClaimIssue: the service must refuse to claim without the conditional write.
type noClaimRepo struct {
	port.Repository
}

type claimFixture struct {
	svc      *IssueService
	repo     port.Repository
	tx       *database.FakeTxManager
	collab   *memCollab
	watchers *fakeWatcherRepository
	issue    *domain.Issue
	actor    uuid.UUID
	other    uuid.UUID
}

// newClaimFixture stores an unassigned issue in repo and builds the service over it with the given role.
func newClaimFixture(t *testing.T, repo port.Repository, role string) claimFixture {
	t.Helper()
	ctx := context.Background()
	actor, other := uuid.New(), uuid.New()
	team := uuid.New()
	dir := newFakeUserDirectory()
	dir.userTeams[actor] = &team
	dir.userTeams[other] = &team

	issue, err := domain.NewIssue("Reclamar", "Desc", domain.PriorityLow, other)
	if err != nil {
		t.Fatal(err)
	}
	issue.ProjectID = uuid.MustParse("00000000-0000-4000-8000-000000000001")
	if err := repo.Save(ctx, issue); err != nil {
		t.Fatal(err)
	}

	resolver := fakeProjectRoleResolver{role: &role}
	collab := &memCollab{}
	watchers := newFakeWatcherRepository()
	tx := &database.FakeTxManager{}
	svc := NewIssueService(repo, dir, resolver, watchers, collab).WithTxManager(tx)
	return claimFixture{svc: svc, repo: repo, tx: tx, collab: collab, watchers: watchers, issue: issue, actor: actor, other: other}
}

func assigneeOf(t *testing.T, repo port.Repository, id uuid.UUID) *uuid.UUID {
	t.Helper()
	stored, err := repo.FindByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return stored.AssigneeID
}

func TestIssueService_ClaimAssignsUnassignedIssue(t *testing.T) {
	ctx := context.Background()
	fx := newClaimFixture(t, newFakeIssueRepo(), "contributor")

	got, err := fx.svc.Claim(ctx, fx.issue.ID, fx.actor, "")
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if got.AssigneeID == nil || *got.AssigneeID != fx.actor {
		t.Fatalf("returned assignee = %v, want %v", got.AssigneeID, fx.actor)
	}
	if stored := assigneeOf(t, fx.repo, fx.issue.ID); stored == nil || *stored != fx.actor {
		t.Fatalf("stored assignee = %v, want %v", stored, fx.actor)
	}
	if fx.tx.Calls != 1 {
		t.Errorf("InTx calls = %d, want 1", fx.tx.Calls)
	}
	if len(fx.collab.activities) != 1 {
		t.Fatalf("activities = %d, want 1", len(fx.collab.activities))
	}
	activity := fx.collab.activities[0]
	if activity.Action != "assignee_changed" || activity.ActorID != fx.actor || activity.OldValue != nil {
		t.Errorf("activity = %+v, want assignee_changed by the claimant from nobody", activity)
	}
	if activity.NewValue == nil || *activity.NewValue != fx.actor.String() {
		t.Errorf("new value = %v, want %v", activity.NewValue, fx.actor)
	}
	state, _ := fx.watchers.State(ctx, fx.issue.ID, fx.actor)
	if !state.IsWatching {
		t.Errorf("claimant is not watching the issue")
	}
}

func TestIssueService_ClaimOwnIssueIsIdempotent(t *testing.T) {
	ctx := context.Background()
	fx := newClaimFixture(t, newFakeIssueRepo(), "contributor")
	if _, err := fx.svc.Claim(ctx, fx.issue.ID, fx.actor, ""); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	fx.collab.activities = nil

	got, err := fx.svc.Claim(ctx, fx.issue.ID, fx.actor, "")
	if err != nil {
		t.Fatalf("second claim: %v", err)
	}
	if got.AssigneeID == nil || *got.AssigneeID != fx.actor {
		t.Errorf("returned assignee = %v, want %v", got.AssigneeID, fx.actor)
	}
	if fx.tx.Calls != 1 {
		t.Errorf("InTx calls = %d, want 1: the repeat must not write", fx.tx.Calls)
	}
	if len(fx.collab.activities) != 0 {
		t.Errorf("activities = %d, want none on a repeated claim", len(fx.collab.activities))
	}
}

func TestIssueService_ClaimHeldByAnotherIsConflict(t *testing.T) {
	ctx := context.Background()
	fx := newClaimFixture(t, newFakeIssueRepo(), "contributor")
	fx.issue.AssigneeID = &fx.other
	if err := fx.repo.Update(ctx, fx.issue); err != nil {
		t.Fatal(err)
	}

	_, err := fx.svc.Claim(ctx, fx.issue.ID, fx.actor, "")
	if !errors.Is(err, domain.ErrAlreadyAssigned) {
		t.Fatalf("claim err = %v, want ErrAlreadyAssigned", err)
	}
	codeOf(t, err, apperror.KindConflict, domain.ErrAlreadyAssigned.Code)
	if stored := assigneeOf(t, fx.repo, fx.issue.ID); stored == nil || *stored != fx.other {
		t.Errorf("stored assignee = %v, want the other user unchanged", stored)
	}
	if fx.tx.Calls != 0 || len(fx.collab.activities) != 0 {
		t.Errorf("conflict must not write: InTx calls = %d, activities = %d", fx.tx.Calls, len(fx.collab.activities))
	}
}

func TestIssueService_ClaimLostToAnotherWriterIsConflict(t *testing.T) {
	ctx := context.Background()
	racer := &racingClaimRepo{Repository: newFakeIssueRepo(), winner: uuid.New()}
	fx := newClaimFixture(t, racer, "contributor")

	_, err := fx.svc.Claim(ctx, fx.issue.ID, fx.actor, "")
	if !errors.Is(err, domain.ErrAlreadyAssigned) {
		t.Fatalf("claim err = %v, want ErrAlreadyAssigned after losing the race", err)
	}
	if len(fx.collab.activities) != 0 {
		t.Errorf("a lost claim must not record history, got %d entries", len(fx.collab.activities))
	}
}

func TestIssueService_ClaimLostToSameUserIsIdempotent(t *testing.T) {
	ctx := context.Background()
	racer := &racingClaimRepo{Repository: newFakeIssueRepo()}
	fx := newClaimFixture(t, racer, "contributor")
	// The same user's concurrent request wins: this repeat reports the issue as theirs, without a conflict.
	racer.winner = fx.actor

	got, err := fx.svc.Claim(ctx, fx.issue.ID, fx.actor, "")
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if got.AssigneeID == nil || *got.AssigneeID != fx.actor {
		t.Errorf("returned assignee = %v, want %v", got.AssigneeID, fx.actor)
	}
	if len(fx.collab.activities) != 0 {
		t.Errorf("activities = %d, want none: the claimant did not write", len(fx.collab.activities))
	}
}

func TestIssueService_ClaimRequiresEditPermission(t *testing.T) {
	ctx := context.Background()
	fx := newClaimFixture(t, newFakeIssueRepo(), "viewer")

	_, err := fx.svc.Claim(ctx, fx.issue.ID, fx.actor, "")
	if apperror.KindOf(err) != apperror.KindForbidden {
		t.Fatalf("claim err = %v, want forbidden for a viewer", err)
	}
	if stored := assigneeOf(t, fx.repo, fx.issue.ID); stored != nil {
		t.Errorf("denied claim assigned the issue to %v", *stored)
	}
	if fx.tx.Calls != 0 {
		t.Errorf("denied claim opened a transaction")
	}
}

func TestIssueService_ClaimUnknownIssueIsNotFound(t *testing.T) {
	fx := newClaimFixture(t, newFakeIssueRepo(), "contributor")

	_, err := fx.svc.Claim(context.Background(), uuid.New(), fx.actor, "")
	if !errors.Is(err, domain.ErrIssueNotFound) {
		t.Fatalf("claim err = %v, want ErrIssueNotFound", err)
	}
}

func TestIssueService_ClaimWithoutConditionalWriteFails(t *testing.T) {
	base := newFakeIssueRepo()
	fx := newClaimFixture(t, noClaimRepo{Repository: base}, "contributor")

	_, err := fx.svc.Claim(context.Background(), fx.issue.ID, fx.actor, "")
	if apperror.KindOf(err) != apperror.KindInternal {
		t.Fatalf("claim err = %v, want internal error when claims are not configured", err)
	}
	if stored := assigneeOf(t, base, fx.issue.ID); stored != nil {
		t.Errorf("unconfigured claim assigned the issue")
	}
}
