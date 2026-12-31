package jira

import (
	"testing"
	"time"
)

func TestParseComment(t *testing.T) {
	cases := []struct {
		name, in, author, body, note string
		created                      bool
	}{
		{"date author body", "05/Jan/26 11:00 AM;Ana Example;Hello", "Ana Example", "Hello", "", true},
		{"body keeps semicolons", "05/Jan/26 11:00 AM; Ana ;one; two", "Ana", "one; two", "", true},
		{"bad date", "someday;Ana;Hello", "Ana", "Hello", "comment date not recognised, left empty", false},
		{"no date or author", " plain text ", "", "plain text", "comment without date and author kept as plain text", false},
		{"empty body", "05/Jan/26;Ana;", "Ana", "", "", true},
	}
	for _, c := range cases {
		got, note := parseComment(c.in)
		if got.AuthorRef != c.author || got.Body != c.body || note != c.note || (got.Created != nil) != c.created {
			t.Errorf("%s: got %+v note %q", c.name, got, note)
		}
	}
	got, _ := parseComment("05/Jan/26 11:00 AM;Ana;Hello")
	if got.Created == nil || !got.Created.Equal(time.Date(2026, 1, 5, 11, 0, 0, 0, time.UTC)) {
		t.Errorf("comment date %v", got.Created)
	}
}

func TestParseAttachment(t *testing.T) {
	cases := []struct {
		name, in, wantName, wantURL string
		ok                          bool
	}{
		{"complete", "06/Jan/26;Ana;notes.txt;https://files.example.test/a", "notes.txt", "https://files.example.test/a", true},
		{"http and spaces", "d; a ; plan.pdf ; http://files.example.test/b ", "plan.pdf", "http://files.example.test/b", true},
		{"semicolon in url", "d;a;n;https://x.example.test/a;b", "n", "https://x.example.test/a;b", true},
		{"upper case scheme", "d;a;n;HTTPS://x.example.test/a", "n", "HTTPS://x.example.test/a", true},
		{"no url", "d;a;notes.txt", "", "", false},
		{"empty name", "d;a;;https://x.example.test/a", "", "", false},
		{"javascript url", "d;a;n;javascript:alert(1)", "", "", false},
		{"plain name", "notes.txt", "", "", false},
	}
	for _, c := range cases {
		got, ok := parseAttachment(c.in)
		if ok != c.ok || got.Name != c.wantName || got.URL != c.wantURL {
			t.Errorf("%s: got %+v, %v", c.name, got, ok)
		}
	}
}
