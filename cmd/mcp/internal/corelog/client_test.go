package corelog

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const testToken = "cl_pat_0123456789abcdefghijABCDEFGHIJ0123456789"

func newTestClient(t *testing.T, handler http.HandlerFunc, timeout time.Duration) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(srv.URL+"/api/v1", testToken, timeout)
}

func TestGetSendsAuthAndReturnsEnvelope(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
			t.Errorf("Authorization = %q", got)
		}
		if r.URL.Path != "/api/v1/issues/search" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("jql"); got != "status = open" {
			t.Errorf("jql = %q", got)
		}
		if r.Header.Get("User-Agent") != UserAgent {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		_, _ = io.WriteString(w, `{"data":[{"key":"CORE-1"}],"meta":{"total":1}}`)
	}, 5*time.Second)

	body, err := c.Get(context.Background(), "/issues/search", url.Values{"jql": {"status = open"}})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	var got struct {
		Data []struct{ Key string } `json:"data"`
		Meta struct{ Total int }    `json:"meta"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Data) != 1 || got.Data[0].Key != "CORE-1" || got.Meta.Total != 1 {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestPostSendsJSONBody(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		raw, _ := io.ReadAll(r.Body)
		var sent map[string]string
		if err := json.Unmarshal(raw, &sent); err != nil || sent["summary"] != "Login fails" {
			t.Errorf("body = %s, err = %v", raw, err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"data":{"key":"CORE-2"}}`)
	}, 5*time.Second)

	body, err := c.Post(context.Background(), "/issues", nil, map[string]string{"summary": "Login fails"})
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if !strings.Contains(string(body), "CORE-2") {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestAPIErrorMapsCodeAndDetails(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = io.WriteString(w, `{"error":{"message":"invalid input","code":"validation.failed",`+
			`"details":[{"field":"summary","message":"too short"}]}}`)
	}, 5*time.Second)

	_, err := c.Post(context.Background(), "/issues", nil, map[string]string{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want *APIError", err)
	}
	if apiErr.Status != http.StatusUnprocessableEntity || apiErr.Code != "validation.failed" {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
	if len(apiErr.Details) != 1 || apiErr.Details[0] != "summary: too short" {
		t.Fatalf("details = %v", apiErr.Details)
	}
	if strings.Contains(err.Error(), testToken) {
		t.Fatal("error message leaks the token")
	}
}

func TestUnauthorizedHint(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}, 5*time.Second)

	_, err := c.Get(context.Background(), "/projects", nil)
	if err == nil || !strings.Contains(err.Error(), "token was rejected") {
		t.Fatalf("error = %v, want the token hint", err)
	}
}

func TestRedirectIsRefused(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/projects" {
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
			return
		}
		t.Errorf("redirect was followed to %s", r.URL.Path)
	}, 5*time.Second)

	_, err := c.Get(context.Background(), "/projects", nil)
	if !errors.Is(err, errRedirect) {
		t.Fatalf("error = %v, want the redirect refusal", err)
	}
}

func TestResponseTooLarge(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, strings.Repeat("a", MaxResponseBytes+1))
	}, 5*time.Second)

	_, err := c.Get(context.Background(), "/projects", nil)
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("error = %v, want ErrResponseTooLarge", err)
	}
}

func TestTimeoutIsReported(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}, 50*time.Millisecond)

	_, err := c.Get(context.Background(), "/projects", nil)
	if err == nil || !strings.Contains(err.Error(), "did not answer in time") {
		t.Fatalf("error = %v, want a timeout message", err)
	}
}

func TestNonJSONSuccessBodyIsRejected(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html>proxy page</html>")
	}, 5*time.Second)

	if _, err := c.Get(context.Background(), "/projects", nil); err == nil {
		t.Fatal("a non-JSON body was accepted")
	}
}
