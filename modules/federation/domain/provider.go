// Package domain holds the rules of the federated sign-in: the providers, the single-use pending records of an
// authorization, the identities that link a provider account to a user, and the safe redirect paths.
package domain

// Provider names a federated sign-in provider. The value is the stable id used in URLs and in the database.
type Provider string

const (
	ProviderGitHub    Provider = "github"
	ProviderGoogle    Provider = "google"
	ProviderMicrosoft Provider = "microsoft"
	ProviderGitLab    Provider = "gitlab"
)

// AllProviders lists every supported provider in display order.
var AllProviders = []Provider{ProviderGitHub, ProviderGoogle, ProviderMicrosoft, ProviderGitLab}

// ParseProvider returns the provider of an id, or false for an unknown id.
func ParseProvider(id string) (Provider, bool) {
	for _, p := range AllProviders {
		if string(p) == id {
			return p, true
		}
	}
	return "", false
}

// DisplayName is the name shown to the user.
func (p Provider) DisplayName() string {
	switch p {
	case ProviderGitHub:
		return "GitHub"
	case ProviderGoogle:
		return "Google"
	case ProviderMicrosoft:
		return "Microsoft"
	case ProviderGitLab:
		return "GitLab"
	}
	return string(p)
}

// RequiresVerifiedEmail says whether the provider must vouch for the address before an account is created or
// linked by it. Microsoft does not expose an email_verified claim; its tenant manages the addresses, so only the
// presence of the address is required there.
func (p Provider) RequiresVerifiedEmail() bool {
	return p != ProviderMicrosoft
}
