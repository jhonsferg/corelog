// Package corelog calls the public CoreLog HTTP API with a personal access token.
package corelog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxResponseBytes caps how much of a response body is read. Larger responses are rejected.
const MaxResponseBytes = 4 << 20

// UserAgent identifies this client to the server. It carries no personal data.
const UserAgent = "corelog-mcp/0.1"

// ErrResponseTooLarge is returned when a response exceeds MaxResponseBytes.
var ErrResponseTooLarge = fmt.Errorf("CoreLog response is larger than %d bytes", MaxResponseBytes)

const maxMessageRunes = 500

// APIError is an error answer of CoreLog (HTTP status 4xx or 5xx) with its stable code when there is one.
type APIError struct {
	Status  int
	Code    string
	Message string
	Details []string
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("CoreLog answered HTTP %d", e.Status)
	if e.Code != "" {
		msg += " (" + e.Code + ")"
	}
	if e.Message != "" {
		msg += ": " + e.Message
	}
	if e.Status == http.StatusUnauthorized {
		msg += " - the token was rejected; check that it is active and not expired"
	}
	for _, d := range e.Details {
		msg += "\n- " + d
	}
	return msg
}

// Client sends authenticated requests to one CoreLog API base URL.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// New builds a client. baseURL must already be validated (see config.NormalizeBaseURL).
func New(baseURL, token string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http: &http.Client{
			Timeout: timeout,
			// Redirects are refused so the bearer token is never sent to another address.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return errRedirect
			},
		},
	}
}

// Get performs GET path (relative to the API base, starting with "/") and returns the response body.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, path, query, nil)
}

// Post sends body as JSON with POST and returns the response body.
func (c *Client) Post(ctx context.Context, path string, query url.Values, body any) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPost, path, query, body)
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any) (json.RawMessage, error) {
	var payload io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request: %w", err)
		}
		payload = bytes.NewReader(buf)
	}
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, payload)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", UserAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, transportError(err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil {
		return nil, transportError(err)
	}
	if len(data) > MaxResponseBytes {
		return nil, ErrResponseTooLarge
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, parseAPIError(resp.StatusCode, data)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return json.RawMessage("null"), nil
	}
	if !json.Valid(data) {
		return nil, errors.New("CoreLog answered with a body that is not JSON")
	}
	return json.RawMessage(data), nil
}

var errRedirect = errors.New("CoreLog redirected the request; set CORELOG_URL to its final address")

// transportError describes a network failure without repeating the URL or any header.
func transportError(err error) error {
	if errors.Is(err, errRedirect) {
		return errRedirect
	}
	var netErr interface{ Timeout() bool }
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return errors.New("CoreLog did not answer in time; retry or raise CORELOG_TIMEOUT")
	}
	return errors.New("could not reach CoreLog; check CORELOG_URL and the network")
}

func parseAPIError(status int, body []byte) *APIError {
	var envelope struct {
		Error struct {
			Message string `json:"message"`
			Code    string `json:"code"`
			Details []struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			} `json:"details"`
		} `json:"error"`
	}
	apiErr := &APIError{Status: status}
	if err := json.Unmarshal(body, &envelope); err != nil || (envelope.Error.Message == "" && envelope.Error.Code == "") {
		apiErr.Message = http.StatusText(status)
		return apiErr
	}
	apiErr.Code = truncate(envelope.Error.Code)
	apiErr.Message = truncate(envelope.Error.Message)
	for _, d := range envelope.Error.Details {
		apiErr.Details = append(apiErr.Details, truncate(d.Field)+": "+truncate(d.Message))
	}
	return apiErr
}

func truncate(s string) string {
	if utf8.RuneCountInString(s) <= maxMessageRunes {
		return s
	}
	return string([]rune(s)[:maxMessageRunes]) + "..."
}
