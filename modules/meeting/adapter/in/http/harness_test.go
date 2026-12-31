package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

const (
	testSecret = "test-secret-with-at-least-32-characters"
	publicURL  = "https://app.example.test"
)

// api drives the module over HTTP, as the monolith mounts it: the organization scope middleware, then the routes.
type api struct {
	t      *testing.T
	db     *sqlx.DB
	router http.Handler
	media  *mediafake.Provider
}

// withMedia returns options that run the module with the in-memory media provider.
func withMedia() meeting.Options {
	return meeting.Options{PublicURL: publicURL, Media: mediafake.New("wss://media.test.invalid")}
}

// newAPI builds the module on a fresh migrated database and mounts its routes under /meetings.
func newAPI(t *testing.T, opts meeting.Options) *api {
	t.Helper()
	db := testdb.New(t)
	mod, err := meeting.NewModule(db, testSecret, meeting.Config{}, opts)
	if err != nil {
		t.Fatalf("new module: %v", err)
	}
	r := chi.NewRouter()
	r.Use(orgscope.Middleware)
	mod.RegisterRoutes(r)
	media, _ := opts.Media.(*mediafake.Provider)
	return &api{t: t, db: db, router: r, media: media}
}

func (a *api) organization() uuid.UUID {
	a.t.Helper()
	id := uuid.New()
	slug := "org-" + id.String()[:12]
	if _, err := a.db.Exec(`INSERT INTO organizations (id, slug, name) VALUES ($1, $2, 'Org')`, id, slug); err != nil {
		a.t.Fatal(err)
	}
	return id
}

// person creates a user; with a role, also a member of the organization.
func (a *api) person(org uuid.UUID, role string) uuid.UUID {
	a.t.Helper()
	id := uuid.New()
	if _, err := a.db.Exec(`INSERT INTO users (id, name, display_name, email, password_hash, role)
		VALUES ($1, 'Persona', 'Persona', $2, 'x', 'user')`, id, id.String()+"@example.test"); err != nil {
		a.t.Fatal(err)
	}
	if role != "" {
		if _, err := a.db.Exec(`INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, $3)`,
			org, id, role); err != nil {
			a.t.Fatal(err)
		}
	}
	return id
}

// send makes one request under /meetings. user is the caller (uuid.Nil for an anonymous request) and org the active
// organization (uuid.Nil for none). headers are set last, so a test can send its own Authorization.
func (a *api) send(user, org uuid.UUID, method, path, body string, headers map[string]string) (int, []byte) {
	a.t.Helper()
	req := httptest.NewRequest(method, "/meetings"+path, bytes.NewBufferString(body))
	if user != uuid.Nil {
		token, err := authtoken.Generate(testSecret, time.Hour, user, "user")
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

// expect sends a request, requires the status, and decodes the data member of the answer into out when out is set.
// It returns the raw body for further assertions.
func (a *api) expect(user, org uuid.UUID, method, path, body string, want int, out any) []byte {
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
	return raw
}

// errorCode returns the machine code of an error answer.
func (a *api) errorCode(raw []byte) string {
	a.t.Helper()
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		a.t.Fatalf("decode error answer: %v: %s", err, raw)
	}
	return env.Error.Code
}

// newRoom creates a persistent room titled "Sala" for user in org. extra holds more JSON members, without braces.
func (a *api) newRoom(user, org uuid.UUID, extra string) roomBody {
	a.t.Helper()
	body := `{"organization_id":"` + org.String() + `","kind":"persistent","title":"Sala"`
	if extra != "" {
		body += "," + extra
	}
	body += "}"
	var room roomBody
	a.expect(user, org, "POST", "/", body, http.StatusCreated, &room)
	return room
}

type roomBody struct {
	ID              uuid.UUID `json:"id"`
	Slug            string    `json:"slug"`
	Kind            string    `json:"kind"`
	Title           string    `json:"title"`
	Status          string    `json:"status"`
	JoinURL         string    `json:"join_url"`
	LobbyPolicy     string    `json:"lobby_policy"`
	GuestPolicy     string    `json:"guest_policy"`
	Locked          bool      `json:"locked"`
	HasPasscode     bool      `json:"has_passcode"`
	MaxParticipants int       `json:"max_participants"`
}

type joinBody struct {
	Status        string    `json:"status"`
	RequestID     uuid.UUID `json:"request_id"`
	LobbyTicket   string    `json:"lobby_ticket"`
	WSURL         string    `json:"ws_url"`
	Token         string    `json:"token"`
	ParticipantID uuid.UUID `json:"participant_id"`
}

type participantBody struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	IsGuest   bool      `json:"is_guest"`
	Connected bool      `json:"connected"`
}

func TestCreateRoomAnswersWithTheRoomAndItsPublicView(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")

	room := a.newRoom(host, org, `"lobby_policy":"everyone_waits","guest_policy":"link","passcode":"1234","max_participants":5`)
	if room.Slug == "" || room.Status != "open" || room.Title != "Sala" || room.Kind != "persistent" {
		t.Fatalf("created room = %+v", room)
	}
	if !room.HasPasscode || room.LobbyPolicy != "everyone_waits" || room.GuestPolicy != "link" || room.MaxParticipants != 5 {
		t.Fatalf("room settings = %+v", room)
	}
	if room.JoinURL != publicURL+"/m/"+room.Slug {
		t.Fatalf("join url = %q", room.JoinURL)
	}

	// The public preflight shows what a visitor needs to know and nothing about the organization.
	var pre struct {
		Title            string `json:"title"`
		Kind             string `json:"kind"`
		Status           string `json:"status"`
		RequiresLogin    bool   `json:"requires_login"`
		RequiresPasscode bool   `json:"requires_passcode"`
		AcceptsGuests    bool   `json:"accepts_guests"`
		LobbyRequired    bool   `json:"lobby_required"`
		OrganizationID   string `json:"organization_id"`
	}
	a.expect(uuid.Nil, uuid.Nil, "GET", "/"+room.Slug, "", http.StatusOK, &pre)
	if pre.Title != "Sala" || pre.Status != "open" || pre.RequiresLogin || !pre.RequiresPasscode ||
		!pre.AcceptsGuests || !pre.LobbyRequired {
		t.Fatalf("preflight = %+v", pre)
	}
	if pre.OrganizationID != "" {
		t.Fatalf("preflight leaks the organization: %+v", pre)
	}
}

func TestPreflightAnswersNotFoundForUnknownOrMalformedSlugs(t *testing.T) {
	a := newAPI(t, withMedia())
	for _, slug := range []string{"no-such-room", "NO_VALID!", "%20"} {
		code, raw := a.send(uuid.Nil, uuid.Nil, "GET", "/"+slug, "", nil)
		if code != http.StatusNotFound || a.errorCode(raw) != "meeting.not_found" {
			t.Fatalf("preflight %q = %d %s, want 404 meeting.not_found", slug, code, raw)
		}
	}
}
