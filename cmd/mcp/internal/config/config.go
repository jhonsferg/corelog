// Package config reads and validates the settings of the CoreLog MCP server from environment variables.
package config

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
	"unicode"
)

// Environment variables read by the server.
const (
	EnvURL     = "CORELOG_URL"
	EnvToken   = "CORELOG_TOKEN"
	EnvTimeout = "CORELOG_TIMEOUT"
)

const (
	// TokenPrefix is the start of every personal access token issued by CoreLog.
	TokenPrefix = "cl_pat_"
	// tokenLength is the full length of a token: the prefix plus 40 random characters.
	tokenLength = len(TokenPrefix) + 40
	// DefaultTimeout bounds each HTTP call to CoreLog when CORELOG_TIMEOUT is not set.
	DefaultTimeout = 15 * time.Second
	// MaxTimeout is the largest value accepted for CORELOG_TIMEOUT.
	MaxTimeout = 2 * time.Minute
)

// Config is the validated configuration. Token is a secret: String never prints it.
type Config struct {
	// BaseURL is the origin of CoreLog plus the API prefix, for example https://corelog.example.com/api/v1.
	BaseURL string
	Token   string
	Timeout time.Duration
}

// String describes the configuration without the token.
func (c Config) String() string {
	return fmt.Sprintf("Config{BaseURL: %s, Token: [redacted], Timeout: %s}", c.BaseURL, c.Timeout)
}

// GoString keeps %#v from printing the token as well.
func (c Config) GoString() string { return c.String() }

// Load validates the settings read through getenv (normally os.Getenv). Error messages never contain the token.
func Load(getenv func(string) string) (Config, error) {
	baseURL, err := NormalizeBaseURL(getenv(EnvURL))
	if err != nil {
		return Config{}, err
	}
	token := strings.TrimSpace(getenv(EnvToken))
	if err := ValidateToken(token); err != nil {
		return Config{}, err
	}
	timeout, err := ParseTimeout(getenv(EnvTimeout))
	if err != nil {
		return Config{}, err
	}
	return Config{BaseURL: baseURL, Token: token, Timeout: timeout}, nil
}

// NormalizeBaseURL checks the CoreLog address and returns the API base URL. https is required; plain http is
// accepted only for localhost and loopback addresses. A trailing /api/v1 in the input is not duplicated.
func NormalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("%s is required, for example https://api.corelog.example.com", EnvURL)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("%s must be an absolute URL with a host", EnvURL)
	}
	if u.User != nil {
		return "", fmt.Errorf("%s must not contain user information", EnvURL)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("%s must not contain a query string or fragment", EnvURL)
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !isLoopback(u.Hostname()) {
			return "", fmt.Errorf("%s must use https; plain http is only allowed for localhost", EnvURL)
		}
	default:
		return "", fmt.Errorf("%s must use https", EnvURL)
	}
	path := strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/api/v1")
	return u.Scheme + "://" + u.Host + path + "/api/v1", nil
}

// ValidateToken checks that the token has the shape of a personal access token. It never echoes the value.
func ValidateToken(token string) error {
	if token == "" {
		return fmt.Errorf("%s is required: create a personal access token in the profile (Access tokens)", EnvToken)
	}
	if !strings.HasPrefix(token, TokenPrefix) || len(token) != tokenLength {
		return fmt.Errorf("%s must be a CoreLog personal access token (%s followed by 40 characters)", EnvToken, TokenPrefix)
	}
	for _, r := range token {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("%s contains whitespace or control characters", EnvToken)
		}
	}
	return nil
}

// ParseTimeout reads the optional per-request timeout. An empty value selects DefaultTimeout.
func ParseTimeout(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultTimeout, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration such as 10s", EnvTimeout)
	}
	if d <= 0 || d > MaxTimeout {
		return 0, fmt.Errorf("%s must be greater than 0 and at most %s", EnvTimeout, MaxTimeout)
	}
	return d, nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
