package config

import (
	"strings"
	"testing"
	"time"
)

const validToken = "cl_pat_0123456789abcdefghijABCDEFGHIJ0123456789"

func TestNormalizeBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "https origin", in: "https://corelog.example.com", want: "https://corelog.example.com/api/v1"},
		{name: "trailing slash", in: "https://corelog.example.com/", want: "https://corelog.example.com/api/v1"},
		{name: "already has api prefix", in: "https://corelog.example.com/api/v1/", want: "https://corelog.example.com/api/v1"},
		{name: "path prefix", in: "https://example.com/corelog", want: "https://example.com/corelog/api/v1"},
		{name: "localhost http", in: "http://localhost:8080", want: "http://localhost:8080/api/v1"},
		{name: "loopback http", in: "http://127.0.0.1:8080", want: "http://127.0.0.1:8080/api/v1"},
		{name: "ipv6 loopback http", in: "http://[::1]:8080", want: "http://[::1]:8080/api/v1"},
		{name: "remote http rejected", in: "http://corelog.example.com", wantErr: true},
		{name: "lookalike localhost rejected", in: "http://localhost.example.com", wantErr: true},
		{name: "ftp rejected", in: "ftp://corelog.example.com", wantErr: true},
		{name: "user info rejected", in: "https://user:pass@corelog.example.com", wantErr: true},
		{name: "query rejected", in: "https://corelog.example.com/?x=1", wantErr: true},
		{name: "fragment rejected", in: "https://corelog.example.com/#x", wantErr: true},
		{name: "missing host", in: "https:///api", wantErr: true},
		{name: "empty", in: "  ", wantErr: true},
		{name: "not a url", in: "::::", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeBaseURL(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NormalizeBaseURL(%q) = %q, want an error", tt.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeBaseURL(%q) error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Fatalf("NormalizeBaseURL(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestValidateToken(t *testing.T) {
	if err := ValidateToken(validToken); err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	for _, bad := range []string{
		"",
		"cl_pat_short",
		"xx_pat_0123456789abcdefghijABCDEFGHIJ0123456789",
		validToken + "x",
		"cl_pat_0123456789abcdefghijABCDEFGHIJ012345678 ",
	} {
		err := ValidateToken(bad)
		if err == nil {
			t.Fatalf("ValidateToken(%q) accepted a bad token", bad)
		}
		if bad != "" && strings.Contains(err.Error(), bad) {
			t.Fatalf("error message echoes the token: %v", err)
		}
	}
}

func TestParseTimeout(t *testing.T) {
	if d, err := ParseTimeout(""); err != nil || d != DefaultTimeout {
		t.Fatalf("empty timeout = %v, %v; want default", d, err)
	}
	if d, err := ParseTimeout("10s"); err != nil || d != 10*time.Second {
		t.Fatalf("10s = %v, %v", d, err)
	}
	for _, bad := range []string{"0s", "-1s", "3m", "soon"} {
		if _, err := ParseTimeout(bad); err == nil {
			t.Fatalf("ParseTimeout(%q) accepted an invalid value", bad)
		}
	}
}

func TestLoadAndRedaction(t *testing.T) {
	env := map[string]string{
		EnvURL:   "https://corelog.example.com",
		EnvToken: validToken,
	}
	cfg, err := Load(func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BaseURL != "https://corelog.example.com/api/v1" || cfg.Token != validToken || cfg.Timeout != DefaultTimeout {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	for _, rendered := range []string{cfg.String(), cfg.GoString()} {
		if strings.Contains(rendered, validToken) {
			t.Fatalf("rendered config leaks the token: %s", rendered)
		}
	}

	env[EnvToken] = ""
	if _, err := Load(func(k string) string { return env[k] }); err == nil {
		t.Fatal("Load accepted a missing token")
	}
}
