package tools

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jhonsferg/corelog/cmd/mcp/internal/corelog"
	"github.com/jhonsferg/corelog/cmd/mcp/internal/mcp"
)

const (
	issueUUID   = "3b9a1c2d-0e1f-4a2b-9c3d-445566778899"
	projectUUID = "1a2b3c4d-0000-4000-8000-000000000001"
)

// teamworkByName finds a coordination tool without going through All, so these tests do not depend on registration.
func teamworkByName(t *testing.T, api API, name string) mcp.Tool {
	t.Helper()
	for _, tool := range teamworkTools(api) {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("tool %s not defined", name)
	return mcp.Tool{}
}

func sentJSON(t *testing.T, body any) string {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}
	return string(raw)
}

func TestTeamworkToolsDefined(t *testing.T) {
	want := []string{"claim_issue", "list_boards", "list_sprints", "list_transitions", "run_transition",
		"link_issues", "log_work", "handoff_note"}
	got := teamworkTools(&fakeAPI{})
	if len(got) != len(want) {
		t.Fatalf("got %d tools, want %d", len(got), len(want))
	}
	for i, tool := range got {
		if tool.Name != want[i] {
			t.Fatalf("tool %d = %s, want %s", i, tool.Name, want[i])
		}
		if tool.Description == "" || tool.Call == nil || tool.InputSchema["type"] != "object" {
			t.Fatalf("tool %s is incomplete", tool.Name)
		}
		if tool.InputSchema["additionalProperties"] != false {
			t.Fatalf("tool %s accepts unknown fields in its schema", tool.Name)
		}
	}
}

func TestClaimIssue(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":{"key":"CORE-12"}}`)}
	tool := teamworkByName(t, api, "claim_issue")

	out, err := invoke(tool, `{"id":"CORE-12"}`)
	if err != nil {
		t.Fatalf("claim_issue: %v", err)
	}
	if out != `{"data":{"key":"CORE-12"}}` {
		t.Fatalf("body not passed through: %s", out)
	}
	post := api.posts[0]
	if post.path != "/issues/CORE-12/claim" || post.body != nil || len(post.query) != 0 {
		t.Fatalf("unexpected request: %+v", post)
	}

	if _, err := invoke(tool, `{}`); err == nil {
		t.Fatal("claim without id was accepted")
	}
	if _, err := invoke(tool, `{"id":"../projects"}`); err == nil {
		t.Fatal("unsafe id was accepted")
	}
	if len(api.posts) != 1 {
		t.Fatalf("invalid claims reached the API: %d calls", len(api.posts))
	}
}

func TestClaimIssueConflictAsksForAnotherIssue(t *testing.T) {
	api := &fakeAPI{err: &corelog.APIError{Status: 409, Code: "issue.claimed", Message: "already held"}}
	tool := teamworkByName(t, api, "claim_issue")

	_, err := invoke(tool, `{"id":"CORE-12"}`)
	if err == nil {
		t.Fatal("409 was not reported")
	}
	for _, want := range []string{"CORE-12", "already claimed", "pick another issue"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not contain %q", err, want)
		}
	}

	api.err = errors.New("CoreLog answered HTTP 500")
	if _, err := invoke(tool, `{"id":"CORE-12"}`); err == nil || strings.Contains(err.Error(), "pick another") {
		t.Fatalf("other failures must pass through unchanged, got %v", err)
	}
}

func TestListBoards(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":[{"name":"Main"}]}`)}
	tool := teamworkByName(t, api, "list_boards")

	out, err := invoke(tool, `{"project_id":"`+strings.ToUpper(projectUUID)+`"}`)
	if err != nil {
		t.Fatalf("list_boards: %v", err)
	}
	if out != `{"data":[{"name":"Main"}]}` {
		t.Fatalf("body not passed through: %s", out)
	}
	if got := api.gets[0].path; got != "/projects/"+projectUUID+"/boards" {
		t.Fatalf("path = %q", got)
	}

	if _, err := invoke(tool, `{}`); err == nil {
		t.Fatal("list_boards without project_id was accepted")
	}
	if _, err := invoke(tool, `{"project_id":"CORE"}`); err == nil {
		t.Fatal("project key was accepted as project_id")
	}
	if len(api.gets) != 1 {
		t.Fatalf("invalid requests reached the API: %d calls", len(api.gets))
	}
}

func TestListSprints(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":[]}`)}
	tool := teamworkByName(t, api, "list_sprints")

	if _, err := invoke(tool, `{"project_id":"`+projectUUID+`"}`); err != nil {
		t.Fatalf("list_sprints: %v", err)
	}
	got := api.gets[0]
	if got.path != "/sprints" || got.query.Get("project_id") != projectUUID {
		t.Fatalf("unexpected request: %+v", got)
	}
	if _, err := invoke(tool, `{}`); err == nil {
		t.Fatal("list_sprints without project_id was accepted")
	}
	if _, err := invoke(tool, `{"project_id":"x","state":"active"}`); err == nil {
		t.Fatal("unknown field was accepted")
	}
}

func TestListTransitions(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":[{"id":"start"}]}`)}
	tool := teamworkByName(t, api, "list_transitions")

	if _, err := invoke(tool, `{"id":"CORE-12","organization_id":"`+orgID+`"}`); err != nil {
		t.Fatalf("list_transitions: %v", err)
	}
	got := api.gets[0]
	if got.path != "/issues/CORE-12/transitions" || got.query.Get("organization_id") != orgID {
		t.Fatalf("unexpected request: %+v", got)
	}
	if _, err := invoke(tool, `{"id":"CORE-12","organization_id":"nope"}`); err == nil {
		t.Fatal("invalid organization_id was accepted")
	}
}

func TestRunTransition(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":{"key":"CORE-12"},"transition":{"id":"start"}}`)}
	tool := teamworkByName(t, api, "run_transition")

	if _, err := invoke(tool, `{"id":"CORE-12","transition_id":"start","comment":"Done"}`); err != nil {
		t.Fatalf("run_transition: %v", err)
	}
	post := api.posts[0]
	if post.path != "/issues/CORE-12/transitions" {
		t.Fatalf("path = %q", post.path)
	}
	if sent := sentJSON(t, post.body); sent != `{"transition_id":"start","comment":"Done"}` {
		t.Fatalf("body = %s", sent)
	}

	full := `{"id":"CORE-12","transition_id":"complete","fields":{"story_points":"3"},"resolution_id":"` + orgID +
		`","assignee_id":"` + orgID + `","expected_status_id":"` + projectUUID + `"}`
	if _, err := invoke(tool, full); err != nil {
		t.Fatalf("run_transition with all fields: %v", err)
	}
	sent := sentJSON(t, api.posts[1].body)
	for _, want := range []string{`"transition_id":"complete"`, `"fields":{"story_points":"3"}`,
		`"resolution_id":"` + orgID + `"`, `"assignee_id":"` + orgID + `"`,
		`"expected_status_id":"` + projectUUID + `"`} {
		if !strings.Contains(sent, want) {
			t.Fatalf("body %s does not contain %s", sent, want)
		}
	}

	bad := []string{
		`{"id":"CORE-12"}`,
		`{"id":"CORE-12","transition_id":""}`,
		`{"id":"CORE-12","transition_id":"` + strings.Repeat("t", 65) + `"}`,
		`{"id":"CORE-12","transition_id":"start","expected_status_id":"not-a-uuid"}`,
		`{"id":"CORE-12","transition_id":"start","fields":{"story_points":3}}`,
		`{"id":"CORE-12","transition_id":"start","status":"done"}`,
		`{"id":"CORE-12","transition_id":"start","comment":"` + strings.Repeat("c", maxCommentBody+1) + `"}`,
	}
	for _, args := range bad {
		if _, err := invoke(tool, args); err == nil {
			t.Fatalf("run_transition accepted %.80s", args)
		}
	}
	if len(api.posts) != 2 {
		t.Fatalf("invalid transitions reached the API: %d calls", len(api.posts))
	}
}

func TestRunTransitionConflictAsksToReadAgain(t *testing.T) {
	api := &fakeAPI{err: &corelog.APIError{Status: 409, Code: "issue.status_conflict"}}
	tool := teamworkByName(t, api, "run_transition")

	_, err := invoke(tool, `{"id":"CORE-12","transition_id":"start"}`)
	if err == nil || !strings.Contains(err.Error(), "changed after it was read") || !strings.Contains(err.Error(), "get_issue") {
		t.Fatalf("409 error = %v, want the read-again hint", err)
	}
}

func TestLinkIssues(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":{"kind":"blocks"}}`)}
	tool := teamworkByName(t, api, "link_issues")

	if _, err := invoke(tool, `{"id":"CORE-12","target":" CORE-30 ","kind":"blocks"}`); err != nil {
		t.Fatalf("link_issues: %v", err)
	}
	post := api.posts[0]
	if post.path != "/issues/CORE-12/links" {
		t.Fatalf("path = %q", post.path)
	}
	if sent := sentJSON(t, post.body); sent != `{"target":"CORE-30","kind":"blocks"}` {
		t.Fatalf("body = %s", sent)
	}

	bad := []string{
		`{"id":"CORE-12","target":"CORE-30","kind":"related"}`,
		`{"id":"CORE-12","target":"CORE-30","kind":"Blocks"}`,
		`{"id":"CORE-12","kind":"blocks"}`,
		`{"id":"CORE-12","target":"   ","kind":"blocks"}`,
		`{"id":"CORE-12","target":"` + strings.Repeat("x", maxLinkTarget+1) + `","kind":"blocks"}`,
		`{"id":"CORE-12","target":"CORE-30","kind":"blocks","direction":"in"}`,
	}
	for _, args := range bad {
		if _, err := invoke(tool, args); err == nil {
			t.Fatalf("link_issues accepted %.80s", args)
		}
	}
	if len(api.posts) != 1 {
		t.Fatalf("invalid links reached the API: %d calls", len(api.posts))
	}
}

func TestLogWork(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":{"worklog":{}}}`)}
	tool := teamworkByName(t, api, "log_work")

	if _, err := invoke(tool, `{"issue_id":"`+issueUUID+`","time_spent":"1h 30m","description":"Review"}`); err != nil {
		t.Fatalf("log_work with text: %v", err)
	}
	post := api.posts[0]
	if post.path != "/issues/"+issueUUID+"/worklogs" {
		t.Fatalf("path = %q", post.path)
	}
	if sent := sentJSON(t, post.body); sent != `{"time_spent":"1h 30m","description":"Review"}` {
		t.Fatalf("body = %s", sent)
	}

	seconds := `{"issue_id":"` + issueUUID + `","time_spent_seconds":5400,"started_at":"2026-11-27T14:00:00Z",` +
		`"remaining":{"mode":"set","value":"2h","value_seconds":0}}`
	if _, err := invoke(tool, seconds); err != nil {
		t.Fatalf("log_work with seconds: %v", err)
	}
	sent := sentJSON(t, api.posts[1].body)
	for _, want := range []string{`"time_spent_seconds":5400`, `"started_at":"2026-11-27T14:00:00Z"`,
		`"remaining":{"mode":"set","value":"2h","value_seconds":0}`} {
		if !strings.Contains(sent, want) {
			t.Fatalf("body %s does not contain %s", sent, want)
		}
	}
	if strings.Contains(sent, `"time_spent":`) {
		t.Fatalf("time_spent sent together with time_spent_seconds: %s", sent)
	}

	bad := []string{
		`{"issue_id":"` + issueUUID + `"}`,
		`{"issue_id":"` + issueUUID + `","time_spent":"1h","time_spent_seconds":60}`,
		`{"issue_id":"` + issueUUID + `","time_spent_seconds":0}`,
		`{"issue_id":"` + issueUUID + `","time_spent_seconds":259201}`,
		`{"issue_id":"` + issueUUID + `","time_spent":"1h","started_at":"yesterday"}`,
		`{"issue_id":"` + issueUUID + `","time_spent":"1h","remaining":{"mode":"sometimes"}}`,
		`{"issue_id":"` + issueUUID + `","time_spent":"1h","remaining":{"mode":"reduce","value_seconds":-1}}`,
		`{"issue_id":"` + issueUUID + `","time_spent":"1h","description":"` + strings.Repeat("d", maxWorkDescription+1) + `"}`,
		`{"issue_id":"CORE-12","time_spent":"1h"}`,
		`{"issue_id":"` + issueUUID + `","time_spent":"1h","user_id":"` + orgID + `"}`,
	}
	for _, args := range bad {
		if _, err := invoke(tool, args); err == nil {
			t.Fatalf("log_work accepted %.90s", args)
		}
	}
	if len(api.posts) != 2 {
		t.Fatalf("invalid worklogs reached the API: %d calls", len(api.posts))
	}
}

func TestHandoffNote(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":{"id":"c2"},"warnings":[]}`)}
	tool := teamworkByName(t, api, "handoff_note")

	if _, err := invoke(tool, `{"issue_id":"CORE-12","note":"  Waiting for review  "}`); err != nil {
		t.Fatalf("handoff_note: %v", err)
	}
	post := api.posts[0]
	if post.path != "/issues/CORE-12/comments" {
		t.Fatalf("path = %q", post.path)
	}
	if sent := sentJSON(t, post.body); sent != `{"body":"Handoff: Waiting for review"}` {
		t.Fatalf("body = %s", sent)
	}

	// The prefix counts against the comment limit, so the longest note is maxCommentBody minus the prefix.
	longest := strings.Repeat("n", maxCommentBody-len(handoffPrefix))
	if _, err := invoke(tool, `{"issue_id":"CORE-12","note":"`+longest+`"}`); err != nil {
		t.Fatalf("longest note rejected: %v", err)
	}
	for _, args := range []string{
		`{"issue_id":"CORE-12"}`,
		`{"issue_id":"CORE-12","note":"   "}`,
		`{"issue_id":"CORE-12","note":"` + longest + `x"}`,
		`{"issue_id":"CORE-12","note":"ok","visibility":"internal"}`,
	} {
		if _, err := invoke(tool, args); err == nil {
			t.Fatalf("handoff_note accepted %.80s", args)
		}
	}
	if len(api.posts) != 2 {
		t.Fatalf("invalid handoffs reached the API: %d calls", len(api.posts))
	}
}
