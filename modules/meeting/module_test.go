package meeting_test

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

	"github.com/jhonsferg/corelog/modules/meeting"
	"github.com/jhonsferg/corelog/modules/meeting/adapter/out/mediafake"
	"github.com/jhonsferg/corelog/platform/authtoken"
	"github.com/jhonsferg/corelog/platform/database/testdb"
	"github.com/jhonsferg/corelog/platform/orgscope"
)

const secret = "test-secret-with-at-least-32-characters"

// api drives the module over HTTP, as the monolith mounts it: the organization scope middleware, then the routes.
type api struct {
	t      *testing.T
	db     *sqlx.DB
	router http.Handler
}

func newAPI(t *testing.T, cfg meeting.Config, opts meeting.Options) *api {
	t.Helper()
	db := testdb.New(t)
	mod, err := meeting.NewModule(db, secret, cfg, opts)
	if err != nil {
		t.Fatalf("new module: %v", err)
	}
	r := chi.NewRouter()
	r.Use(orgscope.Middleware)
	mod.RegisterRoutes(r)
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
	a.exec(`INSERT INTO organizations (id, slug, name) VALUES ($1, $2, 'Org')`, id,
		"org-"+strings.ReplaceAll(id.String(), "-", "")[:12])
	return id
}

// person creates a user; with a role, also a member of the organization.
func (a *api) person(org uuid.UUID, role string) uuid.UUID {
	id := uuid.New()
	a.exec(`INSERT INTO users (id, name, display_name, email, password_hash, role) VALUES ($1, 'Persona', 'Persona', $2, 'x', 'user')`,
		id, id.String()+"@example.test")
	if role != "" {
		a.exec(`INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, $3)`, org, id, role)
	}
	return id
}

// send makes one request. user is the caller (uuid.Nil for none); org is sent as the active organization when set.
func (a *api) send(user, org uuid.UUID, method, path, body string, headers map[string]string) (int, []byte) {
	a.t.Helper()
	req := httptest.NewRequest(method, "/meetings"+path, bytes.NewBufferString(body))
	if user != uuid.Nil {
		token, err := authtoken.Generate(secret, time.Hour, user, "user")
		if err != nil {
			a.t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if org != uuid.Nil {
		req.Header.Set(orgscope.Header, org.String())
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

// call sends a request, requires the status, and decodes the data of the answer into out when given.
func (a *api) call(user, org uuid.UUID, method, path, body string, want int, out any) {
	a.t.Helper()
	code, raw := a.send(user, org, method, path, body, nil)
	if code != want {
		a.t.Fatalf("%s %s = %d, want %d: %s", method, path, code, want, raw)
	}
	if out != nil {
		envelope := struct {
			Data any `json:"data"`
		}{Data: out}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			a.t.Fatalf("decode %s: %v: %s", path, err, raw)
		}
	}
}

type roomBody struct {
	Slug   string `json:"slug"`
	Status string `json:"status"`
}

type joinBody struct {
	Status        string    `json:"status"`
	RequestID     uuid.UUID `json:"request_id"`
	LobbyTicket   string    `json:"lobby_ticket"`
	Token         string    `json:"token"`
	ParticipantID uuid.UUID `json:"participant_id"`
}

type participantBody struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Role string    `json:"role"`
}

func TestMediaEndpointsAnswer503WithoutConfig(t *testing.T) {
	a := newAPI(t, meeting.Config{}, meeting.Options{PublicURL: "https://app.example.test"})
	org := a.organization()
	host := a.person(org, "member")

	var room roomBody
	a.call(host, org, "POST", "/", `{"organization_id":"`+org.String()+`","kind":"persistent","title":"Diario"}`, 201, &room)

	// Without media, the join and the participant list answer 503 with the Spanish message of the module.
	for _, call := range []struct{ method, path string }{
		{"POST", "/" + room.Slug + "/join"},
		{"GET", "/" + room.Slug + "/participants"},
	} {
		code, raw := a.send(host, org, call.method, call.path, "", nil)
		if code != http.StatusServiceUnavailable {
			t.Fatalf("%s %s = %d, want 503: %s", call.method, call.path, code, raw)
		}
		if !strings.Contains(string(raw), "meeting.media_unavailable") ||
			!strings.Contains(string(raw), "no está configurado") {
			t.Fatalf("%s %s body = %s", call.method, call.path, raw)
		}
	}

	// Everything that does not need media keeps working.
	var pre struct {
		Title string `json:"title"`
	}
	a.call(uuid.Nil, uuid.Nil, "GET", "/"+room.Slug, "", 200, &pre)
	if pre.Title != "Diario" {
		t.Fatalf("preflight title = %q", pre.Title)
	}
	a.call(host, org, "POST", "/"+room.Slug+"/lock", "", 204, nil)
	a.call(host, org, "POST", "/"+room.Slug+"/unlock", "", 204, nil)
}

func TestRoomsAreHiddenFromOtherOrganizations(t *testing.T) {
	media := mediafake.New("wss://media.test.invalid")
	a := newAPI(t, meeting.Config{}, meeting.Options{PublicURL: "https://app.example.test", Media: media})
	orgA := a.organization()
	orgB := a.organization()
	ana := a.person(orgA, "owner")
	bruno := a.person(orgB, "owner")

	var room roomBody
	a.call(ana, orgA, "POST", "/", `{"organization_id":"`+orgA.String()+`","kind":"persistent","title":"Privada"}`, 201, &room)

	// A member of another organization cannot create rooms in this one.
	a.call(bruno, orgB, "POST", "/", `{"organization_id":"`+orgA.String()+`","kind":"instant","title":"Intrusa"}`, 403, nil)

	// The room is invisible to the other organization: the authenticated routes answer not found.
	a.call(bruno, uuid.Nil, "POST", "/"+room.Slug+"/join", "", 404, nil)
	a.call(bruno, uuid.Nil, "GET", "/"+room.Slug+"/participants", "", 404, nil)
	a.call(bruno, uuid.Nil, "POST", "/"+room.Slug+"/lock", "", 404, nil)
	a.call(bruno, uuid.Nil, "POST", "/"+room.Slug+"/end", "", 404, nil)

	// Sending the active organization of the other tenant does not help either.
	a.call(bruno, orgB, "POST", "/"+room.Slug+"/join", "", 404, nil)

	// The owner's organization still sees it.
	var joined joinBody
	a.call(ana, orgA, "POST", "/"+room.Slug+"/join", "", 200, &joined)
	if joined.Status != "joined" || joined.Token == "" {
		t.Fatalf("owner join = %+v", joined)
	}
}

func TestLobbyTicketsAndModerationOverHTTP(t *testing.T) {
	a := newAPI(t, meeting.Config{}, meeting.Options{Media: mediafake.New("wss://media.test.invalid")})
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	late := a.person(org, "member")

	var room roomBody
	a.call(host, org, "POST", "/", `{"organization_id":"`+org.String()+`","kind":"persistent","title":"Equipo","lobby_policy":"everyone_waits"}`, 201, &room)
	base := "/" + room.Slug

	// The host goes straight in; the member waits in the lobby.
	var hostJoin joinBody
	a.call(host, org, "POST", base+"/join", "", 200, &hostJoin)
	var waiting joinBody
	a.call(member, org, "POST", base+"/join", "", 202, &waiting)
	if waiting.Status != "pending" || waiting.LobbyTicket == "" {
		t.Fatalf("member join = %+v", waiting)
	}

	// The host admits; the ticket exchanges once for a token and is then spent.
	a.call(host, org, "POST", base+"/lobby/"+waiting.RequestID.String()+"/admit", "", 204, nil)
	ticket := `{"lobby_ticket":"` + waiting.LobbyTicket + `"}`
	var admitted joinBody
	a.call(uuid.Nil, uuid.Nil, "POST", base+"/lobby/join", ticket, 200, &admitted)
	if admitted.Status != "joined" || admitted.Token == "" {
		t.Fatalf("lobby join = %+v", admitted)
	}
	a.call(uuid.Nil, uuid.Nil, "POST", base+"/lobby/join", ticket, 403, nil)

	// The host sees both people, and promotes the member to cohost.
	var people []participantBody
	a.call(host, org, "GET", base+"/participants", "", 200, &people)
	if len(people) != 2 {
		t.Fatalf("participants = %+v", people)
	}
	a.call(host, org, "PUT", base+"/participants/"+admitted.ParticipantID.String()+"/role", `{"role":"cohost"}`, 204, nil)

	// A link visitor knocks, and the member (now cohost) is not allowed to end the meeting.
	var knock struct {
		RequestID   uuid.UUID `json:"request_id"`
		LobbyTicket string    `json:"lobby_ticket"`
		Status      string    `json:"status"`
	}
	a.call(uuid.Nil, uuid.Nil, "POST", base+"/knock", `{"name":"Invitada"}`, 202, &knock)
	if knock.Status != "pending" {
		t.Fatalf("knock = %+v", knock)
	}
	a.call(member, org, "POST", base+"/end", "", 403, nil)

	// The host denies the visitor, who sees the decision on her ticket.
	a.call(host, org, "POST", base+"/lobby/"+knock.RequestID.String()+"/deny", "", 204, nil)
	var status struct {
		Status string `json:"status"`
	}
	code, raw := a.send(uuid.Nil, uuid.Nil, "GET", base+"/lobby", "", map[string]string{"X-Lobby-Ticket": knock.LobbyTicket})
	if code != http.StatusOK || !strings.Contains(string(raw), `"status":"denied"`) {
		t.Fatalf("lobby status = %d %s (%+v)", code, raw, status)
	}

	// Locking keeps members out until the host unlocks; then the host ends the meeting for everyone.
	a.call(host, org, "POST", base+"/lock", "", 204, nil)
	a.call(late, org, "POST", base+"/join", "", 409, nil)
	a.call(host, org, "POST", base+"/unlock", "", 204, nil)
	a.call(host, org, "POST", base+"/end", "", 204, nil)
	a.call(host, org, "POST", base+"/end", "", 409, nil)
}

func TestNewModuleRejectsPartialMediaConfig(t *testing.T) {
	cases := []meeting.Config{
		{URL: "https://media.example.test"},
		{URL: "https://media.example.test", APIKey: "key"},
		{APIKey: "key", APISecret: "secret-value"},
		{URL: "ftp://media.example.test", APIKey: "key", APISecret: "secret-value"},
	}
	for i, cfg := range cases {
		if _, err := meeting.NewModule(nil, secret, cfg, meeting.Options{}); err == nil {
			t.Errorf("case %d: partial or invalid media config accepted", i)
		}
	}
}
