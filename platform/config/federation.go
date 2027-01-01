package config

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// FederationConfig switches the sign-in methods. Password sign-in is on by default; the providers are off
// by default, so a deployment that sets none of these keeps the password behaviour it always had.
type FederationConfig struct {
	// PasswordEnabled is AUTH_PASSWORD_ENABLED. Unset means enabled; read it through PasswordOn.
	PasswordEnabled *bool `env:"AUTH_PASSWORD_ENABLED"`

	GitHub    ProviderConfig `envPrefix:"AUTH_GITHUB_"`
	Google    ProviderConfig `envPrefix:"AUTH_GOOGLE_"`
	Microsoft ProviderConfig `envPrefix:"AUTH_MICROSOFT_"`
	GitLab    ProviderConfig `envPrefix:"AUTH_GITLAB_"`

	// MicrosoftTenant is the directory (tenant) ID of the Microsoft sign-in. It is required when Microsoft is
	// enabled; the multi-tenant authorities common, organizations and consumers are refused.
	MicrosoftTenant string `env:"AUTH_MICROSOFT_TENANT"`
	// GitLabBaseURL is the GitLab instance (https only). The default is gitlab.com.
	GitLabBaseURL string `env:"AUTH_GITLAB_BASE_URL" envDefault:"https://gitlab.com"`
	// RedirectBase is the public address the providers send the browser back to (the callback URL is
	// RedirectBase + /api/v1/auth/oauth/{provider}/callback). Empty uses APP_PUBLIC_URL.
	RedirectBase string `env:"AUTH_OAUTH_REDIRECT_BASE"`
}

// PasswordOn reports whether password sign-in is on.
func (f FederationConfig) PasswordOn() bool { return f.PasswordEnabled == nil || *f.PasswordEnabled }

// ProviderConfig holds the switch and the OAuth client credentials of one provider.
type ProviderConfig struct {
	Enabled      bool   `env:"ENABLED"`
	ClientID     string `env:"CLIENT_ID"`
	ClientSecret string `env:"CLIENT_SECRET"`
}

var tenantGUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// finish resolves the defaults that depend on other settings and validates the whole section. appPublicURL is
// APP_PUBLIC_URL. Startup fails with the message of the first problem.
func (f *FederationConfig) finish(appPublicURL string) error {
	if strings.TrimSpace(f.RedirectBase) == "" {
		f.RedirectBase = appPublicURL
	}
	if err := requireAbsoluteURL("AUTH_OAUTH_REDIRECT_BASE", f.RedirectBase); err != nil {
		return err
	}
	f.RedirectBase = strings.TrimRight(f.RedirectBase, "/")

	base, err := url.Parse(f.GitLabBaseURL)
	if err != nil || base.Scheme != "https" || base.Host == "" || base.RawQuery != "" || base.Fragment != "" {
		return fmt.Errorf("config: AUTH_GITLAB_BASE_URL must be an https URL without query or fragment, got %q", f.GitLabBaseURL)
	}
	f.GitLabBaseURL = strings.TrimRight(f.GitLabBaseURL, "/")

	for _, p := range []struct {
		name string
		cfg  ProviderConfig
	}{{"GITHUB", f.GitHub}, {"GOOGLE", f.Google}, {"MICROSOFT", f.Microsoft}, {"GITLAB", f.GitLab}} {
		if p.cfg.Enabled && (strings.TrimSpace(p.cfg.ClientID) == "" || strings.TrimSpace(p.cfg.ClientSecret) == "") {
			return fmt.Errorf("config: AUTH_%s_ENABLED=true requires AUTH_%s_CLIENT_ID and AUTH_%s_CLIENT_SECRET", p.name, p.name, p.name)
		}
	}
	if f.Microsoft.Enabled {
		if err := validateMicrosoftTenant(f.MicrosoftTenant); err != nil {
			return err
		}
	}

	if !f.PasswordOn() && !f.AnyProviderEnabled() {
		return fmt.Errorf("config: no sign-in method is enabled: set AUTH_PASSWORD_ENABLED=true or enable a provider")
	}
	return nil
}

// AnyProviderEnabled reports whether at least one federated provider is switched on.
func (f FederationConfig) AnyProviderEnabled() bool {
	return f.GitHub.Enabled || f.Google.Enabled || f.Microsoft.Enabled || f.GitLab.Enabled
}

// validateMicrosoftTenant accepts only a directory (tenant) ID. Multi-tenant authorities are refused so that an
// account of any Microsoft tenant can never be signed in by this deployment.
func validateMicrosoftTenant(tenant string) error {
	t := strings.TrimSpace(tenant)
	switch strings.ToLower(t) {
	case "":
		return fmt.Errorf("config: AUTH_MICROSOFT_TENANT is required when Microsoft sign-in is enabled (the directory ID)")
	case "common", "organizations", "consumers":
		return fmt.Errorf("config: AUTH_MICROSOFT_TENANT must be a single directory ID, not %q", t)
	}
	if !tenantGUID.MatchString(t) {
		return fmt.Errorf("config: AUTH_MICROSOFT_TENANT must be a directory ID (GUID), got %q", t)
	}
	return nil
}

func requireAbsoluteURL(name, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("config: %s must be an absolute http(s) URL, got %q", name, raw)
	}
	return nil
}
