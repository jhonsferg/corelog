package http_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban"
	"github.com/jhonsferg/corelog/platform/database/testdb"
	"github.com/jhonsferg/corelog/platform/orgscope"
)

// reminderFixture is an organization with an owner, a board with one list and a card "Tarea".
type reminderFixture struct {
	t     *testing.T
	a     *api
	n     *fakeNotifier
	run   func(now time.Time) error
	org   uuid.UUID
	owner uuid.UUID
	board item
	card  item
	now   time.Time
}

func newReminderFixture(t *testing.T, n *fakeNotifier) *reminderFixture {
	t.Helper()
	db := testdb.New(t)
	r := chi.NewRouter()
	r.Use(orgscope.Middleware)
	mod := kanban.NewModule(db, secret, t.TempDir(), n)
	mod.Handler.RegisterRoutes(r)
	a := &api{t: t, db: db, router: r}
	f := &reminderFixture{t: t, a: a, n: n, org: a.organization(), now: time.Now().UTC()}
	f.run = func(now time.Time) error { return mod.Service.SendDueReminders(context.Background(), now) }
	f.owner = a.person(f.org, "owner")

	var list item
	a.call(f.owner, f.org, "POST", "/boards", `{"name":"B"}`, 201, &f.board)
	a.call(f.owner, f.org, "POST", "/boards/"+f.board.ID.String()+"/lists", `{"name":"L"}`, 201, &list)
	a.call(f.owner, f.org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"Tarea"}`, 201, &f.card)
	return f
}

// day returns the calendar day (UTC) that is offset days from the fixture's now, as a due date.
func (f *reminderFixture) day(offset int) string {
	return f.now.AddDate(0, 0, offset).Format("2006-01-02")
}

func (f *reminderFixture) setDue(due string, done bool) {
	f.a.call(f.owner, f.org, "PUT", "/cards/"+f.card.ID.String()+"/due", fmt.Sprintf(`{"due_date":%q,"done":%t}`, due, done), 204, nil)
}

func (f *reminderFixture) assign(users ...uuid.UUID) {
	ids := ""
	for i, u := range users {
		if i > 0 {
			ids += ","
		}
		ids += `"` + u.String() + `"`
	}
	f.a.call(f.owner, f.org, "PUT", "/cards/"+f.card.ID.String()+"/assignees", `{"user_ids":[`+ids+`]}`, 204, nil)
}

// mustRun runs the reminders and checks that exactly the users in want were notified, in order.
func (f *reminderFixture) mustRun(want ...uuid.UUID) {
	f.t.Helper()
	f.n.reset()
	if err := f.run(f.now); err != nil {
		f.t.Fatal(err)
	}
	if len(f.n.sent) != len(want) {
		f.t.Fatalf("notified = %+v, want %d notice(s)", f.n.sent, len(want))
	}
	for i, u := range want {
		if f.n.sent[i].user != u {
			f.t.Fatalf("notice %d went to %s, want %s", i, f.n.sent[i].user, u)
		}
	}
}

func TestDueReminderNotifiesAssigneesOnceAndOnlyWhenVisible(t *testing.T) {
	n := &fakeNotifier{}
	f := newReminderFixture(t, n)
	alice, bob := f.a.person(f.org, "member"), f.a.person(f.org, "member")
	f.assign(alice, bob)
	f.setDue(f.day(0), false)
	// Bob leaves the organization: he can no longer see the board.
	f.a.exec(`DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`, f.org, bob)

	f.mustRun(alice)
	s := f.n.sent[0]
	wantMessage := "Vence el " + f.day(0) + " la tarjeta «Tarea»"
	if s.kind != "kanban.due" || s.message != wantMessage || s.link != fmt.Sprintf("/kanban/%s?card=%s", f.board.ID, f.card.ID) {
		t.Fatalf("notice = %+v", s)
	}

	// Running again does not repeat the reminder.
	f.mustRun()
}

func TestDueReminderIsSentAgainOnlyForANewDueDate(t *testing.T) {
	n := &fakeNotifier{}
	f := newReminderFixture(t, n)
	alice := f.a.person(f.org, "member")
	f.assign(alice)

	f.setDue(f.day(0), false)
	f.mustRun(alice)

	// A new due date in the window is a new reminder.
	f.setDue(f.day(1), false)
	f.mustRun(alice)

	// Due in two days is outside the window: nothing is sent.
	f.setDue(f.day(2), false)
	f.mustRun()

	// Back to the date already reminded: it is not a new due date.
	f.setDue(f.day(1), false)
	f.mustRun()
}

func TestDueReminderOnlyForCardsInTheWindowOrPassed(t *testing.T) {
	n := &fakeNotifier{}
	f := newReminderFixture(t, n)
	alice := f.a.person(f.org, "member")
	f.assign(alice)

	f.mustRun() // no due date
	f.setDue(f.day(2), false)
	f.mustRun()
	f.setDue(f.day(-3), false)
	f.mustRun(alice) // a date already passed is reminded too
}

func TestDueReminderSkipsDoneCards(t *testing.T) {
	n := &fakeNotifier{}
	f := newReminderFixture(t, n)
	alice := f.a.person(f.org, "member")
	f.assign(alice)

	f.setDue(f.day(0), true)
	f.mustRun()

	// Reopening the card makes it due for a reminder again.
	f.setDue(f.day(0), false)
	f.mustRun(alice)
}

func TestDueReminderSkipsArchivedCardsAndBoards(t *testing.T) {
	n := &fakeNotifier{}
	f := newReminderFixture(t, n)
	alice := f.a.person(f.org, "member")
	f.assign(alice)
	f.setDue(f.day(0), false)

	f.a.call(f.owner, f.org, "PATCH", "/cards/"+f.card.ID.String(), fmt.Sprintf(`{"archived":true,"version":%d}`, f.card.Version), 200, nil)
	f.mustRun()

	// An archived board sends nothing, even for a card that is open.
	var board, list, card item
	f.a.call(f.owner, f.org, "POST", "/boards", `{"name":"Otro"}`, 201, &board)
	f.a.call(f.owner, f.org, "POST", "/boards/"+board.ID.String()+"/lists", `{"name":"L"}`, 201, &list)
	f.a.call(f.owner, f.org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"Otra"}`, 201, &card)
	f.a.call(f.owner, f.org, "PUT", "/boards/"+board.ID.String()+"/members/"+alice.String(), `{"role":"viewer"}`, 204, nil)
	f.a.call(f.owner, f.org, "PUT", "/cards/"+card.ID.String()+"/assignees", `{"user_ids":["`+alice.String()+`"]}`, 204, nil)
	f.a.call(f.owner, f.org, "PUT", "/cards/"+card.ID.String()+"/due", fmt.Sprintf(`{"due_date":%q,"done":false}`, f.day(0)), 204, nil)
	f.a.call(f.owner, f.org, "PATCH", "/boards/"+board.ID.String(), `{"archived":true,"version":1}`, 200, nil)
	f.mustRun()
}

func TestDueReminderNewAssigneeIsReminded(t *testing.T) {
	n := &fakeNotifier{}
	f := newReminderFixture(t, n)
	alice, carol := f.a.person(f.org, "member"), f.a.person(f.org, "member")
	f.assign(alice)
	f.setDue(f.day(0), false)
	f.mustRun(alice)

	// Carol is put in charge after the reminder: she is reminded, alice is not again.
	f.assign(alice, carol)
	f.mustRun(carol)
}

func TestDueReminderFailureIsNotRetried(t *testing.T) {
	n := &fakeNotifier{err: errors.New("down")}
	f := newReminderFixture(t, n)
	alice := f.a.person(f.org, "member")
	f.assign(alice)
	f.setDue(f.day(0), false)

	f.mustRun(alice)
	// The reminder was recorded before the failed delivery: a later run does not send it again.
	f.mustRun()
}

func TestDueReminderRunStopsWhenCancelled(t *testing.T) {
	n := &fakeNotifier{}
	f := newReminderFixture(t, n)
	alice := f.a.person(f.org, "member")
	f.assign(alice)
	f.setDue(f.day(0), false)

	mod := kanban.NewModule(f.a.db, secret, t.TempDir(), n)
	n.reset()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := mod.Service.SendDueReminders(ctx, f.now); err == nil {
		t.Fatal("a cancelled run reported no error")
	}
	if len(n.sent) != 0 {
		t.Fatalf("notified = %+v, want nobody", n.sent)
	}
}
