package providers

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"

	"github.com/jhonsferg/corelog/modules/federation/domain"
)

const (
	testIssuer   = "https://idp.example"
	testClientID = "client-1"
	testNonce    = "nonce-abc"
	testVerifier = "verifier-xyz-0123456789-0123456789-0123456789"
)

// keySet verifies RS256 signatures with one public key; go-oidc checks the claims itself.
type keySet struct{ pub *rsa.PublicKey }

func (k keySet) VerifySignature(_ context.Context, raw string) ([]byte, error) {
	parser := jwt.NewParser(jwt.WithoutClaimsValidation(), jwt.WithValidMethods([]string{"RS256"}))
	tok, err := parser.Parse(raw, func(*jwt.Token) (any, error) { return k.pub, nil })
	if err != nil {
		return nil, err
	}
	return json.Marshal(tok.Claims)
}

type rig struct {
	key    *rsa.PrivateKey
	other  *rsa.PrivateKey
	srv    *httptest.Server
	idTok  string
	client *oidcClient
}

// newRig returns an OIDC client whose token endpoint answers with the ID token of the test.
func newRig(t *testing.T, mapping func(idClaims, string) (domain.Profile, error), tenant string) *rig {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	r := &rig{key: key, other: other}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/token" {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer", "expires_in": 3600, "id_token": r.idTok})
	}))
	t.Cleanup(r.srv.Close)

	verifier := oidc.NewVerifier(testIssuer, keySet{pub: &key.PublicKey}, &oidc.Config{ClientID: testClientID})
	c := newOIDC(testIssuer, tenant, testClientID, "secret", "https://app.example/cb", mapping,
		func(context.Context, string, string) (oauth2.Endpoint, tokenVerifier, error) {
			return oauth2.Endpoint{AuthURL: r.srv.URL + "/auth", TokenURL: r.srv.URL + "/token"}, verifier, nil
		})
	r.client = c
	return r
}

// sign returns an ID token with the claims, signed by key.
func sign(t *testing.T, key *rsa.PrivateKey, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	raw, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func validClaims(now time.Time) jwt.MapClaims {
	return jwt.MapClaims{
		"iss": testIssuer, "aud": testClientID, "sub": "sub-42", "nonce": testNonce,
		"iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(),
		"email": "ada@example.com", "email_verified": true, "given_name": "Ada", "family_name": "Lovelace",
	}
}

func TestValidIDTokenIsMappedToProfile(t *testing.T) {
	r := newRig(t, mapStandard, "")
	r.idTok = sign(t, r.key, validClaims(time.Now()))
	p, err := r.client.Exchange(context.Background(), "code", testVerifier, testNonce)
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if p.Subject != "sub-42" || p.Email != "ada@example.com" || !p.EmailVerified || p.FirstName != "Ada" {
		t.Fatalf("profile = %+v", p)
	}
}

func TestIDTokenIsRejectedWhenItFailsAnyCheck(t *testing.T) {
	now := time.Now()
	cases := map[string]func(*rig, *testing.T) string{
		"wrong signature": func(r *rig, t *testing.T) string { return sign(t, r.other, validClaims(now)) },
		"wrong issuer": func(r *rig, t *testing.T) string {
			c := validClaims(now)
			c["iss"] = "https://evil.example"
			return sign(t, r.key, c)
		},
		"wrong audience": func(r *rig, t *testing.T) string {
			c := validClaims(now)
			c["aud"] = "another-client"
			return sign(t, r.key, c)
		},
		"expired": func(r *rig, t *testing.T) string {
			c := validClaims(now)
			c["exp"] = now.Add(-time.Hour).Unix()
			return sign(t, r.key, c)
		},
		"wrong nonce": func(r *rig, t *testing.T) string {
			c := validClaims(now)
			c["nonce"] = "replayed-nonce"
			return sign(t, r.key, c)
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, mapStandard, "")
			r.idTok = build(r, t)
			if _, err := r.client.Exchange(context.Background(), "code", testVerifier, testNonce); err == nil {
				t.Fatalf("%s must be refused", name)
			}
		})
	}
}

func TestGoogleStringEmailVerifiedIsAccepted(t *testing.T) {
	r := newRig(t, mapStandard, "")
	c := validClaims(time.Now())
	c["email_verified"] = "true"
	r.idTok = sign(t, r.key, c)
	p, err := r.client.Exchange(context.Background(), "code", testVerifier, testNonce)
	if err != nil || !p.EmailVerified {
		t.Fatalf("string true: %v %+v", err, p)
	}
}

func TestMicrosoftIdentityIsTenantAndObjectID(t *testing.T) {
	const tenant = "11111111-2222-3333-4444-555555555555"
	r := newRig(t, mapMicrosoft, tenant)
	c := validClaims(time.Now())
	delete(c, "email_verified")
	c["tid"], c["oid"] = tenant, "obj-7"
	c["preferred_username"] = "ada@contoso.example"
	delete(c, "email")
	r.idTok = sign(t, r.key, c)
	p, err := r.client.Exchange(context.Background(), "code", testVerifier, testNonce)
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if p.Subject != tenant+"/obj-7" || p.Email != "ada@contoso.example" {
		t.Fatalf("profile = %+v", p)
	}

	other := validClaims(time.Now())
	other["tid"], other["oid"] = "99999999-2222-3333-4444-555555555555", "obj-7"
	r.idTok = sign(t, r.key, other)
	if _, err := r.client.Exchange(context.Background(), "code", testVerifier, testNonce); err == nil {
		t.Fatal("a token of another tenant must be refused")
	}
}

func TestAuthURLCarriesNonceAndS256Challenge(t *testing.T) {
	r := newRig(t, mapStandard, "")
	raw, err := r.client.AuthURL("state-1", testNonce, "challenge-1")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(raw)
	q := u.Query()
	if q.Get("state") != "state-1" || q.Get("nonce") != testNonce || q.Get("code_challenge") != "challenge-1" || q.Get("code_challenge_method") != "S256" {
		t.Fatalf("authorization query = %v", q)
	}
}

func TestGitHubUsesOnlyThePrimaryVerifiedEmail(t *testing.T) {
	cases := []struct {
		name     string
		emails   string
		wantMail string
		wantVer  bool
	}{
		{"primary and verified", `[{"email":"ada@example.com","primary":true,"verified":true}]`, "ada@example.com", true},
		{"primary not verified, other verified", `[{"email":"ada@example.com","primary":true,"verified":false},{"email":"x@example.com","primary":false,"verified":true}]`, "", false},
		{"verified but not primary", `[{"email":"x@example.com","primary":false,"verified":true}]`, "", false},
		{"no emails", `[]`, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch req.URL.Path {
				case "/token":
					_, _ = w.Write([]byte(`{"access_token":"a","token_type":"Bearer"}`))
				case "/user":
					if req.Header.Get("Authorization") != "Bearer a" {
						http.Error(w, "no token", http.StatusUnauthorized)
						return
					}
					_, _ = w.Write([]byte(`{"id":1234,"name":"Ada Lovelace"}`))
				case "/user/emails":
					_, _ = w.Write([]byte(c.emails))
				default:
					http.NotFound(w, req)
				}
			}))
			defer srv.Close()
			gh := &githubClient{cfg: oauth2.Config{ClientID: "c", Endpoint: oauth2.Endpoint{TokenURL: srv.URL + "/token"}}, api: srv.URL, httpCli: srv.Client()}
			p, err := gh.Exchange(context.Background(), "code", testVerifier, "")
			if err != nil {
				t.Fatalf("exchange: %v", err)
			}
			if p.Subject != "1234" || p.Email != c.wantMail || p.EmailVerified != c.wantVer || p.FirstName != "Ada" {
				t.Fatalf("profile = %+v", p)
			}
		})
	}
}

func TestCallbackPathFollowsTheProviderId(t *testing.T) {
	if got := CallbackPath(domain.ProviderGitLab); !strings.HasSuffix(got, "/api/v1/auth/oauth/gitlab/callback") {
		t.Fatalf("callback path = %q", got)
	}
}

func TestExchangeSendsThePKCEVerifier(t *testing.T) {
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/token":
			_ = req.ParseForm()
			sent = req.PostForm.Get("code_verifier")
			_, _ = w.Write([]byte(`{"access_token":"a","token_type":"Bearer"}`))
		case "/user":
			_, _ = w.Write([]byte(`{"id":1}`))
		default:
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer srv.Close()
	gh := &githubClient{cfg: oauth2.Config{ClientID: "c", ClientSecret: "s", Endpoint: oauth2.Endpoint{TokenURL: srv.URL + "/token"}}, api: srv.URL, httpCli: srv.Client()}
	if _, err := gh.Exchange(context.Background(), "code", testVerifier, ""); err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if sent != testVerifier {
		t.Fatalf("code_verifier sent = %q", sent)
	}
}
