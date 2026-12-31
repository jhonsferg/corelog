package http_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban"
	"github.com/jhonsferg/corelog/platform/database/testdb"
	"github.com/jhonsferg/corelog/platform/orgscope"
)

type notice struct {
	user    uuid.UUID
	kind    string
	message string
	link    string
}

// fakeNotifier records the notifications and can be told to fail.
type fakeNotifier struct {
	sent []notice
	err  error
}

func (f *fakeNotifier) Notify(_ context.Context, userID uuid.UUID, kind, message, link string) error {
	f.sent = append(f.sent, notice{user: userID, kind: kind, message: message, link: link})
	return f.err
}

func (f *fakeNotifier) reset() { f.sent = nil }

// newNotifyAPI is newAPI with the notifier of the module set to n.
func newNotifyAPI(t *testing.T, n *fakeNotifier) *api {
	t.Helper()
	db := testdb.New(t)
	r := chi.NewRouter()
	r.Use(orgscope.Middleware)
	kanban.NewModule(db, secret, t.TempDir(), n).Handler.RegisterRoutes(r)
	return &api{t: t, db: db, router: r}
}

func TestAssignmentNotifiesNewPeopleOnly(t *testing.T) {
	n := &fakeNotifier{}
	a := newNotifyAPI(t, n)
	org := a.organization()
	owner, alice, bob, carol := a.person(org, "member"), a.person(org, "member"), a.person(org, "member"), a.person(org, "member")

	var board, list, card item
	a.call(owner, org, "POST", "/boards", `{"name":"B"}`, 201, &board)
	a.call(owner, org, "POST", "/boards/"+board.ID.String()+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"Tarea"}`, 201, &card)
	path := "/cards/" + card.ID.String() + "/assignees"
	link := fmt.Sprintf("/kanban/%s?card=%s", board.ID, card.ID)

	// The actor is included in the list and must not be notified.
	a.call(owner, org, "PUT", path, `{"user_ids":["`+alice.String()+`","`+bob.String()+`","`+owner.String()+`"]}`, 204, nil)
	if len(n.sent) != 2 || n.sent[0].user != alice || n.sent[1].user != bob {
		t.Fatalf("notified = %+v, want alice and bob", n.sent)
	}
	for _, s := range n.sent {
		if s.kind != "kanban.assigned" || s.message != "Te asignaron la tarjeta «Tarea»" || s.link != link {
			t.Fatalf("notice = %+v", s)
		}
	}

	// Alice and bob were already assigned: only carol is new.
	n.reset()
	a.call(owner, org, "PUT", path, `{"user_ids":["`+alice.String()+`","`+bob.String()+`","`+carol.String()+`"]}`, 204, nil)
	if len(n.sent) != 1 || n.sent[0].user != carol {
		t.Fatalf("notified = %+v, want carol only", n.sent)
	}

	// Removing people notifies nobody.
	n.reset()
	a.call(owner, org, "PUT", path, `{"user_ids":["`+alice.String()+`"]}`, 204, nil)
	if len(n.sent) != 0 {
		t.Fatalf("notified = %+v, want nobody", n.sent)
	}
}

func TestCommentNotifiesAssigneesExceptAuthor(t *testing.T) {
	n := &fakeNotifier{}
	a := newNotifyAPI(t, n)
	org := a.organization()
	owner, alice, bob := a.person(org, "member"), a.person(org, "member"), a.person(org, "member")

	var board, list, card, comment item
	a.call(owner, org, "POST", "/boards", `{"name":"B"}`, 201, &board)
	a.call(owner, org, "POST", "/boards/"+board.ID.String()+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"Tarea"}`, 201, &card)
	path := "/cards/" + card.ID.String()
	a.call(owner, org, "PUT", path+"/assignees", `{"user_ids":["`+alice.String()+`","`+bob.String()+`"]}`, 204, nil)
	n.reset()

	// Org members only read an organization board: bob needs to be an editor to comment.
	a.call(owner, org, "PUT", "/boards/"+board.ID.String()+"/members/"+bob.String(), `{"role":"editor"}`, 204, nil)

	// Bob writes: alice is notified, bob (the author) is not, and the owner is not an assignee.
	a.call(bob, org, "POST", path+"/comments", `{"body":"hola"}`, 201, &comment)
	if len(n.sent) != 1 || n.sent[0].user != alice {
		t.Fatalf("notified = %+v, want alice only", n.sent)
	}
	s := n.sent[0]
	if s.kind != "kanban.comment" || s.message != "Nuevo comentario en la tarjeta «Tarea»" ||
		s.link != fmt.Sprintf("/kanban/%s?card=%s", board.ID, card.ID) {
		t.Fatalf("notice = %+v", s)
	}
}

func TestCommentSkipsAssigneesWhoLostAccess(t *testing.T) {
	n := &fakeNotifier{}
	a := newNotifyAPI(t, n)
	org := a.organization()
	owner, alice, bob := a.person(org, "member"), a.person(org, "member"), a.person(org, "member")

	var board, list, card item
	a.call(owner, org, "POST", "/boards", `{"name":"B"}`, 201, &board)
	a.call(owner, org, "POST", "/boards/"+board.ID.String()+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"Tarea"}`, 201, &card)
	path := "/cards/" + card.ID.String()
	a.call(owner, org, "PUT", path+"/assignees", `{"user_ids":["`+alice.String()+`","`+bob.String()+`"]}`, 204, nil)
	// Alice leaves the organization: she can no longer see the board.
	a.exec(`DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`, org, alice)
	n.reset()

	a.call(owner, org, "POST", path+"/comments", `{"body":"hola"}`, 201, nil)
	if len(n.sent) != 1 || n.sent[0].user != bob {
		t.Fatalf("notified = %+v, want bob only", n.sent)
	}
}

func TestNotifierFailureDoesNotFailTheRequest(t *testing.T) {
	n := &fakeNotifier{err: errors.New("down")}
	a := newNotifyAPI(t, n)
	org := a.organization()
	owner, alice := a.person(org, "member"), a.person(org, "member")

	var board, list, card item
	a.call(owner, org, "POST", "/boards", `{"name":"B"}`, 201, &board)
	a.call(owner, org, "POST", "/boards/"+board.ID.String()+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"Tarea"}`, 201, &card)
	path := "/cards/" + card.ID.String()

	a.call(owner, org, "PUT", path+"/assignees", `{"user_ids":["`+alice.String()+`"]}`, 204, nil)
	// The owner comments: alice is notified and the failure is only logged.
	a.call(owner, org, "POST", path+"/comments", `{"body":"hola"}`, 201, nil)
	if len(n.sent) != 2 {
		t.Fatalf("notified = %+v, want two attempts", n.sent)
	}
}
