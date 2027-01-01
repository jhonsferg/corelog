package domain_test

import (
	"errors"
	"testing"

	"github.com/jhonsferg/corelog/modules/federation/domain"
)

func TestSafeRedirectAcceptsOnlyInternalPaths(t *testing.T) {
	ok := map[string]string{"": "/", "/": "/", "/proyectos/1?tab=x": "/proyectos/1?tab=x", "/a/b": "/a/b"}
	for in, want := range ok {
		got, err := domain.SafeRedirect(in)
		if err != nil || got != want {
			t.Fatalf("SafeRedirect(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	bad := []string{
		"//evil.example", "/\\evil.example", "\\\\evil.example", "https://evil.example", "http:/evil",
		"javascript:alert(1)", "relative/path", "/%2f%2fevil.example", "/%5cevil", "/a\tb", "/a\nb", "/a\x00b",
		"/\x7f", "/" + string(make([]byte, 600)),
	}
	for _, in := range bad {
		if _, err := domain.SafeRedirect(in); !errors.Is(err, domain.ErrRedirectInvalid) {
			t.Fatalf("SafeRedirect(%q) must be refused, got %v", in, err)
		}
	}
}

func TestCodeChallengeMatchesRFC7636Vector(t *testing.T) {
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	want := "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	if got := domain.CodeChallengeS256(verifier); got != want {
		t.Fatalf("S256 = %q, want %q", got, want)
	}
}

func TestNewTokenIsRandomAndHashIsStable(t *testing.T) {
	a, err := domain.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := domain.NewToken()
	if len(a) != 43 || a == b {
		t.Fatalf("tokens must be 256 bit random values: %q %q", a, b)
	}
	first, second := domain.HashToken(a), domain.HashToken(a)
	if first != second || first == a {
		t.Fatal("the digest is stable and is not the token")
	}
}

func TestProfileRules(t *testing.T) {
	cases := []struct {
		name     string
		provider domain.Provider
		profile  domain.Profile
		want     error
	}{
		{"google verified", domain.ProviderGoogle, domain.Profile{Subject: "s", Email: "a@x.io", EmailVerified: true}, nil},
		{"google unverified", domain.ProviderGoogle, domain.Profile{Subject: "s", Email: "a@x.io"}, domain.ErrEmailUnverified},
		{"gitlab unverified", domain.ProviderGitLab, domain.Profile{Subject: "s", Email: "a@x.io"}, domain.ErrEmailUnverified},
		{"github unverified", domain.ProviderGitHub, domain.Profile{Subject: "s", Email: "a@x.io"}, domain.ErrEmailUnverified},
		{"microsoft without email claim", domain.ProviderMicrosoft, domain.Profile{Subject: "t/o"}, domain.ErrEmailUnverified},
		{"microsoft with email", domain.ProviderMicrosoft, domain.Profile{Subject: "t/o", Email: "a@x.io"}, nil},
		{"no subject", domain.ProviderGoogle, domain.Profile{Email: "a@x.io", EmailVerified: true}, domain.ErrSignInFailed},
	}
	for _, c := range cases {
		err := c.profile.Check(c.provider)
		if !errors.Is(err, c.want) && (err != nil || c.want != nil) {
			t.Fatalf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}

func TestParseProvider(t *testing.T) {
	if p, ok := domain.ParseProvider("gitlab"); !ok || p != domain.ProviderGitLab {
		t.Fatal("gitlab must parse")
	}
	if _, ok := domain.ParseProvider("GitLab"); ok {
		t.Fatal("ids are exact")
	}
}
