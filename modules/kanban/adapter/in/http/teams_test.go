package http_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// team creates a team of the organization and returns its id.
func (a *api) team(org uuid.UUID) uuid.UUID {
	id := uuid.New()
	a.exec(`INSERT INTO teams (id, organization_id, name) VALUES ($1, $2, $3)`, id, org, "team-"+id.String())
	return id
}

// joinTeam makes a user a member of a team.
func (a *api) joinTeam(team, user uuid.UUID) {
	a.exec(`INSERT INTO team_members (team_id, user_id, role) VALUES ($1, $2, 'member')`, team, user)
}

type teamGrantResponse struct {
	TeamID      uuid.UUID `json:"team_id"`
	Name        string    `json:"name"`
	Role        string    `json:"role"`
	MemberCount int       `json:"member_count"`
}

func TestTeamGrantsGiveTheTeamRoleOnTheBoard(t *testing.T) {
	a := newAPI(t)
	org, otherOrg := a.organization(), a.organization()
	owner, alice, bob := a.person(org, "member"), a.person(org, "member"), a.person(org, "member")
	editor, guest := a.person(org, "member"), a.person(org, "guest")
	team := a.team(org)
	a.joinTeam(team, alice)

	var board, list, card item
	a.call(owner, org, "POST", "/boards", `{"name":"Equipo"}`, 201, &board)
	base := "/boards/" + board.ID.String()
	a.call(owner, org, "POST", base+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"t"}`, 201, &card)
	teamPath := base + "/teams/" + team.String()

	// Alice sees nothing of a private board her team does not reach, and Bob is not on the team.
	a.call(owner, org, "PATCH", base, `{"visibility":"private","version":1}`, 200, nil)
	a.call(alice, org, "GET", base, "", 404, nil)
	a.call(bob, org, "GET", base, "", 404, nil)

	// Only owners manage team grants: an editor with a direct grant may not. Only viewer, commenter and editor
	// are given to a team.
	a.call(owner, org, "PUT", base+"/members/"+editor.String(), `{"role":"editor"}`, 204, nil)
	a.call(editor, org, "PUT", teamPath, `{"role":"viewer"}`, 403, nil)
	a.call(owner, org, "PUT", teamPath, `{"role":"owner"}`, 422, nil)
	a.call(owner, org, "PUT", teamPath, `{"role":"boss"}`, 422, nil)

	// A team of another organization is reported as not found, the same as a team that does not exist.
	otherTeam := a.team(otherOrg)
	a.call(owner, org, "PUT", base+"/teams/"+otherTeam.String(), `{"role":"viewer"}`, 404, nil)
	a.call(owner, org, "PUT", base+"/teams/"+uuid.NewString(), `{"role":"viewer"}`, 404, nil)
	a.call(owner, org, "PUT", base+"/teams/not-a-uuid", `{"role":"viewer"}`, 404, nil)

	// A team grant reaches a private board.
	a.call(owner, org, "PUT", teamPath, `{"role":"viewer"}`, 204, nil)
	a.call(alice, org, "GET", base, "", 200, nil)
	a.call(alice, org, "GET", "/cards/"+card.ID.String(), "", 200, nil)
	a.call(bob, org, "GET", base, "", 404, nil)

	var boards []item
	a.call(alice, org, "GET", "/boards", "", 200, &boards)
	if len(boards) != 1 || boards[0].Role != "viewer" {
		t.Fatalf("alice boards = %+v", boards)
	}
	a.call(bob, org, "GET", "/boards", "", 200, &boards)
	if len(boards) != 0 {
		t.Fatalf("bob sees %+v", boards)
	}

	var grants []teamGrantResponse
	a.call(alice, org, "GET", base+"/teams", "", 200, &grants)
	if len(grants) != 1 || grants[0].TeamID != team || grants[0].Role != "viewer" || grants[0].MemberCount != 1 {
		t.Fatalf("team grants = %+v", grants)
	}

	// Alice cannot be put in charge of a card before she can see the board; the team gives her that.
	a.call(owner, org, "PUT", "/cards/"+card.ID.String()+"/assignees", fmt.Sprintf(`{"user_ids":[%q]}`, alice), 204, nil)
	a.call(owner, org, "PUT", "/cards/"+card.ID.String()+"/assignees", fmt.Sprintf(`{"user_ids":[%q]}`, bob), 422, nil)

	// A guest of the organization can get a team role, but never ownership.
	a.joinTeam(team, guest)
	a.call(owner, org, "PUT", base+"/members/"+guest.String(), `{"role":"owner"}`, 422, nil)
	a.call(owner, org, "PUT", base+"/members/"+guest.String(), `{"role":"viewer"}`, 204, nil)

	// Direct grants and team grants combine: the strongest one counts.
	a.call(owner, org, "PUT", teamPath, `{"role":"editor"}`, 204, nil)
	a.call(alice, org, "PATCH", "/cards/"+card.ID.String(), `{"title":"nuevo","version":1}`, 200, nil)
	a.call(owner, org, "PUT", base+"/members/"+alice.String(), `{"role":"viewer"}`, 204, nil)
	a.call(alice, org, "PATCH", "/cards/"+card.ID.String(), `{"title":"otra vez","version":2}`, 200, nil)

	// Removing the grant takes the access away, and only owners may do it.
	a.call(alice, org, "DELETE", teamPath, "", 403, nil)
	a.call(owner, org, "DELETE", teamPath, "", 204, nil)
	a.call(owner, org, "DELETE", teamPath, "", 404, nil)
	a.call(owner, org, "DELETE", base+"/members/"+alice.String(), "", 204, nil)
	a.call(alice, org, "GET", base, "", 404, nil)
	a.call(alice, org, "GET", base+"/teams", "", 404, nil)
}

func TestTeamGrantEndsWithTheMembershipOrTheTeam(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	owner, alice := a.person(org, "member"), a.person(org, "member")
	team := a.team(org)
	a.joinTeam(team, alice)

	var board item
	a.call(owner, org, "POST", "/boards", `{"name":"Equipo"}`, 201, &board)
	base := "/boards/" + board.ID.String()
	a.call(owner, org, "PATCH", base, `{"visibility":"private","version":1}`, 200, nil)
	a.call(owner, org, "PUT", base+"/teams/"+team.String(), `{"role":"commenter"}`, 204, nil)
	a.call(alice, org, "GET", base, "", 200, nil)

	// A soft-deleted team no longer grants access.
	a.exec(`UPDATE teams SET deleted_at = now() WHERE id = $1`, team)
	a.call(alice, org, "GET", base, "", 404, nil)

	// Someone who left the organization keeps no access through a team.
	a.exec(`UPDATE teams SET deleted_at = NULL WHERE id = $1`, team)
	a.call(alice, org, "GET", base, "", 200, nil)
	a.exec(`DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`, org, alice)
	a.call(alice, org, "GET", base, "", 404, nil)
}

func TestCommenterCommentsAndEditsOnlyItsOwnComments(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	owner, commenter, editor := a.person(org, "member"), a.person(org, "member"), a.person(org, "member")
	team := a.team(org)
	a.joinTeam(team, commenter)

	var board, list, card item
	a.call(owner, org, "POST", "/boards", `{"name":"Equipo"}`, 201, &board)
	base := "/boards/" + board.ID.String()
	a.call(owner, org, "POST", base+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"t"}`, 201, &card)
	cardPath := "/cards/" + card.ID.String()
	a.call(owner, org, "PUT", base+"/members/"+editor.String(), `{"role":"editor"}`, 204, nil)

	// Viewers only read.
	a.call(commenter, org, "POST", cardPath+"/comments", `{"body":"hola"}`, 403, nil)
	a.call(owner, org, "PUT", base+"/teams/"+team.String(), `{"role":"commenter"}`, 204, nil)

	// A commenter comments, but changes no card and no list.
	var own struct {
		ID uuid.UUID `json:"id"`
	}
	a.call(commenter, org, "POST", cardPath+"/comments", `{"body":"hola"}`, 201, &own)
	a.call(commenter, org, "PATCH", cardPath, `{"title":"x","version":1}`, 403, nil)
	a.call(commenter, org, "POST", base+"/lists", `{"name":"x"}`, 403, nil)
	a.call(commenter, org, "DELETE", cardPath, "", 403, nil)

	// A commenter edits and deletes its own comments, but not the ones of others.
	var theirs struct {
		ID uuid.UUID `json:"id"`
	}
	a.call(editor, org, "POST", cardPath+"/comments", `{"body":"del editor"}`, 201, &theirs)
	a.call(commenter, org, "PATCH", "/comments/"+own.ID.String(), `{"body":"editado"}`, 200, nil)
	a.call(commenter, org, "PATCH", "/comments/"+theirs.ID.String(), `{"body":"no"}`, 403, nil)
	a.call(commenter, org, "DELETE", "/comments/"+theirs.ID.String(), "", 403, nil)
	a.call(commenter, org, "DELETE", "/comments/"+own.ID.String(), "", 204, nil)

	// The board owner may delete any comment.
	a.call(owner, org, "DELETE", "/comments/"+theirs.ID.String(), "", 204, nil)
}

func TestTeamMembersAreNotifiedAndReminded(t *testing.T) {
	n := &fakeNotifier{}
	a := newNotifyAPI(t, n)
	org := a.organization()
	owner := a.person(org, "member")
	teammate := a.person(org, "member")
	team := a.team(org)
	a.joinTeam(team, teammate)

	var board, list, card item
	a.call(owner, org, "POST", "/boards", `{"name":"B"}`, 201, &board)
	a.call(owner, org, "POST", "/boards/"+board.ID.String()+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"Tarea"}`, 201, &card)
	a.call(owner, org, "PUT", "/boards/"+board.ID.String()+"/teams/"+team.String(), `{"role":"commenter"}`, 204, nil)

	// The teammate is assigned and then notified of a comment by the other member.
	a.call(owner, org, "PUT", "/cards/"+card.ID.String()+"/assignees", fmt.Sprintf(`{"user_ids":[%q]}`, teammate), 204, nil)
	if len(n.sent) != 1 || n.sent[0].user != teammate || n.sent[0].kind != kindAssignedForTest {
		t.Fatalf("assignment notices = %+v", n.sent)
	}
	n.reset()
	a.call(owner, org, "POST", "/cards/"+card.ID.String()+"/comments", `{"body":"hola"}`, 201, nil)
	if len(n.sent) != 1 || n.sent[0].user != teammate {
		t.Fatalf("comment notices = %+v", n.sent)
	}

}

// kindAssignedForTest is the notification kind of an assignment.
const kindAssignedForTest = "kanban.assigned"

func TestTeamMembersAreReminded(t *testing.T) {
	n := &fakeNotifier{}
	f := newReminderFixture(t, n)
	member := f.a.person(f.org, "member")
	team := f.a.team(f.org)
	f.a.joinTeam(team, member)
	f.a.call(f.owner, f.org, "PATCH", "/boards/"+f.board.ID.String(), `{"visibility":"private","version":1}`, 200, nil)
	f.a.call(f.owner, f.org, "PUT", "/boards/"+f.board.ID.String()+"/teams/"+team.String(), `{"role":"viewer"}`, 204, nil)

	// The teammate sees the private board only through the team, so the reminder reaches them and not the others.
	f.setDue(f.day(0), false)
	f.assign(member)
	f.mustRun(member)
}
