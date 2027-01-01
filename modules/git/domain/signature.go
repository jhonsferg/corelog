package domain

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// GitHubSignaturePrefix starts the X-Hub-Signature-256 header value.
const GitHubSignaturePrefix = "sha256="

// VerifyGitHub checks an X-Hub-Signature-256 header: the HMAC-SHA256 of the raw body with the secret, in hex after
// the sha256= prefix. The comparison is constant time.
func VerifyGitHub(secret string, header string, body []byte) bool {
	if secret == "" || !strings.HasPrefix(header, GitHubSignaturePrefix) {
		return false
	}
	got, err := hex.DecodeString(strings.TrimPrefix(header, GitHubSignaturePrefix))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

// VerifyGitLab checks an X-Gitlab-Token header, which carries the secret itself. The comparison is constant time.
func VerifyGitLab(secret string, token string) bool {
	if secret == "" || token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(secret), []byte(token)) == 1
}

// Verify checks the credential header of a delivery for the provider of the connection.
func Verify(provider Provider, secret string, credential string, body []byte) bool {
	switch provider {
	case ProviderGitHub:
		return VerifyGitHub(secret, credential, body)
	case ProviderGitLab:
		return VerifyGitLab(secret, credential)
	default:
		return false
	}
}
