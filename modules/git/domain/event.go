package domain

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
)

// LinkKind is what a link points to.
type LinkKind string

const (
	KindCommit       LinkKind = "commit"
	KindBranch       LinkKind = "branch"
	KindPullRequest  LinkKind = "pull_request"
	KindMergeRequest LinkKind = "merge_request"
)

// Event names sent by the providers in their event header.
const (
	GitHubEventHeader   = "X-GitHub-Event"
	GitHubDeliveryHdr   = "X-GitHub-Delivery"
	GitHubCredentialHdr = "X-Hub-Signature-256"
	GitLabEventHeader   = "X-Gitlab-Event"
	GitLabDeliveryHdr   = "X-Gitlab-Event-UUID"
	GitLabCredentialHdr = "X-Gitlab-Token"

	githubEventPush        = "push"
	githubEventPullRequest = "pull_request"
	gitlabEventPush        = "Push Hook"
	gitlabEventMergeReq    = "Merge Request Hook"
	branchPrefix           = "refs/heads/"
)

// Reference is one commit, branch or pull/merge request of a payload. Text is read for issue keys and never stored.
type Reference struct {
	Kind  LinkKind
	Ref   string
	Title string
	URL   string
	Text  string
}

// CredentialHeader names the header that carries the signature or token of a provider.
func CredentialHeader(p Provider) string {
	if p == ProviderGitLab {
		return GitLabCredentialHdr
	}
	return GitHubCredentialHdr
}

// DeliveryHeader names the header that carries the delivery identifier of a provider.
func DeliveryHeader(p Provider) string {
	if p == ProviderGitLab {
		return GitLabDeliveryHdr
	}
	return GitHubDeliveryHdr
}

// EventHeader names the header that carries the event name of a provider.
func EventHeader(p Provider) string {
	if p == ProviderGitLab {
		return GitLabEventHeader
	}
	return GitHubEventHeader
}

// ParseEvent reduces the payload of a provider event to references. handled is false for events that cannot link
// anything (ping, tags, other event types); those are acknowledged and ignored.
func ParseEvent(p Provider, event string, body []byte) (refs []Reference, handled bool, err error) {
	switch {
	case p == ProviderGitHub && event == githubEventPush,
		p == ProviderGitLab && event == gitlabEventPush:
		refs, err = parsePush(body)
	case p == ProviderGitHub && event == githubEventPullRequest:
		refs, err = parseGitHubPullRequest(body)
	case p == ProviderGitLab && event == gitlabEventMergeReq:
		refs, err = parseGitLabMergeRequest(body)
	default:
		return nil, false, nil
	}
	if err != nil {
		return nil, false, ErrInvalidPayload
	}
	return refs, true, nil

}

// pushPayload is the part of a GitHub or GitLab push event that links use. Both providers name the same fields.
type pushPayload struct {
	Ref     string `json:"ref"`
	Commits []struct {
		ID      string `json:"id"`
		Message string `json:"message"`
		URL     string `json:"url"`
	} `json:"commits"`
}

func parsePush(body []byte) ([]Reference, error) {
	var in pushPayload
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, err
	}
	var refs []Reference
	if branch, ok := strings.CutPrefix(in.Ref, branchPrefix); ok && branch != "" {
		name := Clip(branch, MaxRefLen)
		refs = append(refs, Reference{Kind: KindBranch, Ref: name, Title: name, Text: branch})
	}
	for _, c := range in.Commits {
		if c.ID == "" {
			continue
		}
		refs = append(refs, Reference{
			Kind: KindCommit, Ref: Clip(c.ID, MaxRefLen), Title: FirstLine(c.Message),
			URL: SafeURL(c.URL), Text: c.Message,
		})
	}
	return refs, nil
}

type githubPullRequestPayload struct {
	PullRequest struct {
		Number  int    `json:"number"`
		Title   string `json:"title"`
		Body    string `json:"body"`
		HTMLURL string `json:"html_url"`
		Head    struct {
			Ref string `json:"ref"`
		} `json:"head"`
	} `json:"pull_request"`
}

func parseGitHubPullRequest(body []byte) ([]Reference, error) {
	var in githubPullRequestPayload
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, err
	}
	pr := in.PullRequest
	if pr.Number < 1 {
		return nil, nil
	}
	return []Reference{{
		Kind: KindPullRequest, Ref: strconv.Itoa(pr.Number), Title: Clip(pr.Title, MaxTitleLen), URL: SafeURL(pr.HTMLURL),
		Text: pr.Title + "\n" + pr.Body + "\n" + pr.Head.Ref,
	}}, nil
}

type gitlabMergeRequestPayload struct {
	ObjectAttributes struct {
		IID          int    `json:"iid"`
		Title        string `json:"title"`
		Description  string `json:"description"`
		URL          string `json:"url"`
		SourceBranch string `json:"source_branch"`
	} `json:"object_attributes"`
}

func parseGitLabMergeRequest(body []byte) ([]Reference, error) {
	var in gitlabMergeRequestPayload
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, err
	}
	mr := in.ObjectAttributes
	if mr.IID < 1 {
		return nil, nil
	}
	return []Reference{{
		Kind: KindMergeRequest, Ref: strconv.Itoa(mr.IID), Title: Clip(mr.Title, MaxTitleLen), URL: SafeURL(mr.URL),
		Text: mr.Title + "\n" + mr.Description + "\n" + mr.SourceBranch,
	}}, nil
}

// SafeURL returns the URL when it is an absolute http or https address of a sane length, and an empty string for
// anything else, so only web links are ever stored.
func SafeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > MaxURLLen {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return raw
}
