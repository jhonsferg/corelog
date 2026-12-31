package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// listedRooms is the data member of GET /meetings.
type listedRooms struct {
	Data []roomBody `json:"data"`
}

// listRooms lists the rooms of org as user and returns the answer's status and body.
func listRooms(a *api, user, org uuid.UUID, path string, headers map[string]string) (int, []byte) {
	a.t.Helper()
	return a.send(user, org, "GET", path, "", headers)
}

func slugsOf(rooms []roomBody) []string {
	out := make([]string, 0, len(rooms))
	for _, r := range rooms {
		out = append(out, r.Slug)
	}
	return out
}

func TestListRoomsAnswersTheRoomsOfTheOrganizationNewestFirst(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")

	first := a.newRoom(host, org, "")
	second := a.newRoom(host, org, `"lobby_policy":"everyone_waits","guest_policy":"link","passcode":"1234"`)
	third := a.newRoom(host, org, "")

	// Fix the creation instants so that the order does not depend on the clock resolution.
	base := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	for i, room := range []roomBody{first, second, third} {
		if _, err := a.db.Exec(`UPDATE meeting_rooms SET created_at = $2 WHERE slug = $1`,
			room.Slug, base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	var got listedRooms
	raw := a.expect(host, org, "GET", "/", "", http.StatusOK, nil)
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode: %v: %s", err, raw)
	}
	want := []string{third.Slug, second.Slug, first.Slug}
	if !reflect.DeepEqual(slugsOf(got.Data), want) {
		t.Fatalf("listed slugs = %v, want %v: %s", slugsOf(got.Data), want, raw)
	}

	// Each item is exactly the room that POST /meetings answered.
	created := map[string]roomBody{first.Slug: first, second.Slug: second, third.Slug: third}
	for _, listed := range got.Data {
		if listed != created[listed.Slug] {
			t.Fatalf("listed room = %+v, created room = %+v", listed, created[listed.Slug])
		}
	}
}

func TestListRoomsItemsHaveTheSameJSONAsCreateAnswers(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	body := `{"organization_id":"` + org.String() + `","kind":"persistent","title":"Sala","passcode":"1234","max_participants":7}`

	createdRaw := a.expect(host, org, "POST", "/", body, http.StatusCreated, nil)
	var created struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(createdRaw, &created); err != nil {
		t.Fatal(err)
	}

	listRaw := a.expect(host, org, "GET", "/", "", http.StatusOK, nil)
	var listed struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(listRaw, &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Data) != 1 {
		t.Fatalf("listed %d rooms, want 1: %s", len(listed.Data), listRaw)
	}
	if !reflect.DeepEqual(listed.Data[0], created.Data) {
		t.Fatalf("listed item = %v\ncreate answer = %v", listed.Data[0], created.Data)
	}
}

func TestListRoomsLeavesOutEndedAndExpiredRooms(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")

	open := a.newRoom(host, org, "")
	ended := a.newRoom(host, org, "")
	expired := a.newRoom(host, org, "")
	locked := a.newRoom(host, org, `"locked":true`)

	a.expect(host, org, "POST", "/"+ended.Slug+"/end", "", http.StatusNoContent, nil)
	if _, err := a.db.Exec(`UPDATE meeting_rooms SET expires_at = now() - interval '1 hour' WHERE slug = $1`,
		expired.Slug); err != nil {
		t.Fatal(err)
	}

	var got listedRooms
	a.expect(host, org, "GET", "/", "", http.StatusOK, &got.Data)
	slugs := slugsOf(got.Data)
	if len(slugs) != 2 {
		t.Fatalf("listed slugs = %v, want the open and the locked room", slugs)
	}
	seen := map[string]roomBody{}
	for _, r := range got.Data {
		seen[r.Slug] = r
	}
	if _, ok := seen[open.Slug]; !ok {
		t.Fatalf("open room missing from %v", slugs)
	}
	if r, ok := seen[locked.Slug]; !ok || r.Status != "locked" {
		t.Fatalf("locked room = %+v (present %v), want status locked", r, ok)
	}
	if _, ok := seen[ended.Slug]; ok {
		t.Fatal("ended room is listed")
	}
	if _, ok := seen[expired.Slug]; ok {
		t.Fatal("expired room is listed")
	}
}

func TestListRoomsNeverReturnsRoomsOfAnotherOrganization(t *testing.T) {
	a := newAPI(t, withMedia())
	org, other := a.organization(), a.organization()
	member := a.person(org, "member")
	otherHost := a.person(other, "owner")

	mine := a.newRoom(member, org, "")
	theirs := a.newRoom(otherHost, other, "")

	var got listedRooms
	a.expect(member, org, "GET", "/", "", http.StatusOK, &got.Data)
	if !reflect.DeepEqual(slugsOf(got.Data), []string{mine.Slug}) {
		t.Fatalf("listed slugs = %v, want only %s (not %s)", slugsOf(got.Data), mine.Slug, theirs.Slug)
	}

	// Naming the other organization in the header does not help a member of the first one: 403, no rooms.
	code, raw := listRooms(a, member, other, "/", nil)
	if code != http.StatusForbidden {
		t.Fatalf("list of another organization = %d, want 403: %s", code, raw)
	}
	if strings.Contains(string(raw), theirs.Slug) {
		t.Fatalf("answer of another organization leaks %s: %s", theirs.Slug, raw)
	}
}

func TestListRoomsRequiresAMemberOfTheOrganization(t *testing.T) {
	a := newAPI(t, withMedia())
	org, other := a.organization(), a.organization()
	outsider := a.person(other, "owner")
	a.newRoom(a.person(org, "owner"), org, "")

	code, raw := listRooms(a, outsider, org, "/", nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.forbidden" {
		t.Fatalf("outsider list = %d %s, want 403 meeting.forbidden", code, raw)
	}

	// A signed-out caller and a forged token never reach the use case.
	if code, _ := listRooms(a, uuid.Nil, org, "/", nil); code != http.StatusUnauthorized {
		t.Fatalf("anonymous list = %d, want 401", code)
	}
	if code, _ := listRooms(a, uuid.Nil, org, "/", map[string]string{"Authorization": "Bearer not-a-token"}); code != http.StatusUnauthorized {
		t.Fatalf("forged token list = %d, want 401", code)
	}
}

func TestListRoomsNeedsAValidOrganizationHeader(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	a.newRoom(host, org, "")

	for name, value := range map[string]string{"missing": "", "malformed": "not-a-uuid"} {
		headers := map[string]string{}
		if value != "" {
			headers["X-Organization-ID"] = value
		}
		code, raw := a.send(host, uuid.Nil, "GET", "/", "", headers)
		if code != http.StatusUnprocessableEntity {
			t.Fatalf("%s header = %d, want 422: %s", name, code, raw)
		}
	}
}

func TestListRoomsAnswersAnEmptyArrayWhenThereAreNoRooms(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "member")

	raw := a.expect(host, org, "GET", "", "", http.StatusOK, nil)
	var body struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if string(body.Data) != "[]" {
		t.Fatalf("data = %s, want []: %s", body.Data, raw)
	}
}

func TestListRoomsAnswersAtMostOneHundredRooms(t *testing.T) {
	if testing.Short() {
		t.Skip("creates 101 rooms")
	}
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")

	for i := 0; i < 101; i++ {
		a.newRoom(host, org, fmt.Sprintf(`"max_participants":%d`, 2+i%499))
	}
	var got listedRooms
	a.expect(host, org, "GET", "/", "", http.StatusOK, &got.Data)
	if len(got.Data) != 100 {
		t.Fatalf("listed %d rooms, want 100", len(got.Data))
	}
}
