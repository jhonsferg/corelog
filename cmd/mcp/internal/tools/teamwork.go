package tools

// Tools that let several agents coordinate work on the same project: claiming an issue, reading boards and sprints,
// running workflow transitions, linking issues, logging time and leaving handoff notes. Each one maps to one endpoint
// of openapi.yaml and follows the same rules as the tools in tools.go.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/cmd/mcp/internal/corelog"
	"github.com/jhonsferg/corelog/cmd/mcp/internal/mcp"
)

// Limits from openapi.yaml (and the transition handler for the transition id).
const (
	maxTransitionID    = 64
	maxLinkTarget      = 255
	maxWorkTimeText    = 60
	maxWorkDescription = 5000
	maxWorkSeconds     = 259200 // 3 days of 24 hours
	maxRemainingValue  = 60
	// handoffPrefix starts every note written by handoff_note, so the next agent can find it with a text search.
	handoffPrefix = "Handoff: "
)

// linkKinds are the kinds accepted by POST /issues/{id}/links.
var linkKinds = []string{"blocks", "relates", "duplicates", "clones", "causes", "implements"}

// remainingModes are the modes accepted by the remaining object of POST /issues/{issue}/worklogs.
var remainingModes = []string{"auto", "set", "reduce", "leave"}

// teamworkTools returns the coordination tools, bound to api.
func teamworkTools(api API) []mcp.Tool {
	return []mcp.Tool{
		claimIssue(api),
		listBoards(api),
		listSprints(api),
		listTransitions(api),
		runTransition(api),
		linkIssues(api),
		logWork(api),
		handoffNote(api),
	}
}

// ---- claim_issue ----

func claimIssue(api API) mcp.Tool {
	return mcp.Tool{
		Name: "claim_issue",
		Description: "Claim an issue so that other agents know you are working on it. Fails with a clear error when " +
			"another user or agent already holds it; in that case pick another issue instead of retrying. Run this " +
			"before starting work on an issue. " + scopeWriteNote,
		InputSchema: schema(map[string]any{
			"id":              stringProp("Issue UUID or readable key, for example CORE-12.", maxIssueRef),
			"organization_id": uuidProp("Organization, only needed when the key is ambiguous."),
		}, "id"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a issueRefArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			ref, err := issueRef(a.ID)
			if err != nil {
				return "", err
			}
			q, err := orgQuery(a.OrganizationID)
			if err != nil {
				return "", err
			}
			body, err := api.Post(ctx, "/issues/"+url.PathEscape(ref)+"/claim", q, nil)
			if err != nil {
				return "", claimError(ref, err)
			}
			return string(body), nil
		},
	}
}

// claimError turns the 409 of a claim into a message that tells the agent to choose another issue.
func claimError(ref string, err error) error {
	var apiErr *corelog.APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusConflict {
		return fmt.Errorf("%s is already claimed by someone else. Do not retry this issue: pick another issue "+
			"(for example with search_issues) and claim that one instead", ref)
	}
	return err
}

// ---- list_boards ----

type listBoardsArgs struct {
	ProjectID string `json:"project_id"`
}

func listBoards(api API) mcp.Tool {
	return mcp.Tool{
		Name: "list_boards",
		Description: "List the boards of a project the token's user can see. The main board comes first. Returns data " +
			"with each board's id, name, type and column count. " + scopeReadNote,
		InputSchema: schema(map[string]any{
			"project_id": uuidProp("Project whose boards are listed."),
		}, "project_id"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a listBoardsArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			id, err := canonicalUUID("project_id", a.ProjectID)
			if err != nil {
				return "", err
			}
			return call(api.Get(ctx, "/projects/"+id+"/boards", nil))
		},
	}
}

// ---- list_sprints ----

type listSprintsArgs struct {
	ProjectID string `json:"project_id"`
}

func listSprints(api API) mcp.Tool {
	return mcp.Tool{
		Name: "list_sprints",
		Description: "List the sprints of a project the token's user can see: planned, active and closed. Returns data. " +
			scopeReadNote,
		InputSchema: schema(map[string]any{
			"project_id": uuidProp("Project whose sprints are listed."),
		}, "project_id"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a listSprintsArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			id, err := canonicalUUID("project_id", a.ProjectID)
			if err != nil {
				return "", err
			}
			return call(api.Get(ctx, "/sprints", url.Values{"project_id": {id}}))
		},
	}
}

// ---- list_transitions ----

// issueRefArgs is the argument shape shared by the tools that address one issue.
type issueRefArgs struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
}

func listTransitions(api API) mcp.Tool {
	return mcp.Tool{
		Name: "list_transitions",
		Description: "List the workflow transitions the token's user can run on an issue now, in workflow order. Each " +
			"gives the target status and what must be supplied to run it (required_fields, requires_comment, " +
			"requires_resolution, requires_assignee). Use the id as transition_id in run_transition. " + scopeReadNote,
		InputSchema: schema(map[string]any{
			"id":              stringProp("Issue UUID or readable key, for example CORE-12.", maxIssueRef),
			"organization_id": uuidProp("Organization, only needed when the key is ambiguous."),
		}, "id"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a issueRefArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			ref, err := issueRef(a.ID)
			if err != nil {
				return "", err
			}
			q, err := orgQuery(a.OrganizationID)
			if err != nil {
				return "", err
			}
			return call(api.Get(ctx, "/issues/"+url.PathEscape(ref)+"/transitions", q))
		},
	}
}

// ---- run_transition ----

type runTransitionArgs struct {
	ID               string            `json:"id"`
	OrganizationID   string            `json:"organization_id"`
	TransitionID     string            `json:"transition_id"`
	Fields           map[string]string `json:"fields"`
	Comment          string            `json:"comment"`
	ResolutionID     string            `json:"resolution_id"`
	AssigneeID       string            `json:"assignee_id"`
	ExpectedStatusID string            `json:"expected_status_id"`
}

// runTransitionBody is the JSON sent to POST /issues/{id}/transitions. Optional fields are omitted when empty.
type runTransitionBody struct {
	TransitionID     string            `json:"transition_id"`
	Fields           map[string]string `json:"fields,omitempty"`
	Comment          string            `json:"comment,omitempty"`
	ResolutionID     *string           `json:"resolution_id,omitempty"`
	AssigneeID       *string           `json:"assignee_id,omitempty"`
	ExpectedStatusID *string           `json:"expected_status_id,omitempty"`
}

func runTransition(api API) mcp.Tool {
	return mcp.Tool{
		Name: "run_transition",
		Description: "Run a workflow transition from list_transitions on an issue. Supply the fields, comment, " +
			"resolution or assignee the transition requires. Send expected_status_id with the status you read " +
			"to avoid racing another change: if the issue moved, the call fails with a conflict and you must read " +
			"the issue again. " + scopeWriteNote,
		InputSchema: schema(map[string]any{
			"id":              stringProp("Issue UUID or readable key, for example CORE-12.", maxIssueRef),
			"organization_id": uuidProp("Organization, only needed when the key is ambiguous."),
			"transition_id":   stringProp("Id of a transition returned by list_transitions.", maxTransitionID),
			"fields": map[string]any{
				"type":                 "object",
				"description":          "Values of the fields the transition requires. Standard fields: story_points, due_date, start_date (YYYY-MM-DD), flagged. Custom fields: cf_ followed by 32 hexadecimal digits.",
				"additionalProperties": map[string]any{"type": "string"},
			},
			"comment":            stringProp("Comment stored with the transition, for example the result of the work.", maxCommentBody),
			"resolution_id":      uuidProp("Resolution, when the transition requires one. Omit for the organization's Done resolution."),
			"assignee_id":        uuidProp("Assignee, when the transition requires one."),
			"expected_status_id": uuidProp("Status you read for the issue. The transition fails with a conflict if the issue is in another status."),
		}, "id", "transition_id"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a runTransitionArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			ref, err := issueRef(a.ID)
			if err != nil {
				return "", err
			}
			if n := len(a.TransitionID); n == 0 || n > maxTransitionID {
				return "", fmt.Errorf("transition_id is required and must be at most %d characters", maxTransitionID)
			}
			if err := checkLength("comment", a.Comment, 0, maxCommentBody); err != nil {
				return "", err
			}
			body := runTransitionBody{TransitionID: a.TransitionID, Comment: a.Comment}
			if len(a.Fields) > 0 {
				body.Fields = a.Fields
			}
			if body.ResolutionID, err = optionalUUID("resolution_id", a.ResolutionID); err != nil {
				return "", err
			}
			if body.AssigneeID, err = optionalUUID("assignee_id", a.AssigneeID); err != nil {
				return "", err
			}
			if body.ExpectedStatusID, err = optionalUUID("expected_status_id", a.ExpectedStatusID); err != nil {
				return "", err
			}
			q, err := orgQuery(a.OrganizationID)
			if err != nil {
				return "", err
			}
			out, err := api.Post(ctx, "/issues/"+url.PathEscape(ref)+"/transitions", q, body)
			if err != nil {
				return "", transitionError(err)
			}
			return string(out), nil
		},
	}
}

// transitionError explains the 409 of a transition: the issue changed after the agent read it.
func transitionError(err error) error {
	var apiErr *corelog.APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusConflict {
		return errors.New("the issue changed after it was read (issue.status_conflict): read it again with get_issue " +
			"or list_transitions, then decide whether the transition still applies")
	}
	return err
}

// ---- link_issues ----

type linkIssuesArgs struct {
	ID             string `json:"id"`
	Target         string `json:"target"`
	Kind           string `json:"kind"`
	OrganizationID string `json:"organization_id"`
}

// linkBody is the JSON sent to POST /issues/{id}/links.
type linkBody struct {
	Target string `json:"target"`
	Kind   string `json:"kind"`
}

func linkIssues(api API) mcp.Tool {
	return mcp.Tool{
		Name: "link_issues",
		Description: "Link an issue to another one. kind is blocks (the issue blocks the target), relates, duplicates, " +
			"clones, causes or implements. Links to the issue itself, duplicate pairs and blocking cycles are refused. " +
			scopeWriteNote,
		InputSchema: schema(map[string]any{
			"id":              stringProp("Source issue: UUID or readable key, for example CORE-12.", maxIssueRef),
			"target":          stringProp("Target issue: UUID or readable key, in the same organization.", maxLinkTarget),
			"kind":            enumProp("Kind of link, seen from the source issue.", linkKinds...),
			"organization_id": uuidProp("Organization, only needed when the key is ambiguous."),
		}, "id", "target", "kind"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a linkIssuesArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			ref, err := issueRef(a.ID)
			if err != nil {
				return "", err
			}
			target := strings.TrimSpace(a.Target)
			if err := checkLength("target", target, 1, maxLinkTarget); err != nil {
				return "", err
			}
			if !slices.Contains(linkKinds, a.Kind) {
				return "", fmt.Errorf("kind must be one of %s", strings.Join(linkKinds, ", "))
			}
			q, err := orgQuery(a.OrganizationID)
			if err != nil {
				return "", err
			}
			return call(api.Post(ctx, "/issues/"+url.PathEscape(ref)+"/links", q, linkBody{Target: target, Kind: a.Kind}))
		},
	}
}

// ---- log_work ----

type logWorkArgs struct {
	IssueID          string        `json:"issue_id"`
	TimeSpent        string        `json:"time_spent"`
	TimeSpentSeconds *int64        `json:"time_spent_seconds"`
	StartedAt        string        `json:"started_at"`
	Description      string        `json:"description"`
	Remaining        *remainingArg `json:"remaining"`
}

type remainingArg struct {
	Mode         string `json:"mode"`
	Value        string `json:"value"`
	ValueSeconds *int64 `json:"value_seconds"`
}

// logWorkBody is the JSON sent to POST /issues/{issue}/worklogs. Optional fields are omitted when empty.
type logWorkBody struct {
	TimeSpent        *string        `json:"time_spent,omitempty"`
	TimeSpentSeconds *int64         `json:"time_spent_seconds,omitempty"`
	StartedAt        *string        `json:"started_at,omitempty"`
	Description      string         `json:"description,omitempty"`
	Remaining        *remainingBody `json:"remaining,omitempty"`
}

type remainingBody struct {
	Mode         string  `json:"mode,omitempty"`
	Value        *string `json:"value,omitempty"`
	ValueSeconds *int64  `json:"value_seconds,omitempty"`
}

func logWork(api API) mcp.Tool {
	return mcp.Tool{
		Name: "log_work",
		Description: "Log time spent on an issue. Give exactly one of time_spent (text such as 1h 30m) or " +
			"time_spent_seconds. remaining.mode says how the remaining estimate changes: auto (default), set, reduce " +
			"or leave. The issue must be given by UUID for this tool. " + scopeWriteNote,
		InputSchema: schema(map[string]any{
			"issue_id":           uuidProp("Issue UUID. Readable keys are not accepted here; use get_issue to find the UUID."),
			"time_spent":         stringProp("Duration as text, such as 1w 2d 3h 30m, using the organization's working hours.", maxWorkTimeText),
			"time_spent_seconds": intProp("Duration in seconds, from 1 to 259200 (3 days).", 1, maxWorkSeconds),
			"started_at":         map[string]any{"type": "string", "format": "date-time", "description": "When the work started, RFC 3339. Defaults to now."},
			"description":        stringProp("What was done.", maxWorkDescription),
			"remaining": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"description":          "How the remaining estimate changes.",
				"properties": map[string]any{
					"mode":          enumProp("auto reduces the estimate by the logged time; set replaces it with value; reduce subtracts value; leave does not touch it.", remainingModes...),
					"value":         stringProp("Duration for set or reduce, such as 2h. 0m is valid for set.", maxRemainingValue),
					"value_seconds": intProp("Duration in seconds for set or reduce.", 0, 0),
				},
			},
		}, "issue_id"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a logWorkArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			id, err := canonicalUUID("issue_id", a.IssueID)
			if err != nil {
				return "", err
			}
			body, err := logWorkRequest(a)
			if err != nil {
				return "", err
			}
			return call(api.Post(ctx, "/issues/"+id+"/worklogs", nil, body))
		},
	}
}

// logWorkRequest checks the arguments of log_work and builds the body.
func logWorkRequest(a logWorkArgs) (logWorkBody, error) {
	var body logWorkBody
	text := strings.TrimSpace(a.TimeSpent)
	hasText := text != ""
	hasSeconds := a.TimeSpentSeconds != nil
	if hasText == hasSeconds {
		return body, errors.New("give exactly one of time_spent or time_spent_seconds")
	}
	if hasText {
		if err := checkLength("time_spent", text, 1, maxWorkTimeText); err != nil {
			return body, err
		}
		body.TimeSpent = &text
	} else {
		if *a.TimeSpentSeconds < 1 || *a.TimeSpentSeconds > maxWorkSeconds {
			return body, fmt.Errorf("time_spent_seconds must be between 1 and %d", maxWorkSeconds)
		}
		body.TimeSpentSeconds = a.TimeSpentSeconds
	}
	if started := strings.TrimSpace(a.StartedAt); started != "" {
		if _, err := time.Parse(time.RFC3339, started); err != nil {
			return body, errors.New("started_at must be an RFC 3339 date-time such as 2026-11-27T14:00:00Z")
		}
		body.StartedAt = &started
	}
	if err := checkLength("description", a.Description, 0, maxWorkDescription); err != nil {
		return body, err
	}
	body.Description = a.Description
	if a.Remaining != nil {
		r := remainingBody{Mode: a.Remaining.Mode, ValueSeconds: a.Remaining.ValueSeconds}
		if r.Mode != "" && !slices.Contains(remainingModes, r.Mode) {
			return body, fmt.Errorf("remaining.mode must be one of %s", strings.Join(remainingModes, ", "))
		}
		if err := checkLength("remaining.value", a.Remaining.Value, 0, maxRemainingValue); err != nil {
			return body, err
		}
		if a.Remaining.Value != "" {
			v := a.Remaining.Value
			r.Value = &v
		}
		if r.ValueSeconds != nil && *r.ValueSeconds < 0 {
			return body, errors.New("remaining.value_seconds must be 0 or more")
		}
		body.Remaining = &r
	}
	return body, nil
}

// ---- handoff_note ----

type handoffNoteArgs struct {
	IssueID        string `json:"issue_id"`
	Note           string `json:"note"`
	OrganizationID string `json:"organization_id"`
}

func handoffNote(api API) mcp.Tool {
	return mcp.Tool{
		Name: "handoff_note",
		Description: "Leave a handoff note on an issue for the next person or agent: a public comment that starts with " +
			"\"Handoff:\". Use it when you stop work, with the state, what is done, and what is left. " + scopeWriteNote,
		InputSchema: schema(map[string]any{
			"issue_id":        stringProp("Issue UUID or readable key, for example CORE-12.", maxIssueRef),
			"note":            stringProp("What the next person needs to know. The Handoff: prefix is added for you.", maxCommentBody-len(handoffPrefix)),
			"organization_id": uuidProp("Organization, only needed when the key is ambiguous."),
		}, "issue_id", "note"),
		Call: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var a handoffNoteArgs
			if err := decodeArgs(raw, &a); err != nil {
				return "", err
			}
			ref, err := issueRef(a.IssueID)
			if err != nil {
				return "", err
			}
			note := strings.TrimSpace(a.Note)
			if err := checkLength("note", note, 1, maxCommentBody-len(handoffPrefix)); err != nil {
				return "", err
			}
			q, err := orgQuery(a.OrganizationID)
			if err != nil {
				return "", err
			}
			return call(api.Post(ctx, "/issues/"+url.PathEscape(ref)+"/comments", q, commentBody{Body: handoffPrefix + note}))
		},
	}
}

// ---- shared helpers ----

// orgQuery returns the organization_id query for a key that may be ambiguous. Empty means no query.
func orgQuery(orgID string) (url.Values, error) {
	q := url.Values{}
	if orgID != "" {
		if err := requireUUID("organization_id", orgID); err != nil {
			return nil, err
		}
		q.Set("organization_id", orgID)
	}
	return q, nil
}

// canonicalUUID checks a required UUID argument and returns it in the canonical lowercase form for use in a path.
func canonicalUUID(name, value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return "", fmt.Errorf("%s must be a UUID", name)
	}
	return id.String(), nil
}

func enumProp(description string, values ...string) map[string]any {
	return map[string]any{"type": "string", "description": description, "enum": values}
}

// optionalUUID checks an optional UUID argument. Empty means not sent.
func optionalUUID(name, value string) (*string, error) {
	if value == "" {
		return nil, nil
	}
	id, err := canonicalUUID(name, value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
