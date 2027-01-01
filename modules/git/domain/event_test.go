package domain

import (
	"errors"
	"strings"
	"testing"
)

const githubPushBody = `{
  "ref": "refs/heads/feature/KAN-7-login",
  "commits": [
    {"id": "abc123", "message": "KAN-12: fix login\n\nlong body", "url": "https://github.com/acme/app/commit/abc123"},
    {"id": "def456", "message": "no key here", "url": "javascript:alert(1)"}
  ]
}`

func TestParseGitHubPush(t *testing.T) {
	refs, handled, err := ParseEvent(ProviderGitHub, "push", []byte(githubPushBody))
	if err != nil || !handled {
		t.Fatalf("ParseEvent() handled=%v err=%v", handled, err)
	}
	if len(refs) != 3 {
		t.Fatalf("got %d references, want 3 (branch + 2 commits)", len(refs))
	}
	branch := refs[0]
	if branch.Kind != KindBranch || branch.Ref != "feature/KAN-7-login" || branch.URL != "" {
		t.Fatalf("branch reference = %+v", branch)
	}
	commit := refs[1]
	if commit.Kind != KindCommit || commit.Ref != "abc123" || commit.Title != "KAN-12: fix login" {
		t.Fatalf("commit reference = %+v", commit)
	}
	if commit.URL != "https://github.com/acme/app/commit/abc123" {
		t.Fatalf("commit URL = %q", commit.URL)
	}
	if refs[2].URL != "" {
		t.Fatalf("a javascript: URL must not be stored, got %q", refs[2].URL)
	}
}

func TestParseTagPushIsNotBranch(t *testing.T) {
	refs, handled, err := ParseEvent(ProviderGitHub, "push", []byte(`{"ref":"refs/tags/v1.0","commits":[]}`))
	if err != nil || !handled {
		t.Fatalf("ParseEvent() handled=%v err=%v", handled, err)
	}
	if len(refs) != 0 {
		t.Fatalf("a tag push must link nothing, got %+v", refs)
	}
}

func TestParseGitHubPullRequest(t *testing.T) {
	body := `{"action":"opened","pull_request":{"number":42,"title":"Fix KAN-12","body":"details",
		"html_url":"https://github.com/acme/app/pull/42","head":{"ref":"kan-12-fix"}}}`
	refs, handled, err := ParseEvent(ProviderGitHub, "pull_request", []byte(body))
	if err != nil || !handled {
		t.Fatalf("ParseEvent() handled=%v err=%v", handled, err)
	}
	if len(refs) != 1 {
		t.Fatalf("got %d references, want 1", len(refs))
	}
	pr := refs[0]
	if pr.Kind != KindPullRequest || pr.Ref != "42" || pr.Title != "Fix KAN-12" {
		t.Fatalf("pull request reference = %+v", pr)
	}
	if !strings.Contains(pr.Text, "kan-12-fix") || !strings.Contains(pr.Text, "details") {
		t.Fatalf("the scanned text must include the branch and the body, got %q", pr.Text)
	}
}

func TestParseGitLabMergeRequest(t *testing.T) {
	body := `{"object_kind":"merge_request","object_attributes":{"iid":5,"title":"KAN-9 refactor",
		"description":"","url":"https://gitlab.com/acme/app/-/merge_requests/5","source_branch":"x"}}`
	refs, handled, err := ParseEvent(ProviderGitLab, "Merge Request Hook", []byte(body))
	if err != nil || !handled {
		t.Fatalf("ParseEvent() handled=%v err=%v", handled, err)
	}
	if len(refs) != 1 || refs[0].Kind != KindMergeRequest || refs[0].Ref != "5" {
		t.Fatalf("merge request references = %+v", refs)
	}
}

func TestParseGitLabPush(t *testing.T) {
	body := `{"object_kind":"push","ref":"refs/heads/main","commits":[{"id":"9f1","message":"KAN-2 done","url":"https://gitlab.com/c/9f1"}]}`
	refs, handled, err := ParseEvent(ProviderGitLab, "Push Hook", []byte(body))
	if err != nil || !handled {
		t.Fatalf("ParseEvent() handled=%v err=%v", handled, err)
	}
	if len(refs) != 2 || refs[1].Kind != KindCommit || refs[1].URL != "https://gitlab.com/c/9f1" {
		t.Fatalf("gitlab push references = %+v", refs)
	}
}

func TestParseIgnoredEvents(t *testing.T) {
	for _, tc := range []struct {
		provider Provider
		event    string
	}{
		{ProviderGitHub, "ping"},
		{ProviderGitHub, "issues"},
		{ProviderGitLab, "Pipeline Hook"},
		{ProviderGitLab, "push"},
	} {
		refs, handled, err := ParseEvent(tc.provider, tc.event, []byte(`{}`))
		if err != nil || handled || refs != nil {
			t.Fatalf("%s/%s: handled=%v err=%v refs=%v, want ignored", tc.provider, tc.event, handled, err, refs)
		}
	}
}

func TestParseInvalidJSON(t *testing.T) {
	_, _, err := ParseEvent(ProviderGitHub, "push", []byte("{not json"))
	if !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("err = %v, want ErrInvalidPayload", err)
	}
}

func TestSafeURL(t *testing.T) {
	cases := map[string]string{
		"https://github.com/a/b":   "https://github.com/a/b",
		"  http://example.com/x  ": "http://example.com/x",
		"javascript:alert(1)":      "",
		"ftp://example.com/file":   "",
		"https://":                 "",
		"":                         "",
		"/relative/path":           "",
		"https://x.test/" + strings.Repeat("a", MaxURLLen): "",
	}
	for raw, want := range cases {
		if got := SafeURL(raw); got != want {
			t.Errorf("SafeURL(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestCredentialAndDeliveryHeaders(t *testing.T) {
	if CredentialHeader(ProviderGitHub) != GitHubCredentialHdr || CredentialHeader(ProviderGitLab) != GitLabCredentialHdr {
		t.Fatal("credential headers do not match the provider")
	}
	if DeliveryHeader(ProviderGitHub) != GitHubDeliveryHdr || DeliveryHeader(ProviderGitLab) != GitLabDeliveryHdr {
		t.Fatal("delivery headers do not match the provider")
	}
	if EventHeader(ProviderGitHub) != GitHubEventHeader || EventHeader(ProviderGitLab) != GitLabEventHeader {
		t.Fatal("event headers do not match the provider")
	}
}
