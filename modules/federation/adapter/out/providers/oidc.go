// Package providers implements the identity providers of the federated sign-in: OpenID Connect for Google,
// Microsoft and GitLab, and the OAuth 2.0 API of GitHub. Every exchange uses PKCE (S256); the ID tokens are verified
// for signature, issuer, audience, expiry and the nonce of the request.
package providers

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/domain"
)

// discoveryTimeout bounds the one-time discovery of an OpenID Connect provider.
const discoveryTimeout = 10 * time.Second

// tokenVerifier verifies the signature, issuer, audience and expiry of an ID token.
type tokenVerifier interface {
	Verify(ctx context.Context, rawIDToken string) (*oidc.IDToken, error)
}

// discoverFunc reads the endpoints and the verifier of an issuer. The default uses the discovery document.
type discoverFunc func(ctx context.Context, issuer, clientID string) (oauth2.Endpoint, tokenVerifier, error)

// idClaims are the claims read from an ID token. The email_verified claim is sometimes sent as a string.
type idClaims struct {
	Subject           string   `json:"sub"`
	Email             string   `json:"email"`
	EmailVerified     flexBool `json:"email_verified"`
	Name              string   `json:"name"`
	GivenName         string   `json:"given_name"`
	FamilyName        string   `json:"family_name"`
	Nonce             string   `json:"nonce"`
	TenantID          string   `json:"tid"`
	ObjectID          string   `json:"oid"`
	PreferredUsername string   `json:"preferred_username"`
}

type flexBool bool

func (f *flexBool) UnmarshalJSON(b []byte) error {
	var asBool bool
	if err := json.Unmarshal(b, &asBool); err == nil {
		*f = flexBool(asBool)
		return nil
	}
	var asString string
	if err := json.Unmarshal(b, &asString); err != nil {
		return err
	}
	*f = flexBool(strings.EqualFold(asString, "true"))
	return nil
}

// oidcClient is one OpenID Connect provider. The discovery runs on first use and is retried after a failure.
type oidcClient struct {
	cfg      oauth2.Config
	issuer   string
	tenant   string // Microsoft only: the tid claim must equal it
	discover discoverFunc
	mapping  func(idClaims, string) (domain.Profile, error)

	mu       sync.Mutex
	verifier tokenVerifier
}

var _ port.ProviderClient = (*oidcClient)(nil)

func (c *oidcClient) ensure(ctx context.Context) (tokenVerifier, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.verifier != nil {
		return c.verifier, nil
	}
	ctx, cancel := context.WithTimeout(ctx, discoveryTimeout)
	defer cancel()
	endpoint, verifier, err := c.discover(ctx, c.issuer, c.cfg.ClientID)
	if err != nil {
		return nil, fmt.Errorf("providers: discovery of %s: %w", c.issuer, err)
	}
	c.cfg.Endpoint = endpoint
	c.verifier = verifier
	return verifier, nil
}

// AuthURL returns the authorization URL with the state, the nonce and the PKCE challenge.
func (c *oidcClient) AuthURL(state, nonce, challenge string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), discoveryTimeout)
	defer cancel()
	if _, err := c.ensure(ctx); err != nil {
		return "", err
	}
	return c.cfg.AuthCodeURL(state,
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.SetAuthURLParam("code_challenge", challenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
	), nil
}

// Exchange trades the code, verifies the ID token and maps its claims to a profile.
func (c *oidcClient) Exchange(ctx context.Context, code, verifier, nonce string) (domain.Profile, error) {
	vfy, err := c.ensure(ctx)
	if err != nil {
		return domain.Profile{}, err
	}
	token, err := c.cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return domain.Profile{}, fmt.Errorf("providers: token exchange: %w", err)
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok || raw == "" {
		return domain.Profile{}, errors.New("providers: the token response has no id_token")
	}
	idToken, err := vfy.Verify(ctx, raw)
	if err != nil {
		return domain.Profile{}, fmt.Errorf("providers: id token: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 {
		return domain.Profile{}, errors.New("providers: id token nonce does not match the request")
	}
	var claims idClaims
	if err := idToken.Claims(&claims); err != nil {
		return domain.Profile{}, fmt.Errorf("providers: id token claims: %w", err)
	}
	return c.mapping(claims, c.tenant)
}

// discoverOIDC is the production discovery: the provider document of the issuer.
func discoverOIDC(ctx context.Context, issuer, clientID string) (oauth2.Endpoint, tokenVerifier, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return oauth2.Endpoint{}, nil, err
	}
	return provider.Endpoint(), provider.Verifier(&oidc.Config{ClientID: clientID}), nil
}

// mapStandard maps the standard claims (Google, GitLab). The email is used only when the provider vouches for it.
func mapStandard(c idClaims, _ string) (domain.Profile, error) {
	first, last := c.GivenName, c.FamilyName
	if first == "" && last == "" {
		first, last = splitName(c.Name)
	}
	return domain.Profile{
		Subject:       c.Subject,
		Email:         c.Email,
		EmailVerified: bool(c.EmailVerified),
		FirstName:     first,
		LastName:      last,
	}, nil
}

// mapMicrosoft maps the Microsoft claims. The identity is the tenant and the object id, never the email. Microsoft
// sends no email_verified claim, so only the presence of the address is checked.
func mapMicrosoft(c idClaims, tenant string) (domain.Profile, error) {
	if c.TenantID == "" || c.ObjectID == "" {
		return domain.Profile{}, errors.New("providers: the Microsoft id token has no tid or oid")
	}
	if !strings.EqualFold(c.TenantID, tenant) {
		return domain.Profile{}, errors.New("providers: the Microsoft id token belongs to another tenant")
	}
	email := c.Email
	if email == "" && strings.Contains(c.PreferredUsername, "@") {
		email = c.PreferredUsername
	}
	first, last := c.GivenName, c.FamilyName
	if first == "" && last == "" {
		first, last = splitName(c.Name)
	}
	return domain.Profile{
		Subject:   c.TenantID + "/" + c.ObjectID,
		Email:     email,
		FirstName: first,
		LastName:  last,
	}, nil
}

// splitName divides a full name into a first name and the rest of it.
func splitName(full string) (string, string) {
	parts := strings.Fields(full)
	switch len(parts) {
	case 0:
		return "", ""
	case 1:
		return parts[0], ""
	default:
		return parts[0], strings.Join(parts[1:], " ")
	}
}

// Google returns the Google client. Its ID tokens come from the Google issuer.
func Google(clientID, clientSecret, redirectURI string) port.ProviderClient {
	return newOIDC("https://accounts.google.com", "", clientID, clientSecret, redirectURI, mapStandard, discoverOIDC)
}

// GitLab returns the client of a GitLab instance; its issuer is the base URL of the instance.
func GitLab(baseURL, clientID, clientSecret, redirectURI string) port.ProviderClient {
	return newOIDC(baseURL, "", clientID, clientSecret, redirectURI, mapStandard, discoverOIDC)
}

// Microsoft returns the client of one Microsoft Entra tenant. The tenant is a directory ID.
func Microsoft(tenant, clientID, clientSecret, redirectURI string) port.ProviderClient {
	issuer := "https://login.microsoftonline.com/" + tenant + "/v2.0"
	return newOIDC(issuer, tenant, clientID, clientSecret, redirectURI, mapMicrosoft, discoverOIDC)
}

func newOIDC(issuer, tenant, clientID, clientSecret, redirectURI string,
	mapping func(idClaims, string) (domain.Profile, error), discover discoverFunc) *oidcClient {
	return &oidcClient{
		cfg: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURI,
			Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		},
		issuer:   issuer,
		tenant:   tenant,
		discover: discover,
		mapping:  mapping,
	}
}
