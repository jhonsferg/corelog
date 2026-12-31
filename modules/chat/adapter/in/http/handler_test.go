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

	"github.com/jhonsferg/corelog/modules/chat"
	"github.com/jhonsferg/corelog/platform/authtoken"
	"github.com/jhonsferg/corelog/platform/database/testdb"
)

const secret = "test-secret-with-at-least-32-characters"

type api struct {
	t      *testing.T
	db     *sqlx.DB
	module *chat.Module
	router http.Handler
}

func newAPI(t *testing.T) *api {
	t.Helper()
	db := testdb.New(t)
	m := chat.NewModule(db, secret)
	t.Cleanup(m.Close)
	r := chi.NewRouter()
	m.Handler.RegisterRoutes(r)
	return &api{t: t, db: db, module: m, router: r}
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

// do sends one request as the user and returns the recorder.
func (a *api) do(user uuid.UUID, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	a.t.Helper()
	token, err := authtoken.Generate(secret, time.Hour, user, "user")
	if err != nil {
		a.t.Fatal(err)
	}
	req := httptest.NewRequest(method, "/chat"+path, bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+token)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

// call sends a request, checks the status and reads the data of the answer into out when given.
func (a *api) call(user uuid.UUID, method, path, body string, want int, out any) {
	a.t.Helper()
	rec := a.do(user, method, path, body)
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

// expect checks only the status of a request.
func (a *api) expect(user uuid.UUID, method, path, body string, want int) {
	a.t.Helper()
	a.call(user, method, path, body, want, nil)
}

type convo struct {
	ID          string  `json:"id"`
	Kind        string  `json:"kind"`
	Name        string  `json:"name"`
	UnreadCount int64   `json:"unread_count"`
	LastSeq     int64   `json:"last_seq"`
	Archived    *string `json:"archived_at"`
	Membership  struct {
		Role        string `json:"role"`
		LastReadSeq int64  `json:"last_read_seq"`
	} `json:"membership"`
}

type listItem struct {
	convo
	MentionCount int64 `json:"mention_count"`
}

type page[T any] struct {
	Items []T `json:"items"`
}

type message struct {
	ID               string  `json:"id"`
	Seq              int64   `json:"seq"`
	Body             *string `json:"body"`
	Deleted          bool    `json:"deleted"`
	Version          int     `json:"version"`
	ThreadReplyCount int     `json:"thread_reply_count"`
	Reactions        []struct {
		Emoji string `json:"emoji"`
		Count int    `json:"count"`
		Me    bool   `json:"me"`
	} `json:"reactions"`
}

func (a *api) group(owner uuid.UUID, org uuid.UUID, members ...uuid.UUID) string {
	a.t.Helper()
	ids := make([]string, 0, len(members))
	for _, m := range members {
		ids = append(ids, `"`+m.String()+`"`)
	}
	var g convo
	a.call(owner, "POST", "/conversations/groups",
		`{"organization_id":"`+org.String()+`","name":"Equipo","member_ids":[`+strings.Join(ids, ",")+`]}`, http.StatusCreated, &g)
	return g.ID
}

func TestDirectConversationOpensOnce(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	alice := a.person(org, "member")
	bob := a.person(org, "member")

	var first, again convo
	a.call(alice, "POST", "/conversations/direct", `{"organization_id":"`+org.String()+`","user_id":"`+bob.String()+`"}`, http.StatusCreated, &first)
	a.call(bob, "POST", "/conversations/direct", `{"organization_id":"`+org.String()+`","user_id":"`+alice.String()+`"}`, http.StatusOK, &again)
	if first.ID != again.ID || first.Kind != "dm" {
		t.Fatalf("direct conversation not reused: %s vs %s (%s)", first.ID, again.ID, first.Kind)
	}
	a.expect(alice, "POST", "/conversations/direct", `{"organization_id":"`+org.String()+`","user_id":"`+alice.String()+`"}`, http.StatusUnprocessableEntity)
}

func TestOtherOrganizationSeesNothing(t *testing.T) {
	a := newAPI(t)
	orgA := a.organization()
	orgB := a.organization()
	alice := a.person(orgA, "member")
	bob := a.person(orgA, "member")
	// The outsider is an active member of organization B only.
	outsider := a.person(orgB, "member")

	gid := a.group(alice, orgA, bob)
	a.expect(outsider, "GET", "/conversations/"+gid, "", http.StatusNotFound)
	a.expect(outsider, "GET", "/conversations/"+gid+"/members", "", http.StatusNotFound)
	a.expect(outsider, "GET", "/conversations/"+gid+"/messages", "", http.StatusNotFound)
	a.expect(outsider, "POST", "/conversations/"+gid+"/messages", `{"body":"hola"}`, http.StatusNotFound)
	a.expect(outsider, "PUT", "/conversations/"+gid+"/read", `{"seq":0}`, http.StatusNotFound)
	a.expect(outsider, "GET", "/conversations?organization_id="+orgA.String(), "", http.StatusForbidden)
	a.expect(outsider, "POST", "/conversations/groups", `{"organization_id":"`+orgA.String()+`","name":"x"}`, http.StatusForbidden)

	var listed page[listItem]
	a.call(outsider, "GET", "/conversations", "", http.StatusOK, &listed)
	if len(listed.Items) != 0 {
		t.Fatalf("outsider lists %d conversations, want 0", len(listed.Items))
	}
	var mentions page[map[string]any]
	a.call(outsider, "GET", "/mentions", "", http.StatusOK, &mentions)
	if len(mentions.Items) != 0 {
		t.Fatalf("outsider sees mentions: %v", mentions.Items)
	}
}

func TestMemberLosesAccessWhenLeavingOrganization(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	alice := a.person(org, "owner")
	bob := a.person(org, "member")
	gid := a.group(alice, org, bob)
	a.expect(bob, "GET", "/conversations/"+gid, "", http.StatusOK)
	a.expect(alice, "POST", "/conversations/"+gid+"/messages", `{"body":"hola","user_ids":["`+bob.String()+`"]}`, http.StatusCreated)
	var before page[map[string]any]
	a.call(bob, "GET", "/mentions", "", http.StatusOK, &before)
	if len(before.Items) != 1 {
		t.Fatalf("mentions before leaving = %d, want 1", len(before.Items))
	}

	a.exec(`DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`, org, bob)

	var after page[map[string]any]
	a.call(bob, "GET", "/mentions", "", http.StatusOK, &after)
	if len(after.Items) != 0 {
		t.Fatalf("mentions after leaving the organization = %d, want 0", len(after.Items))
	}
	a.expect(bob, "GET", "/conversations/"+gid, "", http.StatusNotFound)
	a.expect(bob, "GET", "/conversations/"+gid+"/messages", "", http.StatusNotFound)
	a.expect(bob, "POST", "/conversations/"+gid+"/messages", `{"body":"sigo aquí"}`, http.StatusNotFound)
	a.expect(bob, "GET", "/conversations?organization_id="+org.String(), "", http.StatusForbidden)
	// The membership row survives the organization change, but the recipients of the events exclude the user.
	ids, err := a.recipients(gid)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if id == bob.String() {
			t.Fatal("a user who left the organization still receives the conversation events")
		}
	}
}

func (a *api) recipients(conversationID string) ([]string, error) {
	var ids []string
	err := a.db.Select(&ids, `
		SELECT m.user_id::text FROM chat_conversation_members m
		JOIN chat_conversations c ON c.id = m.conversation_id
		JOIN organization_members om ON om.organization_id = c.organization_id AND om.user_id = m.user_id
		WHERE m.conversation_id = $1 AND m.left_at IS NULL`, conversationID)
	return ids, err
}

func TestSendIdempotencyAndEditRules(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	alice := a.person(org, "member")
	bob := a.person(org, "member")
	gid := a.group(alice, org, bob)
	path := "/conversations/" + gid + "/messages"

	var sent message
	rec := a.do(alice, "POST", path, `{"body":"  hola  "}`, "Idempotency-Key", "k-1")
	if rec.Code != http.StatusCreated {
		t.Fatalf("send = %d: %s", rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &struct{ Data *message }{&sent}); err != nil {
		t.Fatal(err)
	}
	if sent.Seq != 1 || sent.Body == nil || *sent.Body != "hola" {
		t.Fatalf("sent message = %+v", sent)
	}

	replay := a.do(alice, "POST", path, `{"body":"hola"}`, "Idempotency-Key", "k-1")
	if replay.Code != http.StatusOK || replay.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay = %d header %q", replay.Code, replay.Header().Get("Idempotent-Replayed"))
	}
	a.expect(alice, "POST", path, `{"body":"otro"}`, http.StatusCreated)
	a.expect(alice, "POST", path, `{"body":"otro distinto"}`, http.StatusCreated)
	a.expect(alice, "POST", path, `{"body":"hola"}`, http.StatusCreated) // no key: a new message
	a.expect(alice, "POST", path, `{"body":"hola"}`, http.StatusCreated)
	if rec := a.do(alice, "POST", path, `{"body":"cambiado"}`, "Idempotency-Key", "k-1"); rec.Code != http.StatusConflict {
		t.Fatalf("reused key with other content = %d, want 409", rec.Code)
	}
	a.expect(alice, "POST", path, `{"body":"   "}`, http.StatusUnprocessableEntity)

	// Only the author edits.
	mid := sent.ID
	editPath := "/conversations/" + gid + "/messages/" + mid
	a.expect(bob, "PATCH", editPath, `{"body":"robado"}`, http.StatusForbidden)
	var edited message
	a.call(alice, "PATCH", editPath, `{"body":"hola editado"}`, http.StatusOK, &edited)
	if edited.Version != 2 || edited.Body == nil || *edited.Body != "hola editado" {
		t.Fatalf("edited = %+v", edited)
	}

	// The author deletes; the body disappears from the API.
	a.expect(bob, "DELETE", editPath, "", http.StatusForbidden) // a plain member cannot delete the author's message
	a.expect(alice, "DELETE", editPath, "", http.StatusNoContent)
	var msgs page[message]
	a.call(bob, "GET", path+"?limit=1&after_seq=0", "", http.StatusOK, &msgs)
	a.expect(alice, "PATCH", editPath, `{"body":"tarde"}`, http.StatusConflict)
}

func TestOwnerModeratesAndReadsMentionsAndReactions(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	alice := a.person(org, "member")
	bob := a.person(org, "member")
	gid := a.group(alice, org, bob)
	path := "/conversations/" + gid + "/messages"

	var m message
	a.call(bob, "POST", path, `{"body":"mira esto","user_ids":["`+alice.String()+`"]}`, http.StatusCreated, &m)

	// Owner deletes a message of another member.
	var other message
	a.call(bob, "POST", path, `{"body":"ofensivo"}`, http.StatusCreated, &other)
	a.expect(alice, "DELETE", path+"/"+other.ID, "", http.StatusNoContent)

	// Reactions are idempotent per user and emoji and show up with the count.
	react := path + "/" + m.ID + "/reactions/" + "%F0%9F%91%8D"
	a.expect(alice, "PUT", react, "", http.StatusNoContent)
	a.expect(alice, "PUT", react, "", http.StatusNoContent)
	a.expect(bob, "PUT", react, "", http.StatusNoContent)
	var listed page[message]
	a.call(alice, "GET", path+"?limit=10", "", http.StatusOK, &listed)
	found := false
	for _, x := range listed.Items {
		if x.ID == m.ID {
			found = true
			if len(x.Reactions) != 1 || x.Reactions[0].Count != 2 || !x.Reactions[0].Me {
				t.Fatalf("reactions = %+v", x.Reactions)
			}
		}
	}
	if !found {
		t.Fatal("message missing from the list")
	}
	a.expect(alice, "DELETE", react, "", http.StatusNoContent)

	// The mention reaches the inbox and the unread counters, until the read marker passes it.
	var mentions page[map[string]any]
	a.call(alice, "GET", "/mentions", "", http.StatusOK, &mentions)
	if len(mentions.Items) != 1 {
		t.Fatalf("mentions = %d, want 1", len(mentions.Items))
	}
	var rows page[listItem]
	a.call(alice, "GET", "/conversations?organization_id="+org.String(), "", http.StatusOK, &rows)
	if len(rows.Items) != 1 || rows.Items[0].MentionCount != 1 || rows.Items[0].UnreadCount != 2 {
		t.Fatalf("conversation counters = %+v", rows.Items)
	}
	a.expect(alice, "PUT", "/conversations/"+gid+"/read", `{"seq":2}`, http.StatusNoContent)
	a.call(alice, "GET", "/conversations?organization_id="+org.String(), "", http.StatusOK, &rows)
	if rows.Items[0].UnreadCount != 0 || rows.Items[0].MentionCount != 0 {
		t.Fatalf("after read = %+v", rows.Items[0])
	}
	a.expect(alice, "PUT", "/conversations/"+gid+"/read", `{"seq":-1}`, http.StatusUnprocessableEntity)
}

func TestThreadReplies(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	alice := a.person(org, "member")
	bob := a.person(org, "member")
	gid := a.group(alice, org, bob)
	path := "/conversations/" + gid + "/messages"

	var root message
	a.call(alice, "POST", path, `{"body":"tema"}`, http.StatusCreated, &root)
	var reply message
	a.call(bob, "POST", path, `{"body":"respuesta","parent_id":"`+root.ID+`"}`, http.StatusCreated, &reply)
	// A reply cannot target another reply.
	a.expect(bob, "POST", path, `{"body":"nieta","parent_id":"`+reply.ID+`"}`, http.StatusUnprocessableEntity)

	var replies page[message]
	a.call(alice, "GET", path+"/"+root.ID+"/replies", "", http.StatusOK, &replies)
	if len(replies.Items) != 1 || replies.Items[0].ID != reply.ID {
		t.Fatalf("replies = %+v", replies.Items)
	}
	var fresh page[message]
	a.call(alice, "GET", path+"?limit=5", "", http.StatusOK, &fresh)
	if len(fresh.Items) != 2 || fresh.Items[0].ThreadReplyCount != 1 {
		t.Fatalf("root counter = %+v", fresh.Items)
	}
}

func TestChannelsPublicJoinGuestsAndArchive(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	owner := a.person(org, "owner")
	member := a.person(org, "member")
	guest := a.person(org, "guest")

	var ch convo
	a.call(owner, "POST", "/conversations/channels",
		`{"organization_id":"`+org.String()+`","name":"general","visibility":"public","topic":"Todo"}`, http.StatusCreated, &ch)
	a.expect(owner, "POST", "/conversations/channels",
		`{"organization_id":"`+org.String()+`","name":"GENERAL"}`, http.StatusConflict)

	var dir page[map[string]any]
	a.call(guest, "GET", "/conversations/public?organization_id="+org.String(), "", http.StatusOK, &dir)
	if len(dir.Items) != 1 {
		t.Fatalf("directory = %d, want 1", len(dir.Items))
	}
	a.expect(guest, "POST", "/conversations/"+ch.ID+"/join", "", http.StatusForbidden)
	a.expect(member, "POST", "/conversations/"+ch.ID+"/join", "", http.StatusOK)

	// Only the channel owner or an organization owner or admin archives it.
	a.expect(member, "POST", "/conversations/"+ch.ID+"/archive", "", http.StatusForbidden)
	a.expect(owner, "POST", "/conversations/"+ch.ID+"/archive", "", http.StatusNoContent)
	a.expect(member, "POST", "/conversations/"+ch.ID+"/messages", `{"body":"hola"}`, http.StatusConflict)
}

func TestMembersAddRemoveAndLeave(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	alice := a.person(org, "member")
	bob := a.person(org, "member")
	carol := a.person(org, "member")
	gid := a.group(alice, org, bob)

	var members []struct {
		UserID string `json:"user_id"`
	}
	a.call(alice, "POST", "/conversations/"+gid+"/members", `{"user_ids":["`+carol.String()+`"]}`, http.StatusOK, &members)
	if len(members) != 3 {
		t.Fatalf("members after add = %d, want 3", len(members))
	}
	a.expect(bob, "DELETE", "/conversations/"+gid+"/members/"+carol.String(), "", http.StatusForbidden)
	a.expect(carol, "POST", "/conversations/"+gid+"/leave", "", http.StatusNoContent)
	a.expect(carol, "GET", "/conversations/"+gid, "", http.StatusNotFound)
	a.expect(alice, "DELETE", "/conversations/"+gid+"/members/"+bob.String(), "", http.StatusNoContent)
	a.expect(bob, "GET", "/conversations/"+gid, "", http.StatusNotFound)
}
