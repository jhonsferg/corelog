package domain

import (
	"strings"
	"testing"
)

func TestCleanFileName(t *testing.T) {
	for in, want := range map[string]string{
		"informe.pdf":            "informe.pdf",
		`C:\carpeta\informe.pdf`: "informe.pdf",
		"../../etc/passwd":       "passwd",
		"a\x00b\n.txt":           "ab.txt",
	} {
		if got, err := CleanFileName(in); err != nil || got != want {
			t.Errorf("CleanFileName(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "..", "/", strings.Repeat("a", 256)} {
		if _, err := CleanFileName(in); err == nil {
			t.Errorf("CleanFileName(%q) was accepted", in)
		}
	}
}

func TestTemplates(t *testing.T) {
	for _, template := range Templates() {
		found, ok := FindTemplate(template.Key)
		if !ok || len(found.Lists) == 0 {
			t.Errorf("template %s is incomplete", template.Key)
		}
	}
	if _, ok := FindTemplate("x"); ok {
		t.Error("unknown template found")
	}
}
