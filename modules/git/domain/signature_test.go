package domain

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func githubSignature(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return GitHubSignaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyGitHub(t *testing.T) {
	body := []byte(`{"ref":"refs/heads/main"}`)
	good := githubSignature("s3cret", body)

	cases := []struct {
		name   string
		secret string
		header string
		body   []byte
		want   bool
	}{
		{"valid signature", "s3cret", good, body, true},
		{"body changed", "s3cret", good, []byte(`{"ref":"x"}`), false},
		{"wrong secret", "other", good, body, false},
		{"missing prefix", "s3cret", good[len(GitHubSignaturePrefix):], body, false},
		{"not hex", "s3cret", GitHubSignaturePrefix + "zz", body, false},
		{"empty header", "s3cret", "", body, false},
		{"empty secret never verifies", "", githubSignature("", body), body, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := VerifyGitHub(tc.secret, tc.header, tc.body); got != tc.want {
				t.Fatalf("VerifyGitHub() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestVerifyGitLab(t *testing.T) {
	if !VerifyGitLab("token-1", "token-1") {
		t.Fatal("equal tokens must verify")
	}
	if VerifyGitLab("token-1", "token-2") {
		t.Fatal("different tokens must not verify")
	}
	if VerifyGitLab("token-1", "") {
		t.Fatal("an empty token must not verify")
	}
	if VerifyGitLab("", "") {
		t.Fatal("an empty secret must never verify")
	}
}

func TestVerifyDispatchesByProvider(t *testing.T) {
	body := []byte("{}")
	if !Verify(ProviderGitHub, "k", githubSignature("k", body), body) {
		t.Fatal("github credential must verify through Verify")
	}
	if !Verify(ProviderGitLab, "k", "k", body) {
		t.Fatal("gitlab credential must verify through Verify")
	}
	if Verify(Provider("bitbucket"), "k", "k", body) {
		t.Fatal("an unknown provider must never verify")
	}
}
