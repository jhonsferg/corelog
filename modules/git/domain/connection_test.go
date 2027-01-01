package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestParseProvider(t *testing.T) {
	for _, ok := range []string{"github", "gitlab"} {
		if p, err := ParseProvider(ok); err != nil || string(p) != ok {
			t.Fatalf("ParseProvider(%q) = %q, %v", ok, p, err)
		}
	}
	for _, bad := range []string{"", "GitHub", "bitbucket"} {
		if _, err := ParseProvider(bad); !errors.Is(err, ErrInvalidProvider) {
			t.Fatalf("ParseProvider(%q) err = %v, want ErrInvalidProvider", bad, err)
		}
	}
}

func TestValidateName(t *testing.T) {
	if name, err := ValidateName("  Backend repo  "); err != nil || name != "Backend repo" {
		t.Fatalf("ValidateName() = %q, %v", name, err)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("n", MaxNameLen+1)} {
		if _, err := ValidateName(bad); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("ValidateName(%d chars) err = %v, want ErrInvalidName", len(bad), err)
		}
	}
}

func TestValidateDelivery(t *testing.T) {
	if id, err := ValidateDelivery(" 72d3162e-cc78 "); err != nil || id != "72d3162e-cc78" {
		t.Fatalf("ValidateDelivery() = %q, %v", id, err)
	}
	if _, err := ValidateDelivery(""); !errors.Is(err, ErrInvalidDelivery) {
		t.Fatalf("empty delivery err = %v", err)
	}
	if _, err := ValidateDelivery(strings.Repeat("d", MaxDeliveryLen+1)); !errors.Is(err, ErrInvalidDelivery) {
		t.Fatalf("long delivery err = %v", err)
	}
}

func TestNewSecretIsRandomHex(t *testing.T) {
	a, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 2*secretBytes || a == b {
		t.Fatalf("secrets %q and %q must be %d hex characters and differ", a, b, 2*secretBytes)
	}
}

func TestClipAndFirstLine(t *testing.T) {
	if got := Clip("  héllo wörld  ", 5); got != "héllo" {
		t.Fatalf("Clip() = %q", got)
	}
	if got := FirstLine("KAN-1 fix\nbody"); got != "KAN-1 fix" {
		t.Fatalf("FirstLine() = %q", got)
	}
}
