package domain

import (
	"net/url"
	"strings"
)

const maxRedirectLength = 512

// SafeRedirect validates the redirect_to of a sign-in. Only a path inside the web application is accepted: one
// leading slash, no protocol-relative "//", no backslash (which browsers read as a slash), no scheme, no host, no
// control characters and no encoded slash or backslash. An empty value means "/".
func SafeRedirect(raw string) (string, error) {
	if raw == "" {
		return "/", nil
	}
	if len(raw) > maxRedirectLength || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "", ErrRedirectInvalid
	}
	lower := strings.ToLower(raw)
	if strings.ContainsAny(raw, "\\\t\r\n") || strings.Contains(lower, "%2f") || strings.Contains(lower, "%5c") {
		return "", ErrRedirectInvalid
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "", ErrRedirectInvalid
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
		return "", ErrRedirectInvalid
	}
	return raw, nil
}
