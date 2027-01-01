package tools

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/jhonsferg/corelog/cmd/mcp/internal/mcp"
)

const orgID = "6f1b2c3d-0000-4000-8000-000000000001"

type recorded struct {
	path  string
	query url.Values
	body  any
}

type fakeAPI struct {
	gets  []recorded
	posts []recorded
	reply json.RawMessage
	err   error
}

func (f *fakeAPI) Get(_ context.Context, path string, query url.Values) (json.RawMessage, error) {
	f.gets = append(f.gets, recorded{path: path, query: query})
	return f.reply, f.err
}

func (f *fakeAPI) Post(_ context.Context, path string, query url.Values, body any) (json.RawMessage, error) {
	f.posts = append(f.posts, recorded{path: path, query: query, body: body})
	return f.reply, f.err
}

func toolByName(t *testing.T, api API, name string) mcp.Tool {
	t.Helper()
	for _, tool := range All(api) {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("tool %s not registered", name)
	return mcp.Tool{}
}

func invoke(tool mcp.Tool, args string) (string, error) {
	return tool.Call(context.Background(), json.RawMessage(args))
}

func TestAllRegistersExpectedTools(t *testing.T) {
	want := []string{"list_projects", "search_issues", "get_issue", "create_issue", "add_comment",
		"claim_issue", "list_boards", "list_sprints", "list_transitions", "run_transition", "link_issues",
		"log_work", "handoff_note"}
	got := All(&fakeAPI{})
	if len(got) != len(want) {
		t.Fatalf("got %d tools, want %d", len(got), len(want))
	}
	for i, tool := range got {
		if tool.Name != want[i] {
			t.Fatalf("tool %d = %s, want %s", i, tool.Name, want[i])
		}
		if tool.Description == "" || tool.InputSchema["type"] != "object" {
			t.Fatalf("tool %s has no description or object schema", tool.Name)
		}
	}
}

func TestListProjects(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":[],"meta":{"total":0}}`)}
	tool := toolByName(t, api, "list_projects")

	if _, err := invoke(tool, `{}`); err == nil {
		t.Fatal("list_projects without organization_id was accepted")
	}
	if len(api.gets) != 0 {
		t.Fatal("API was called for an invalid request")
	}

	out, err := invoke(tool, `{"organization_id":"`+orgID+`","q":"core","page":2,"page_size":10}`)
	if err != nil {
		t.Fatalf("list_projects: %v", err)
	}
	if out != `{"data":[],"meta":{"total":0}}` {
		t.Fatalf("body not passed through: %s", out)
	}
	got := api.gets[0]
	if got.path != "/projects" || got.query.Get("organization_id") != orgID || got.query.Get("q") != "core" ||
		got.query.Get("page") != "2" || got.query.Get("page_size") != "10" {
		t.Fatalf("unexpected request: %+v", got)
	}

	if _, err := invoke(tool, `{"organization_id":"`+orgID+`","page_size":500}`); err == nil {
		t.Fatal("page_size above 100 was accepted")
	}
}

func TestSearchIssues(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":[]}`)}
	tool := toolByName(t, api, "search_issues")

	if _, err := invoke(tool, `{"jql":"assignee = currentUser()","order":"updated DESC","page_size":5}`); err != nil {
		t.Fatalf("search_issues: %v", err)
	}
	got := api.gets[0]
	if got.path != "/issues/search" || got.query.Get("jql") != "assignee = currentUser()" ||
		got.query.Get("order") != "updated DESC" || got.query.Get("page_size") != "5" {
		t.Fatalf("unexpected request: %+v", got)
	}
	if _, has := got.query["page"]; has {
		t.Fatal("page was sent although it was not given")
	}

	if _, err := invoke(tool, `{"jql":"x","project":"CORE"}`); err == nil {
		t.Fatal("unknown field was accepted")
	}
	if _, err := invoke(tool, `{"project_id":"not-a-uuid"}`); err == nil {
		t.Fatal("invalid project_id was accepted")
	}
}

func TestGetIssue(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":{"key":"CORE-12"}}`)}
	tool := toolByName(t, api, "get_issue")

	if _, err := invoke(tool, `{"id":"CORE-12"}`); err != nil {
		t.Fatalf("get_issue by key: %v", err)
	}
	if got := api.gets[0]; got.path != "/issues/CORE-12" {
		t.Fatalf("path = %q", got.path)
	}

	for _, bad := range []string{`{}`, `{"id":"../projects"}`, `{"id":"CORE 12"}`, `{"id":"a/b"}`} {
		if _, err := invoke(tool, bad); err == nil {
			t.Fatalf("get_issue accepted %s", bad)
		}
	}
	if len(api.gets) != 1 {
		t.Fatalf("invalid ids reached the API: %d calls", len(api.gets))
	}
}

func TestCreateIssue(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":{"key":"CORE-99"}}`)}
	tool := toolByName(t, api, "create_issue")

	if _, err := invoke(tool, `{"summary":"Hi","description":"Long enough text"}`); err == nil {
		t.Fatal("summary below 3 characters was accepted")
	}
	if _, err := invoke(tool, `{"summary":"Login fails","description":"x"}`); err == nil {
		t.Fatal("description below 3 characters was accepted")
	}
	if _, err := invoke(tool, `{"summary":"Login fails","description":"Steps to reproduce","due_date":"31/12/2026"}`); err == nil {
		t.Fatal("bad due_date was accepted")
	}
	if _, err := invoke(tool, `{"summary":"Login fails","description":"Steps","priority":"high"}`); err == nil {
		t.Fatal("unknown field priority was accepted")
	}
	if len(api.posts) != 0 {
		t.Fatal("invalid issues reached the API")
	}

	out, err := invoke(tool, `{"summary":"Login fails","description":"Steps to reproduce","due_date":"2026-12-31"}`)
	if err != nil {
		t.Fatalf("create_issue: %v", err)
	}
	if !strings.Contains(out, "CORE-99") {
		t.Fatalf("response not returned: %s", out)
	}
	post := api.posts[0]
	if post.path != "/issues" {
		t.Fatalf("path = %q", post.path)
	}
	sent, _ := json.Marshal(post.body)
	if string(sent) != `{"summary":"Login fails","description":"Steps to reproduce","due_date":"2026-12-31"}` {
		t.Fatalf("body = %s", sent)
	}

	// parent_id must be a version 4 UUID, as the issue API requires. orgID is version 4 and used as the valid case.
	withParent := `{"summary":"Login fails","description":"Steps to reproduce","parent_id":"` + orgID + `"}`
	if _, err := invoke(tool, withParent); err != nil {
		t.Fatalf("create_issue with a version 4 parent_id: %v", err)
	}
	for _, parent := range []string{
		"6f1b2c3d-0000-1000-8000-000000000001", // version 1
		"6f1b2c3d-0000-4000-c000-000000000001", // wrong RFC 4122 variant
		"6F1B2C3D-0000-4000-8000-00000000000G", // not hex
		"not-a-uuid",
	} {
		args := `{"summary":"Login fails","description":"Steps to reproduce","parent_id":"` + parent + `"}`
		if _, err := invoke(tool, args); err == nil {
			t.Fatalf("parent_id %s was accepted", parent)
		}
	}
	if len(api.posts) != 2 {
		t.Fatalf("invalid parent_id reached the API: %d calls", len(api.posts))
	}

	withProject := `{"project_id":"` + orgID + `","summary":"Login fails","description":"Steps to reproduce"}`
	if _, err := invoke(tool, withProject); err != nil {
		t.Fatalf("create_issue with project: %v", err)
	}
	sent, _ = json.Marshal(api.posts[2].body)
	if !strings.Contains(string(sent), `"project_id":"`+orgID+`"`) {
		t.Fatalf("project_id not sent: %s", sent)
	}
}

func TestAddComment(t *testing.T) {
	api := &fakeAPI{reply: json.RawMessage(`{"data":{"id":"c1"},"warnings":[]}`)}
	tool := toolByName(t, api, "add_comment")

	if _, err := invoke(tool, `{"issue_id":"CORE-12","body":""}`); err == nil {
		t.Fatal("empty body was accepted")
	}
	if _, err := invoke(tool, `{"issue_id":"CORE-12","body":"ok","visibility":"internal"}`); err == nil {
		t.Fatal("visibility was accepted; internal comments must not be exposed")
	}
	if _, err := invoke(tool, `{"issue_id":"CORE-12","body":"Reproduced today"}`); err != nil {
		t.Fatalf("add_comment: %v", err)
	}
	post := api.posts[0]
	if post.path != "/issues/CORE-12/comments" {
		t.Fatalf("path = %q", post.path)
	}
	sent, _ := json.Marshal(post.body)
	if string(sent) != `{"body":"Reproduced today"}` {
		t.Fatalf("body = %s", sent)
	}
}

func TestAPIErrorsAreReturned(t *testing.T) {
	api := &fakeAPI{err: errors.New("CoreLog answered HTTP 403 (api_token.scope_insufficient)")}
	tool := toolByName(t, api, "create_issue")

	_, err := invoke(tool, `{"summary":"Login fails","description":"Steps to reproduce"}`)
	if err == nil || !strings.Contains(err.Error(), "scope_insufficient") {
		t.Fatalf("error = %v, want the API error", err)
	}
}
