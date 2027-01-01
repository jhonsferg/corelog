package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jhonsferg/corelog/modules/issue/application/usecase"
	"github.com/jhonsferg/corelog/modules/issue/domain"
	"github.com/jhonsferg/corelog/platform/authtoken"
)

func claimRequestFor(t *testing.T, router http.Handler, issueID uuid.UUID, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/issues/"+issueID.String()+"/claim", bytes.NewBuffer(nil))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestIssueHTTP_Claim(t *testing.T) {
	router, jwtSecret, repo, dir := setupIssueRouter()

	caller := uuid.New()
	other := uuid.New()
	team := uuid.New()
	dir.teams[caller] = &team
	dir.teams[other] = &team
	tokenCaller, _ := authtoken.Generate(jwtSecret, time.Hour, caller, "requester")

	projectID := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	newIssue := func(t *testing.T, assigned *uuid.UUID) *domain.Issue {
		t.Helper()
		issue, err := domain.NewIssue("Claim HTTP", "Desc", domain.PriorityMedium, other)
		if err != nil {
			t.Fatal(err)
		}
		issue.ProjectID = projectID
		issue.AssigneeID = assigned
		if err := repo.Save(context.Background(), issue); err != nil {
			t.Fatal(err)
		}
		return issue
	}

	t.Run("POST claim on an unassigned issue assigns the caller (200)", func(t *testing.T) {
		issue := newIssue(t, nil)
		rec := claimRequestFor(t, router, issue.ID, tokenCaller)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		var body struct {
			Data struct {
				ID         string  `json:"id"`
				AssigneeID *string `json:"assignee_id"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Data.AssigneeID == nil || *body.Data.AssigneeID != caller.String() {
			t.Errorf("assignee_id = %v, want %v", body.Data.AssigneeID, caller)
		}
		if body.Data.ID != issue.ID.String() {
			t.Errorf("id = %q, want %v: the body is the issue", body.Data.ID, issue.ID)
		}
		stored, _ := repo.FindByID(context.Background(), issue.ID)
		if stored.AssigneeID == nil || *stored.AssigneeID != caller {
			t.Errorf("stored assignee = %v, want %v", stored.AssigneeID, caller)
		}
	})

	t.Run("POST claim by the current assignee is idempotent (200)", func(t *testing.T) {
		issue := newIssue(t, &caller)
		rec := claimRequestFor(t, router, issue.ID, tokenCaller)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		stored, _ := repo.FindByID(context.Background(), issue.ID)
		if stored.AssigneeID == nil || *stored.AssigneeID != caller {
			t.Errorf("stored assignee = %v, want %v unchanged", stored.AssigneeID, caller)
		}
	})

	t.Run("POST claim on an issue held by someone else is a conflict (409)", func(t *testing.T) {
		issue := newIssue(t, &other)
		rec := claimRequestFor(t, router, issue.ID, tokenCaller)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status %d, want %d; body: %s", rec.Code, http.StatusConflict, rec.Body.String())
		}
		var body assignErrorBody
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body.Error.Code != domain.ErrAlreadyAssigned.Code {
			t.Errorf("code = %q, want %q", body.Error.Code, domain.ErrAlreadyAssigned.Code)
		}
		stored, _ := repo.FindByID(context.Background(), issue.ID)
		if stored.AssigneeID == nil || *stored.AssigneeID != other {
			t.Errorf("stored assignee = %v, want %v unchanged", stored.AssigneeID, other)
		}
	})

	t.Run("POST claim requires authentication (401)", func(t *testing.T) {
		issue := newIssue(t, nil)
		rec := claimRequestFor(t, router, issue.ID, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status %d, want %d", rec.Code, http.StatusUnauthorized)
		}
		stored, _ := repo.FindByID(context.Background(), issue.ID)
		if stored.AssigneeID != nil {
			t.Errorf("anonymous claim assigned the issue to %v", *stored.AssigneeID)
		}
	})

	t.Run("POST claim on an unknown issue returns 404", func(t *testing.T) {
		rec := claimRequestFor(t, router, uuid.New(), tokenCaller)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status %d, want %d; body: %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})

	t.Run("POST claim without edit permission returns 403", func(t *testing.T) {
		viewerRouter := chiWithService(usecase.NewIssueService(repo, dir, assignViewerResolver{}, &memorySavedFilterRepository{}), jwtSecret)
		issue := newIssue(t, nil)
		rec := claimRequestFor(t, viewerRouter, issue.ID, tokenCaller)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status %d, want %d; body: %s", rec.Code, http.StatusForbidden, rec.Body.String())
		}
		stored, _ := repo.FindByID(context.Background(), issue.ID)
		if stored.AssigneeID != nil {
			t.Errorf("denied claim assigned the issue to %v", *stored.AssigneeID)
		}
	})

	t.Run("claim is only routed for POST", func(t *testing.T) {
		issue := newIssue(t, nil)
		req := httptest.NewRequest(http.MethodPatch, "/issues/"+issue.ID.String()+"/claim", bytes.NewBuffer(nil))
		req.Header.Set("Authorization", "Bearer "+tokenCaller)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
	})
}
