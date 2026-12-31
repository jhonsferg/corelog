package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/kanban"
	"github.com/jhonsferg/corelog/platform/authtoken"
	"github.com/jhonsferg/corelog/platform/database/testdb"
	"github.com/jhonsferg/corelog/platform/orgscope"
)

const secret = "test-secret-with-at-least-32-characters"

type api struct {
	t      *testing.T
	db     *sqlx.DB
	router http.Handler
}

func newAPI(t *testing.T) *api {
	t.Helper()
	db := testdb.New(t)
	r := chi.NewRouter()
	r.Use(orgscope.Middleware)
	kanban.NewModule(db, secret, t.TempDir(), nil).Handler.RegisterRoutes(r)
	return &api{t: t, db: db, router: r}
}

func (a *api) exec(query string, args ...any) {
	a.t.Helper()
	if _, err := a.db.Exec(query, args...); err != nil {
		a.t.Fatal(err)
	}
}

func (a *api) organization() uuid.UUID {
	id := uuid.New()
	a.exec(`INSERT INTO organizations (id, slug, name) VALUES ($1, $2, 'Org')`, id, "org-"+strings.ReplaceAll(id.String(), "-", "")[:12])
	return id
}

// person creates a user; with a role, also a member of the organization.
func (a *api) person(org uuid.UUID, role string) uuid.UUID {
	id := uuid.New()
	a.exec(`INSERT INTO users (id, name, display_name, email, password_hash, role) VALUES ($1, 'Test', 'Test', $2, 'x', 'user')`,
		id, id.String()+"@example.test")
	if role != "" {
		a.exec(`INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, $3)`, org, id, role)
	}
	return id
}

// call sends a request and, when out is given, reads the data of the answer into it.
func (a *api) call(user, org uuid.UUID, method, path, body string, want int, out any) {
	a.t.Helper()
	token, err := authtoken.Generate(secret, time.Hour, user, "user")
	if err != nil {
		a.t.Fatal(err)
	}
	req := httptest.NewRequest(method, "/kanban"+path, bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set(orgscope.Header, org.String())
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	if rec.Code != want {
		a.t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, want, rec.Body)
	}
	if out != nil {
		envelope := struct{ Data any }{Data: out}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			a.t.Fatal(err)
		}
	}
}

type item struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Title   string    `json:"title"`
	Role    string    `json:"role"`
	Version int       `json:"version"`
	Lists   []item    `json:"lists"`
	Cards   []item    `json:"cards"`
}

func titles(cards []item) string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.Title
	}
	return strings.Join(out, ",")
}

func TestBoardListsAndCards(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	owner := a.person(org, "member")

	var board, todo, done, first, second, third item
	a.call(owner, org, "POST", "/boards", `{"name":" Ventas "}`, 201, &board)
	if board.Name != "Ventas" || board.Role != "owner" {
		t.Fatalf("board = %+v", board)
	}
	base := "/boards/" + board.ID.String()
	a.call(owner, org, "POST", base+"/lists", `{"name":"Pendiente"}`, 201, &todo)
	a.call(owner, org, "POST", base+"/lists", `{"name":"Hecho"}`, 201, &done)
	cards := "/lists/" + todo.ID.String() + "/cards"
	a.call(owner, org, "POST", cards, `{"title":"a"}`, 201, &first)
	a.call(owner, org, "POST", cards, `{"title":"b"}`, 201, &second)
	a.call(owner, org, "POST", cards, `{"title":"c"}`, 201, &third)

	// c goes first, a goes after b, then b moves to the other list.
	move := func(card, list uuid.UUID, after string) {
		a.call(owner, org, "POST", "/cards/"+card.String()+"/move", `{"list_id":"`+list.String()+`","after_id":`+after+`}`, 200, nil)
	}
	move(third.ID, todo.ID, "null")
	move(first.ID, todo.ID, `"`+second.ID.String()+`"`)
	a.call(owner, org, "GET", base, "", 200, &board)
	if got := titles(board.Lists[0].Cards); got != "c,b,a" {
		t.Fatalf("order = %s", got)
	}
	move(second.ID, done.ID, "null")
	a.call(owner, org, "POST", "/lists/"+done.ID.String()+"/move", `{"after_id":null}`, 200, nil)
	a.call(owner, org, "GET", base, "", 200, &board)
	if board.Lists[0].Name != "Hecho" || titles(board.Lists[0].Cards) != "b" || titles(board.Lists[1].Cards) != "c,a" {
		t.Fatalf("board = %+v", board.Lists)
	}

	card := "/cards/" + first.ID.String()
	a.call(owner, org, "PATCH", card, `{"title":"A","description":"detalle","version":1}`, 200, &first)
	a.call(owner, org, "PATCH", card, `{"title":"tarde","version":1}`, 409, nil)
	a.call(owner, org, "PATCH", card, `{"archived":true,"version":2}`, 200, nil)
	a.call(owner, org, "GET", base, "", 200, &board)
	if got := titles(board.Lists[1].Cards); got != "c" {
		t.Fatalf("archived card still listed: %s", got)
	}
	a.call(owner, org, "GET", card, "", 200, nil)
	a.call(owner, org, "DELETE", card, "", 204, nil)
	a.call(owner, org, "GET", card, "", 404, nil)

	a.call(owner, org, "PATCH", "/lists/"+todo.ID.String(), `{"name":"Por hacer","archived":true}`, 200, nil)
	a.call(owner, org, "POST", cards, `{"title":"d"}`, 409, nil)
	a.call(owner, org, "POST", cards, `{"title":" "}`, 422, nil)
	a.call(owner, org, "POST", cards, `{"other":1}`, 422, nil)

	a.call(owner, org, "PATCH", base, `{"archived":true,"version":1}`, 200, nil)
	a.call(owner, org, "POST", base+"/lists", `{"name":"x"}`, 409, nil)
	var boards []item
	a.call(owner, org, "GET", "/boards", "", 200, &boards)
	if len(boards) != 0 {
		t.Fatalf("archived board listed: %+v", boards)
	}
	a.call(owner, org, "DELETE", base, "", 204, nil)
	a.call(owner, org, "GET", base, "", 404, nil)
}

func TestLongRunOfMovesKeepsOrder(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	owner := a.person(org, "member")
	var board, list, x, y, z item
	a.call(owner, org, "POST", "/boards", `{"name":"B"}`, 201, &board)
	a.call(owner, org, "POST", "/boards/"+board.ID.String()+"/lists", `{"name":"L"}`, 201, &list)
	cards := "/lists/" + list.ID.String() + "/cards"
	a.call(owner, org, "POST", cards, `{"title":"x"}`, 201, &x)
	a.call(owner, org, "POST", cards, `{"title":"y"}`, 201, &y)
	a.call(owner, org, "POST", cards, `{"title":"z"}`, 201, &z)
	// Moving y and z in turns right after x makes the ranks grow until they are spread again.
	for i := range 250 {
		moved := y
		if i%2 == 0 {
			moved = z
		}
		a.call(owner, org, "POST", "/cards/"+moved.ID.String()+"/move",
			`{"list_id":"`+list.ID.String()+`","after_id":"`+x.ID.String()+`"}`, 200, nil)
	}
	a.call(owner, org, "GET", "/boards/"+board.ID.String(), "", 200, &board)
	if got := titles(board.Lists[0].Cards); got != "x,y,z" {
		t.Fatalf("order = %s", got)
	}
	var longest int
	if err := a.db.Get(&longest, `SELECT MAX(length(rank)) FROM kanban_cards`); err != nil || longest > 40 {
		t.Fatalf("longest rank = %d (%v)", longest, err)
	}
}

func TestAccess(t *testing.T) {
	a := newAPI(t)
	org, otherOrg := a.organization(), a.organization()
	owner, member := a.person(org, "member"), a.person(org, "member")
	admin, guest := a.person(org, "admin"), a.person(org, "guest")
	outsider := a.person(otherOrg, "owner")

	var board, list, card item
	a.call(owner, org, "POST", "/boards", `{"name":"Equipo"}`, 201, &board)
	base := "/boards/" + board.ID.String()
	a.call(owner, org, "POST", base+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"t"}`, 201, &card)

	a.call(guest, org, "POST", "/boards", `{"name":"no"}`, 403, nil)
	a.call(outsider, org, "POST", "/boards", `{"name":"no"}`, 403, nil)
	a.call(guest, org, "GET", base, "", 404, nil)
	a.call(outsider, otherOrg, "GET", base, "", 404, nil)
	a.call(outsider, org, "GET", "/cards/"+card.ID.String(), "", 404, nil)
	// The same person does not see the board while working in another organization.
	a.call(owner, otherOrg, "GET", base, "", 404, nil)

	a.call(member, org, "GET", base, "", 200, nil)
	a.call(member, org, "POST", base+"/lists", `{"name":"x"}`, 403, nil)
	a.call(member, org, "PATCH", "/cards/"+card.ID.String(), `{"title":"x","version":1}`, 403, nil)

	member1 := base + "/members/" + member.String()
	a.call(owner, org, "PUT", member1, `{"role":"editor"}`, 204, nil)
	a.call(member, org, "POST", base+"/lists", `{"name":"x"}`, 201, nil)
	a.call(member, org, "PUT", member1, `{"role":"owner"}`, 403, nil)
	a.call(owner, org, "PUT", base+"/members/"+outsider.String(), `{"role":"viewer"}`, 422, nil)
	a.call(owner, org, "PUT", member1, `{"role":"boss"}`, 422, nil)

	ownerPath := base + "/members/" + owner.String()
	a.call(owner, org, "DELETE", ownerPath, "", 409, nil)
	a.call(owner, org, "PUT", ownerPath, `{"role":"viewer"}`, 409, nil)

	// A private board is only for its members, whatever the organization role.
	a.call(owner, org, "PATCH", base, `{"visibility":"private","version":1}`, 200, nil)
	a.call(admin, org, "GET", base, "", 404, nil)
	var boards []item
	a.call(admin, org, "GET", "/boards", "", 200, &boards)
	if len(boards) != 0 {
		t.Fatalf("private board listed to an admin: %+v", boards)
	}
	a.call(member, org, "GET", "/boards", "", 200, &boards)
	if len(boards) != 1 || boards[0].Role != "editor" {
		t.Fatalf("member boards = %+v", boards)
	}
	var members []struct {
		UserID uuid.UUID `json:"user_id"`
	}
	a.call(member, org, "GET", base+"/members", "", 200, &members)
	if len(members) != 2 {
		t.Fatalf("members = %+v", members)
	}
	a.call(owner, org, "DELETE", member1, "", 204, nil)
	a.call(owner, org, "DELETE", member1, "", 404, nil)
	a.call(member, org, "GET", base, "", 404, nil)
}
