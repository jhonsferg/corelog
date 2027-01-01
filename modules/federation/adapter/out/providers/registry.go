package providers

import (
	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/domain"
	"github.com/jhonsferg/corelog/platform/config"
)

// CallbackPath is the path of the callback of a provider, relative to the redirect base.
func CallbackPath(p domain.Provider) string {
	return "/api/v1/auth/oauth/" + string(p) + "/callback"
}

// Build returns the clients of the enabled providers. Their discovery runs on first use, so startup does not depend
// on the providers being reachable.
func Build(cfg config.FederationConfig) map[domain.Provider]port.ProviderClient {
	out := map[domain.Provider]port.ProviderClient{}
	base := cfg.RedirectBase
	if cfg.GitHub.Enabled {
		out[domain.ProviderGitHub] = GitHub(cfg.GitHub.ClientID, cfg.GitHub.ClientSecret, base+CallbackPath(domain.ProviderGitHub))
	}
	if cfg.Google.Enabled {
		out[domain.ProviderGoogle] = Google(cfg.Google.ClientID, cfg.Google.ClientSecret, base+CallbackPath(domain.ProviderGoogle))
	}
	if cfg.Microsoft.Enabled {
		out[domain.ProviderMicrosoft] = Microsoft(cfg.MicrosoftTenant, cfg.Microsoft.ClientID, cfg.Microsoft.ClientSecret,
			base+CallbackPath(domain.ProviderMicrosoft))
	}
	if cfg.GitLab.Enabled {
		out[domain.ProviderGitLab] = GitLab(cfg.GitLabBaseURL, cfg.GitLab.ClientID, cfg.GitLab.ClientSecret,
			base+CallbackPath(domain.ProviderGitLab))
	}
	return out
}
