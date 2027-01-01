package domain

import "strings"

// Profile is what a provider says about the person who signed in, after its tokens were verified.
type Profile struct {
	// Subject is the stable identifier of the person at the provider (Microsoft: "tid/oid").
	Subject       string
	Email         string
	EmailVerified bool
	FirstName     string
	LastName      string
}

// NormalizeEmail is the form in which addresses are compared.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Check refuses a profile that cannot identify an account: no subject, no address, or an address the provider
// does not vouch for when the provider must.
func (p Profile) Check(provider Provider) error {
	if strings.TrimSpace(p.Subject) == "" {
		return ErrSignInFailed
	}
	if NormalizeEmail(p.Email) == "" {
		return ErrEmailUnverified
	}
	if provider.RequiresVerifiedEmail() && !p.EmailVerified {
		return ErrEmailUnverified
	}
	return nil
}
