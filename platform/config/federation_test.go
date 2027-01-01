package config

import (
	"strings"
	"testing"
)

func loadWith(t *testing.T, env map[string]string) (*Config, error) {
	t.Helper()
	for k, v := range env {
		t.Setenv(k, v)
	}
	return Load()
}

func TestFederationDefaultsKeepPasswordOnly(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{})
	if err != nil {
		t.Fatalf("defaults must load: %v", err)
	}
	f := cfg.Federation
	if !f.PasswordEnabled || f.AnyProviderEnabled() {
		t.Fatalf("defaults: password on, no provider; got %+v", f)
	}
	if f.GitLabBaseURL != "https://gitlab.com" {
		t.Fatalf("gitlab default = %q", f.GitLabBaseURL)
	}
	if f.RedirectBase != cfg.Security.AppPublicURL {
		t.Fatalf("redirect base must default to APP_PUBLIC_URL: %q vs %q", f.RedirectBase, cfg.Security.AppPublicURL)
	}
}

func TestFederationProviderEnabledWithoutCredentialsFailsStartup(t *testing.T) {
	_, err := loadWith(t, map[string]string{"AUTH_GITHUB_ENABLED": "true"})
	if err == nil || !strings.Contains(err.Error(), "AUTH_GITHUB_CLIENT_ID") {
		t.Fatalf("want a clear message naming the credentials, got %v", err)
	}
}

func TestFederationNoSignInMethodFailsStartup(t *testing.T) {
	_, err := loadWith(t, map[string]string{"AUTH_PASSWORD_ENABLED": "false"})
	if err == nil || !strings.Contains(err.Error(), "no sign-in method") {
		t.Fatalf("want the no sign-in method error, got %v", err)
	}
}

func TestFederationPasswordOffWithProviderStarts(t *testing.T) {
	_, err := loadWith(t, map[string]string{
		"AUTH_PASSWORD_ENABLED":     "false",
		"AUTH_GOOGLE_ENABLED":       "true",
		"AUTH_GOOGLE_CLIENT_ID":     "id",
		"AUTH_GOOGLE_CLIENT_SECRET": "secret",
	})
	if err != nil {
		t.Fatalf("a provider alone is a sign-in method: %v", err)
	}
}

func TestMicrosoftTenantIsRequiredAndSingleTenant(t *testing.T) {
	base := map[string]string{
		"AUTH_MICROSOFT_ENABLED":       "true",
		"AUTH_MICROSOFT_CLIENT_ID":     "id",
		"AUTH_MICROSOFT_CLIENT_SECRET": "secret",
	}
	for _, tenant := range []string{"", "common", "organizations", "CONSUMERS", "contoso.onmicrosoft.com"} {
		env := map[string]string{}
		for k, v := range base {
			env[k] = v
		}
		if tenant != "" {
			env["AUTH_MICROSOFT_TENANT"] = tenant
		}
		if _, err := loadWith(t, env); err == nil || !strings.Contains(err.Error(), "AUTH_MICROSOFT_TENANT") {
			t.Fatalf("tenant %q must be refused, got %v", tenant, err)
		}
	}
	env := map[string]string{"AUTH_MICROSOFT_TENANT": "11111111-2222-3333-4444-555555555555"}
	for k, v := range base {
		env[k] = v
	}
	if _, err := loadWith(t, env); err != nil {
		t.Fatalf("a directory ID must be accepted: %v", err)
	}
}

func TestGitLabBaseURLMustBeHTTPS(t *testing.T) {
	for _, bad := range []string{"http://gitlab.example", "ftp://gitlab.example", "https://gitlab.example?x=1", "gitlab.example"} {
		if _, err := loadWith(t, map[string]string{"AUTH_GITLAB_BASE_URL": bad}); err == nil {
			t.Fatalf("%q must be refused", bad)
		}
	}
	cfg, err := loadWith(t, map[string]string{"AUTH_GITLAB_BASE_URL": "https://git.example.com/"})
	if err != nil || cfg.Federation.GitLabBaseURL != "https://git.example.com" {
		t.Fatalf("https self-managed URL: %v %q", err, cfg.Federation.GitLabBaseURL)
	}
}

func TestRedirectBaseOverridesAppPublicURL(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{"AUTH_OAUTH_REDIRECT_BASE": "https://api.example.com/"})
	if err != nil || cfg.Federation.RedirectBase != "https://api.example.com" {
		t.Fatalf("redirect base: %v %q", err, cfg.Federation.RedirectBase)
	}
}
