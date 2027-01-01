package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/user/application/port"
	"github.com/jhonsferg/corelog/modules/user/domain"
)

// federatedUser stores an account without a local password, as the federated sign-up does.
func federatedUser(t *testing.T, repo *fakeUserRepo) uuid.UUID {
	t.Helper()
	u, err := domain.NewFederatedUser("Grace Hopper", "grace@example.com", domain.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func TestFederatedAccountCannotSignInWithPassword(t *testing.T) {
	repo := newFakeUserRepo()
	svc := NewUserService(repo, newFakeSessionRepo())
	federatedUser(t, repo)

	_, err := svc.Authenticate(context.Background(), port.AuthenticateInput{Email: "grace@example.com", Password: ""})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("an account without password must not sign in, got %v", err)
	}
}

func TestFederatedAccountChangePasswordAnswersNotSet(t *testing.T) {
	repo := newFakeUserRepo()
	svc := NewUserService(repo, newFakeSessionRepo())
	id := federatedUser(t, repo)

	err := svc.ChangePassword(context.Background(), id, port.ChangePasswordInput{
		CurrentPassword: "x", NewPassword: "clave-segura-Z9", NewPasswordConfirmation: "clave-segura-Z9",
	})
	if !errors.Is(err, domain.ErrPasswordNotSet) {
		t.Fatalf("want ErrPasswordNotSet, got %v", err)
	}
}

func TestFederatedAccountCannotBeClosedWithAPassword(t *testing.T) {
	repo := newFakeUserRepo()
	svc := NewUserService(repo, newFakeSessionRepo())
	id := federatedUser(t, repo)

	if err := svc.DeactivateAccount(context.Background(), id, ""); !errors.Is(err, domain.ErrReauthRequired) {
		t.Fatalf("want ErrReauthRequired, got %v", err)
	}
}

func TestFederatedAccountClosedFromRecentSession(t *testing.T) {
	repo := newFakeUserRepo()
	sessions := newFakeSessionRepo()
	svc := NewUserService(repo, sessions)
	ctx := context.Background()
	id := federatedUser(t, repo)
	now := time.Now().UTC()

	recent := &domain.Session{ID: uuid.New(), UserID: id, CreatedAt: now.Add(-5 * time.Minute), LastSeenAt: now, ExpiresAt: now.Add(time.Hour)}
	_ = sessions.Create(ctx, recent)
	if err := svc.DeactivateRecentSession(ctx, id, recent.ID); err != nil {
		t.Fatalf("recent session must close the account: %v", err)
	}
	if u, _ := repo.FindByID(ctx, id); u.IsActive() {
		t.Fatal("the account must be deactivated")
	}
}

func TestFederatedAccountNotClosedFromOldSession(t *testing.T) {
	repo := newFakeUserRepo()
	sessions := newFakeSessionRepo()
	svc := NewUserService(repo, sessions)
	ctx := context.Background()
	id := federatedUser(t, repo)
	now := time.Now().UTC()

	old := &domain.Session{ID: uuid.New(), UserID: id, CreatedAt: now.Add(-11 * time.Minute), LastSeenAt: now, ExpiresAt: now.Add(time.Hour)}
	_ = sessions.Create(ctx, old)
	if err := svc.DeactivateRecentSession(ctx, id, old.ID); !errors.Is(err, domain.ErrReauthRequired) {
		t.Fatalf("a session older than 10 minutes must be refused, got %v", err)
	}
	if u, _ := repo.FindByID(ctx, id); !u.IsActive() {
		t.Fatal("the account must stay active")
	}
}
