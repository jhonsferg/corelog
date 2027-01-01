// Package tools defines the MCP tools that wrap CoreLog API endpoints a personal access token may call.
//
// Token scopes: read tokens may call the GET tools; write tokens may also call the POST tools. admin tokens are not
// used. Every call runs with the permissions of the user who owns the token.
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/cmd/mcp/internal/mcp"
)

// API is the part of the CoreLog client the tools use. *corelog.Client satisfies it.
type API interface {
	Get(ctx context.Context, path string, query url.Values) (json.RawMessage, error)
	Post(ctx context.Context, path string, query url.Values, body any) (json.RawMessage, error)
}

// Field limits mirror openapi.yaml.
const (
	maxSearchJQL    = 4000
	maxSearchOrder  = 200
	maxProjectQuery = 120
	maxIssueRef     = 64
	minSummary      = 3
	maxSummary      = 255
	minDescription  = 3
	maxDescription  = 100000
	minCommentBody  = 1
	maxCommentBody  = 20000
	maxPageSize     = 100
	dateLayout      = "2006-01-02"
	scopeReadNote   = "Needs a token with read scope or higher."
	scopeWriteNote  = "Needs a token with write scope."
)

// All returns every tool, bound to api.
func All(api API) []mcp.Tool {
	core := []mcp.Tool{
		listProjects(api),
		searchIssues(api),
		getIssue(api),
		createIssue(api),
		addComment(api),
	}
	return append(core, teamworkTools(api)...)
}

// ---- list_projects ----

type listProjectsArgs struct {
	OrganizationID string `json:"organization_id"`
	Query          string `json:"q"`
	Page           int    `json:"page"`
	PageSize       int    `json:"page_size"`
}

func listProjects(api API) mcp.Tool {
	return mcp.Tool{
		Name: "list_projects",
		Description: "List the active projects of an organization that the token's user can see. " +
			"Returns the projects in data and the total in meta. " + scopeReadNote,
		InputSchema: schema(map[string]any{
			"organization_id": uuidProp("Organization whose projects are listed."),
			"q":               stringProp("Text that must appear in the project name or key.", maxProjectQuery),
			"page":            intProp("Page, starting at 1.", 1, 0),
			"page_size":       intProp("Items per page (default 25, at most 100).", 1, maxPageSize),
		}, "organization_id"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a listProjectsArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			if err := requireUUID("organization_id", a.OrganizationID); err != nil {
				return "", err
			}
			if err := checkLength("q", a.Query, 0, maxProjectQuery); err != nil {
				return "", err
			}
			q := url.Values{"organization_id": {a.OrganizationID}}
			setIfNotEmpty(q, "q", a.Query)
			if err := setPaging(q, a.Page, a.PageSize); err != nil {
				return "", err
			}
			return call(api.Get(ctx, "/projects", q))
		},
	}
}

// ---- search_issues ----

type searchIssuesArgs struct {
	JQL       string `json:"jql"`
	Order     string `json:"order"`
	Page      int    `json:"page"`
	PageSize  int    `json:"page_size"`
	ProjectID string `json:"project_id"`
}

func searchIssues(api API) mcp.Tool {
	return mcp.Tool{
		Name: "search_issues",
		Description: "Search issues with a CoreQL query in jql, for example `assignee = currentUser()`. " +
			"Only projects the user can see are searched. Optional order replaces the query's ORDER BY. " +
			"Returns data and meta (total, warnings). Syntax errors come back with suggestions. " + scopeReadNote,
		InputSchema: schema(map[string]any{
			"jql":        stringProp("CoreQL query. Empty returns the issues the user can see.", maxSearchJQL),
			"order":      stringProp("Ordering such as `updated DESC`, replacing the query's ORDER BY.", maxSearchOrder),
			"page":       intProp("Page, starting at 1.", 1, 0),
			"page_size":  intProp("Items per page (default 25, at most 100).", 1, maxPageSize),
			"project_id": uuidProp("Limit the search to one project."),
		}),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a searchIssuesArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			if err := checkLength("jql", a.JQL, 0, maxSearchJQL); err != nil {
				return "", err
			}
			if err := checkLength("order", a.Order, 0, maxSearchOrder); err != nil {
				return "", err
			}
			q := url.Values{}
			setIfNotEmpty(q, "jql", a.JQL)
			setIfNotEmpty(q, "order", a.Order)
			if a.ProjectID != "" {
				if err := requireUUID("project_id", a.ProjectID); err != nil {
					return "", err
				}
				q.Set("project_id", a.ProjectID)
			}
			if err := setPaging(q, a.Page, a.PageSize); err != nil {
				return "", err
			}
			return call(api.Get(ctx, "/issues/search", q))
		},
	}
}

// ---- get_issue ----

type getIssueArgs struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
}

func getIssue(api API) mcp.Tool {
	return mcp.Tool{
		Name: "get_issue",
		Description: "Get one issue by its UUID or readable key such as CORE-12. Returns the issue with the " +
			"permissions of the user and the transitions available. organization_id is only needed when the key " +
			"exists in several organizations of the user. " + scopeReadNote,
		InputSchema: schema(map[string]any{
			"id":              stringProp("Issue UUID or readable key, for example CORE-12.", maxIssueRef),
			"organization_id": uuidProp("Organization, only needed when the key is ambiguous."),
		}, "id"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a getIssueArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			ref, err := issueRef(a.ID)
			if err != nil {
				return "", err
			}
			q := url.Values{}
			if a.OrganizationID != "" {
				if err := requireUUID("organization_id", a.OrganizationID); err != nil {
					return "", err
				}
				q.Set("organization_id", a.OrganizationID)
			}
			return call(api.Get(ctx, "/issues/"+url.PathEscape(ref), q))
		},
	}
}

// ---- create_issue ----

type createIssueArgs struct {
	ProjectID   string `json:"project_id"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	IssueTypeID string `json:"issue_type_id"`
	PriorityID  string `json:"priority_id"`
	AssigneeID  string `json:"assignee_id"`
	ParentID    string `json:"parent_id"`
	DueDate     string `json:"due_date"`
}

// createIssueBody is the JSON sent to POST /issues. Optional fields are omitted when empty.
type createIssueBody struct {
	ProjectID   *string `json:"project_id,omitempty"`
	Summary     string  `json:"summary"`
	Description string  `json:"description"`
	IssueTypeID *string `json:"issue_type_id,omitempty"`
	PriorityID  *string `json:"priority_id,omitempty"`
	AssigneeID  *string `json:"assignee_id,omitempty"`
	ParentID    *string `json:"parent_id,omitempty"`
	DueDate     *string `json:"due_date,omitempty"`
}

func createIssue(api API) mcp.Tool {
	return mcp.Tool{
		Name: "create_issue",
		Description: "Create an issue. summary and description (Markdown) are required. When project_id is " +
			"omitted the server default project is used; type, priority and assignee default to the project " +
			"settings. The user must be allowed to create issues in the project. " + scopeWriteNote,
		InputSchema: schema(map[string]any{
			"project_id":    uuidProp("Project of the issue. Omit to use the server default project."),
			"summary":       stringProp("Short title.", maxSummary),
			"description":   stringProp("Markdown description.", maxDescription),
			"issue_type_id": uuidProp("Issue type from the project catalogue. Omit for the project default."),
			"priority_id":   uuidProp("Priority from the organization catalogue. Omit for the default."),
			"assignee_id":   uuidProp("Assignee. Omit to apply the project's default assignee policy."),
			"parent_id":     uuidV4Prop("Parent issue UUID (version 4), to create a sub-task."),
			"due_date":      map[string]any{"type": "string", "format": "date", "description": "Due date, YYYY-MM-DD."},
		}, "summary", "description"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a createIssueArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			if err := checkLength("summary", a.Summary, minSummary, maxSummary); err != nil {
				return "", err
			}
			if err := checkLength("description", a.Description, minDescription, maxDescription); err != nil {
				return "", err
			}
			body := createIssueBody{
				Summary:     a.Summary,
				Description: a.Description,
			}
			optional := []struct {
				name  string
				value string
				dst   **string
			}{
				{"project_id", a.ProjectID, &body.ProjectID},
				{"issue_type_id", a.IssueTypeID, &body.IssueTypeID},
				{"priority_id", a.PriorityID, &body.PriorityID},
				{"assignee_id", a.AssigneeID, &body.AssigneeID},
			}
			for _, o := range optional {
				if o.value == "" {
					continue
				}
				if err := requireUUID(o.name, o.value); err != nil {
					return "", err
				}
				v := o.value
				*o.dst = &v
			}
			// The issue API accepts only version 4 UUIDs for parent_id.
			if a.ParentID != "" {
				if err := requireUUIDv4("parent_id", a.ParentID); err != nil {
					return "", err
				}
				v := a.ParentID
				body.ParentID = &v
			}
			if a.DueDate != "" {
				if _, err := time.Parse(dateLayout, a.DueDate); err != nil {
					return "", errors.New("due_date must be a date in the form YYYY-MM-DD")
				}
				v := a.DueDate
				body.DueDate = &v
			}
			return call(api.Post(ctx, "/issues", nil, body))
		},
	}
}

// ---- add_comment ----

type addCommentArgs struct {
	IssueID        string `json:"issue_id"`
	Body           string `json:"body"`
	ParentID       string `json:"parent_id"`
	OrganizationID string `json:"organization_id"`
}

// commentBody is the JSON sent to POST /issues/{id}/comments. Visibility is always public here.
type commentBody struct {
	Body     string  `json:"body"`
	ParentID *string `json:"parent_id,omitempty"`
}

func addComment(api API) mcp.Tool {
	return mcp.Tool{
		Name: "add_comment",
		Description: "Add a public comment, or a reply when parent_id is given, to an issue. Internal comments " +
			"cannot be created through this server. Mentions use the syntax @[Name](user:UUID). " + scopeWriteNote,
		InputSchema: schema(map[string]any{
			"issue_id":        stringProp("Issue UUID or readable key, for example CORE-12.", maxIssueRef),
			"body":            stringProp("Comment text.", maxCommentBody),
			"parent_id":       uuidProp("Comment to reply to (UUID of a comment of the same issue)."),
			"organization_id": uuidProp("Organization, only needed when the key is ambiguous."),
		}, "issue_id", "body"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a addCommentArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			ref, err := issueRef(a.IssueID)
			if err != nil {
				return "", err
			}
			if err := checkLength("body", a.Body, minCommentBody, maxCommentBody); err != nil {
				return "", err
			}
			body := commentBody{Body: a.Body}
			if a.ParentID != "" {
				if err := requireUUID("parent_id", a.ParentID); err != nil {
					return "", err
				}
				v := a.ParentID
				body.ParentID = &v
			}
			q := url.Values{}
			if a.OrganizationID != "" {
				if err := requireUUID("organization_id", a.OrganizationID); err != nil {
					return "", err
				}
				q.Set("organization_id", a.OrganizationID)
			}
			return call(api.Post(ctx, "/issues/"+url.PathEscape(ref)+"/comments", q, body))
		},
	}
}

// ---- shared helpers ----

// call turns an API answer into the text returned to the model.
func call(body json.RawMessage, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// decodeArgs reads the arguments object. Unknown fields are rejected so typos are reported instead of ignored.
func decodeArgs(raw json.RawMessage, dst any) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid arguments: %v", err)
	}
	return nil
}

func requireUUID(name, value string) error {
	if _, err := uuid.Parse(value); err != nil {
		return fmt.Errorf("%s must be a UUID", name)
	}
	return nil
}

// uuidV4Pattern is the canonical form the issue API checks with its uuid4 rule.
var uuidV4Pattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-4[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

// requireUUIDv4 accepts only canonical RFC 4122 version 4 UUIDs, the rule the issue API applies to parent_id.
func requireUUIDv4(name, value string) error {
	if !uuidV4Pattern.MatchString(value) {
		return fmt.Errorf("%s must be a UUID version 4", name)
	}
	return nil
}

func uuidV4Prop(description string) map[string]any {
	return map[string]any{"type": "string", "format": "uuid", "pattern": uuidV4Pattern.String(), "description": description}
}

// issueRef accepts an issue UUID or a readable key such as CORE-12 and rejects anything that could change the path.
func issueRef(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", errors.New("id is required: an issue UUID or key such as CORE-12")
	}
	if utf8.RuneCountInString(value) > maxIssueRef {
		return "", fmt.Errorf("id must be at most %d characters", maxIssueRef)
	}
	if strings.ContainsAny(value, "/?#% \t\r\n") {
		return "", errors.New("id must be an issue UUID or a key such as CORE-12")
	}
	return value, nil
}

func checkLength(name, value string, minRunes, maxRunes int) error {
	n := utf8.RuneCountInString(value)
	if n < minRunes {
		return fmt.Errorf("%s must have at least %d characters", name, minRunes)
	}
	if n > maxRunes {
		return fmt.Errorf("%s must have at most %d characters", name, maxRunes)
	}
	return nil
}

func setIfNotEmpty(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

// setPaging adds page and page_size when they are given. Zero means "use the server default".
func setPaging(q url.Values, page, pageSize int) error {
	if page < 0 {
		return errors.New("page must be 1 or more")
	}
	if pageSize < 0 || pageSize > maxPageSize {
		return fmt.Errorf("page_size must be between 1 and %d", maxPageSize)
	}
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		q.Set("page_size", strconv.Itoa(pageSize))
	}
	return nil
}

func schema(properties map[string]any, required ...string) map[string]any {
	s := map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func stringProp(description string, maxLen int) map[string]any {
	return map[string]any{"type": "string", "description": description, "maxLength": maxLen}
}

func uuidProp(description string) map[string]any {
	return map[string]any{"type": "string", "format": "uuid", "description": description}
}

func intProp(description string, minimum, maximum int) map[string]any {
	p := map[string]any{"type": "integer", "description": description, "minimum": minimum}
	if maximum > 0 {
		p["maximum"] = maximum
	}
	return p
}
