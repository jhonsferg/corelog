package http_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestCreateRoomRejectsMalformedBodies(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "member")
	orgID := org.String()

	cases := map[string]string{
		"not json":              `{"organization_id":`,
		"unknown member":        `{"organization_id":"` + orgID + `","kind":"instant","title":"x","extra":true}`,
		"bad organization":      `{"organization_id":"nope","kind":"instant","title":"x"}`,
		"bad project":           `{"organization_id":"` + orgID + `","kind":"instant","title":"x","project_id":"nope"}`,
		"bad calendar event":    `{"organization_id":"` + orgID + `","kind":"instant","title":"x","calendar_event_id":"nope"}`,
		"unknown kind":          `{"organization_id":"` + orgID + `","kind":"weekly","title":"x"}`,
		"unknown lobby policy":  `{"organization_id":"` + orgID + `","kind":"instant","title":"x","lobby_policy":"nope"}`,
		"unknown guest policy":  `{"organization_id":"` + orgID + `","kind":"instant","title":"x","guest_policy":"nope"}`,
		"passcode too short":    `{"organization_id":"` + orgID + `","kind":"instant","title":"x","passcode":"12"}`,
		"passcode with spaces":  `{"organization_id":"` + orgID + `","kind":"instant","title":"x","passcode":" 1234 "}`,
		"title missing":         `{"organization_id":"` + orgID + `","kind":"instant"}`,
		"wrong member type":     `{"organization_id":"` + orgID + `","kind":"instant","title":42}`,
		"empty body":            ``,
		"ends before it starts": `{"organization_id":"` + orgID + `","kind":"scheduled","title":"x","starts_at":"2027-01-02T10:00:00Z","ends_at":"2027-01-01T10:00:00Z"}`,
		"negative participants": `{"organization_id":"` + orgID + `","kind":"instant","title":"x","max_participants":-1}`,
	}
	for name, body := range cases {
		code, raw := a.send(host, org, "POST", "/", body, nil)
		if code < http.StatusBadRequest || code >= http.StatusInternalServerError {
			t.Errorf("%s: status %d, want a 4xx: %s", name, code, raw)
		}
	}
}

func TestCreateRoomNeedsAnAccessTokenAndOrganizationMembership(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	other := a.organization()
	member := a.person(org, "member")
	outsider := a.person(other, "owner")
	body := `{"organization_id":"` + org.String() + `","kind":"instant","title":"Sala"}`

	// No token, or a token that does not verify: 401 before any use case runs.
	code, _ := a.send(uuid.Nil, org, "POST", "/", body, nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("anonymous create = %d, want 401", code)
	}
	code, _ = a.send(uuid.Nil, org, "POST", "/", body, map[string]string{"Authorization": "Bearer not-a-token"})
	if code != http.StatusUnauthorized {
		t.Fatalf("forged token create = %d, want 401", code)
	}

	// A signed-in person who is not a member of the organization gets a forbidden answer.
	if code, raw := a.send(outsider, other, "POST", "/", body, nil); code != http.StatusForbidden {
		t.Fatalf("outsider create = %d, want 403: %s", code, raw)
	}

	// Any member may create a room in their organization.
	room := a.newRoom(member, org, "")
	if room.Status != "open" {
		t.Fatalf("member room = %+v", room)
	}
}

func TestCreateRoomLinkedToProjectAndCalendarEvent(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")

	// The module reads projects and calendar events it does not own: the rows exist, so the links are accepted.
	project := uuid.New()
	if _, err := a.db.Exec(`INSERT INTO projects (id, organization_id, key, name, lead_id)
		VALUES ($1, $2, $3, 'Proyecto', $4)`, project, org, "P"+project.String()[:8], host); err != nil {
		t.Fatal(err)
	}
	event := uuid.New()
	if _, err := a.db.Exec(`INSERT INTO calendar_events (id, owner_id, organization_id, title, starts_at, ends_at)
		VALUES ($1, $2, $3, 'Revisión', '2027-01-02T10:00:00Z', '2027-01-02T11:00:00Z')`, event, host, org); err != nil {
		t.Fatal(err)
	}

	body := `{"organization_id":"` + org.String() + `","kind":"scheduled","title":"Revisión",` +
		`"starts_at":"2027-01-02T10:00:00Z","project_id":"` + project.String() +
		`","calendar_event_id":"` + event.String() + `"}`
	var room roomBody
	a.expect(host, org, "POST", "/", body, http.StatusCreated, &room)
	if room.Kind != "scheduled" || room.Title != "Revisión" {
		t.Fatalf("linked room = %+v", room)
	}
}

// BUG (not fixed here): a well-formed but unknown calendar_event_id (and likewise an unknown project_id) violates the
// foreign key of meeting_rooms and answers 500 "unexpected error". It should be a client error (422 or 404). This test
// documents the expected answer and is skipped until the use case maps the constraint violation.
func TestCreateRoomRefusesProjectsOfAnotherOrganization(t *testing.T) {
	a := newAPI(t, withMedia())
	org, other := a.organization(), a.organization()
	host := a.person(org, "owner")
	project := uuid.New()
	if _, err := a.db.Exec(`INSERT INTO projects (id, organization_id, key, name, lead_id) VALUES ($1, $2, 'OTR', 'Other', $3)`, project, other, host); err != nil {
		t.Fatal(err)
	}
	body := `{"organization_id":"` + org.String() + `","kind":"instant","title":"x","project_id":"` + project.String() + `"}`
	if code, raw := a.send(host, org, "POST", "/", body, nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("project of another organization = %d, want 422: %s", code, raw)
	}
}

func TestCreateRoomWithUnknownCalendarEventIsAClientError(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	body := `{"organization_id":"` + org.String() + `","kind":"instant","title":"x","calendar_event_id":"` +
		uuid.New().String() + `"}`
	code, raw := a.send(host, org, "POST", "/", body, nil)
	if code < http.StatusBadRequest || code >= http.StatusInternalServerError {
		t.Fatalf("unknown calendar event = %d, want a 4xx: %s", code, raw)
	}
}
