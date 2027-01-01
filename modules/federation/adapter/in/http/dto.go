package http

import "github.com/jhonsferg/corelog/modules/federation/application/port"

type providerResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type providersResponse struct {
	Password  bool               `json:"password"`
	Providers []providerResponse `json:"providers"`
}

type twoFactorRequest struct {
	Code         string `json:"code" validate:"omitempty,max=16"`
	RecoveryCode string `json:"recovery_code" validate:"omitempty,max=64"`
}

type signupProfileResponse struct {
	Provider  string `json:"provider"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// phoneRequest has the shape of the phone of the registration.
type phoneRequest struct {
	Country string `json:"country" validate:"required,len=2"`
	Number  string `json:"number" validate:"required,max=32"`
}

// consentRefRequest is one accepted legal document version.
type consentRefRequest struct {
	Slug    string `json:"slug" validate:"required,max=64"`
	Version int    `json:"version" validate:"required,min=1"`
}

type signupRequest struct {
	FirstName string              `json:"first_name" validate:"max=120"`
	LastName  string              `json:"last_name" validate:"max=120"`
	Phone     *phoneRequest       `json:"phone" validate:"omitempty"`
	Locale    string              `json:"locale" validate:"max=10"`
	Consents  []consentRefRequest `json:"consents" validate:"max=50,dive"`
}

func (p *phoneRequest) toPort() *port.Phone {
	if p == nil {
		return nil
	}
	return &port.Phone{Country: p.Country, Number: p.Number}
}

func (r signupRequest) consentRefs() []port.ConsentRef {
	out := make([]port.ConsentRef, 0, len(r.Consents))
	for _, c := range r.Consents {
		out = append(out, port.ConsentRef{Slug: c.Slug, Version: c.Version})
	}
	return out
}

type identityResponse struct {
	Provider string `json:"provider"`
	Email    string `json:"email"`
	LinkedAt string `json:"linked_at"`
}

type identitiesResponse struct {
	PasswordSet bool               `json:"password_set"`
	Identities  []identityResponse `json:"identities"`
}

type linkResponse struct {
	URL string `json:"url"`
}
