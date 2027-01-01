package middleware

import "strings"

// IsOrgStreamPath reports whether the path is the live change stream of an organization,
// GET /api/v1/organizations/{org}/stream. Such a stream stays open for hours, so it is exempt from the request
// timeout, the same as the notification and chat streams.
func IsOrgStreamPath(path string) bool {
	return strings.Contains(path, "/organizations/") && strings.HasSuffix(path, "/stream")
}
