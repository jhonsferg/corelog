package domain

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestIsSlackURL(t *testing.T) {
	cases := map[string]bool{
		"https://hooks.slack.com/services/T000/B000/XXXX": true,
		" https://hooks.slack.com/services/T000/B000 ":    true,
		"HTTPS://HOOKS.SLACK.COM/services/T000/B000":      true,
		"https://Hooks.Slack.Com/services/T000/B000":      true,
		"https://hooks.slack.com:443/services/T000/B000":  true,

		"http://hooks.slack.com/services/T000/B000":       false,
		"ftp://hooks.slack.com/services/T000/B000":        false,
		"https://hooks.slack.com:8443/services/T000":      false,
		"https://hooks.slack.com./services/T000/B000":     false,
		"https://hooks.slack.com.evil.test/services/T000": false,
		"https://hooks.slack.com@evil.test/services/T000": false,
		"https://hooks.slack.com:x@evil.test/services":    false,
		"https://user@hooks.slack.com/services/T000":      false,
		"https://evil.test/hooks.slack.com/services":      false,
		"https://evil.test/?h=hooks.slack.com":            false,
		"https://xhooks.slack.com/services/T000":          false,
		"https://hooks-slack.com/services/T000":           false,
		"https://slack.com/services/T000":                 false,
		"https://api.slack.com/services/T000":             false,
		"https://hooks.slack.com%2eevil.test/x":           false,
		"https://example.com/hook":                        false,
		"":                                                false,
		"not a url":                                       false,
	}
	for raw, want := range cases {
		if got := IsSlackURL(raw); got != want {
			t.Errorf("IsSlackURL(%q) = %v, want %v", raw, got, want)
		}
	}
}

// slackText decodes a Slack body and checks that it has exactly one key, text.
func slackText(t *testing.T, body []byte) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	text, ok := m["text"].(string)
	if len(m) != 1 || !ok {
		t.Fatalf("body must be {\"text\": string} only, got %s", body)
	}
	return text
}

func TestSlackMessage(t *testing.T) {
	long := strings.Repeat("x", 250)
	cases := []struct {
		name    string
		payload string
		want    string
	}{
		{
			name:    "ping",
			payload: `{"event":"ping"}`,
			want:    "*CoreLog:* ping",
		},
		{
			name:    "issue created with project and actor",
			payload: `{"event":"issue.created","project":{"key":"CORE","name":"Core"},"issue":{"key":"CORE-1","summary":"Fix login","status":"Open"},"actor":{"name":"Ana"}}`,
			want:    "*CoreLog:* issue.created\n*CORE-1* Fix login (status: Open)\nProject: Core\nBy: Ana",
		},
		{
			name:    "issue without status",
			payload: `{"event":"issue.deleted","issue":{"key":"CORE-2","summary":"Old"}}`,
			want:    "*CoreLog:* issue.deleted\n*CORE-2* Old",
		},
		{
			name:    "sprint event has no issue",
			payload: `{"event":"sprint.started","project":{"key":"CORE","name":"Core"},"actor":{"name":"Ana"}}`,
			want:    "*CoreLog:* sprint.started\nProject: Core\nBy: Ana",
		},
		{
			name:    "transition lists the status change",
			payload: `{"event":"issue.transitioned","issue":{"key":"CORE-1","summary":"Fix","status":"Done"},"changes":[{"field":"status","from":"Open","to":"Done"}]}`,
			want:    "*CoreLog:* issue.transitioned\n*CORE-1* Fix (status: Done)\nChanges:\n• status: Open → Done",
		},
		{
			name:    "non string change values are rendered as JSON",
			payload: `{"event":"issue.updated","changes":[{"field":"points","from":3,"to":null},{"field":"done","from":false,"to":true}]}`,
			want:    "*CoreLog:* issue.updated\nChanges:\n• points: 3 → none\n• done: false → true",
		},
		{
			name:    "null changes add no section",
			payload: `{"event":"issue.updated","changes":null}`,
			want:    "*CoreLog:* issue.updated",
		},
		{
			name: "changes are capped at five",
			payload: `{"event":"issue.updated","changes":[` +
				`{"field":"f1","from":"a","to":"b"},{"field":"f2","from":"a","to":"b"},{"field":"f3","from":"a","to":"b"},` +
				`{"field":"f4","from":"a","to":"b"},{"field":"f5","from":"a","to":"b"},{"field":"f6","from":"a","to":"b"},` +
				`{"field":"f7","from":"a","to":"b"}]}`,
			want: "*CoreLog:* issue.updated\nChanges:\n• f1: a → b\n• f2: a → b\n• f3: a → b\n• f4: a → b\n• f5: a → b\n… and 2 more",
		},
		{
			name:    "ampersand, less than and greater than are escaped in user text",
			payload: `{"event":"comment.created","project":{"key":"CORE","name":"R&D <core>"},"issue":{"key":"CORE-3","summary":"<script>&amp; </a>"},"actor":{"name":"A & B"}}`,
			want:    "*CoreLog:* comment.created\n*CORE-3* &lt;script&gt;&amp;amp; &lt;/a&gt;\nProject: R&amp;D &lt;core&gt;\nBy: A &amp; B",
		},
		{
			name:    "escaping applies to change values and fields",
			payload: `{"event":"issue.updated","changes":[{"field":"a<b","from":"x&y","to":"<z>"}]}`,
			want:    "*CoreLog:* issue.updated\nChanges:\n• a&lt;b: x&amp;y → &lt;z&gt;",
		},
		{
			name:    "long user values are cut to 200 runes",
			payload: `{"event":"issue.created","issue":{"key":"CORE-4","summary":"` + long + `"}}`,
			want:    "*CoreLog:* issue.created\n*CORE-4* " + strings.Repeat("x", 200) + "…",
		},
		{
			name:    "multibyte user text is kept whole",
			payload: `{"event":"issue.created","issue":{"key":"CORE-5","summary":"ñandú ✓"}}`,
			want:    "*CoreLog:* issue.created\n*CORE-5* ñandú ✓",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := SlackMessage([]byte(tc.payload))
			if err != nil {
				t.Fatalf("SlackMessage: %v", err)
			}
			if got := slackText(t, body); got != tc.want {
				t.Fatalf("text =\n%q\nwant\n%q", got, tc.want)
			}
		})
	}
}

func TestSlackMessageRejectsInvalidJSON(t *testing.T) {
	for _, payload := range []string{"", "not json", `{"event":`} {
		if _, err := SlackMessage([]byte(payload)); err == nil {
			t.Errorf("SlackMessage(%q) accepted invalid JSON", payload)
		}
	}
}

func TestSlackMessageCapsTheTextWithoutBreakingEscapes(t *testing.T) {
	// Five changes of 200 "<" in each of field, from and to: far above the cap once escaped.
	lt := strings.Repeat("<", 200)
	var parts []string
	for i := 0; i < 5; i++ {
		parts = append(parts, `{"field":"`+lt+`","from":"`+lt+`","to":"`+lt+`"}`)
	}
	payload := `{"event":"issue.updated","changes":[` + strings.Join(parts, ",") + `]}`
	body, err := SlackMessage([]byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	text := slackText(t, body)
	if !strings.HasSuffix(text, "…") {
		t.Fatalf("a capped text must end with the marker, got %d bytes", len(text))
	}
	trimmed := strings.TrimSuffix(text, "…")
	if len(trimmed) > slackMaxText {
		t.Fatalf("text is %d bytes, cap is %d", len(trimmed), slackMaxText)
	}
	if strings.ContainsAny(text, "<>") {
		t.Fatal("a raw < or > reached Slack")
	}
	if i := strings.LastIndexByte(trimmed, '&'); i >= 0 && !strings.Contains(trimmed[i:], ";") {
		t.Fatalf("the cut split an escape sequence: ...%q", trimmed[i:])
	}
	if !utf8.ValidString(text) {
		t.Fatal("the cut split a UTF-8 character")
	}
}

func TestCapSlackTextBoundaries(t *testing.T) {
	short := strings.Repeat("a", slackMaxText)
	if got := capSlackText(short); got != short {
		t.Fatal("a text at the cap must not change")
	}
	// The byte at the cap starts an escape: the escape is dropped entirely.
	s := strings.Repeat("a", slackMaxText-2) + "&amp;"
	if got := capSlackText(s); got != strings.Repeat("a", slackMaxText-2)+"…" {
		t.Fatalf("escape not dropped: %q", got[len(got)-10:])
	}
	// A multibyte rune straddles the cap: it is dropped whole.
	s = strings.Repeat("a", slackMaxText-1) + "ñ"
	if got := capSlackText(s); got != strings.Repeat("a", slackMaxText-1)+"…" || !utf8.ValidString(got) {
		t.Fatalf("rune split: %q", got)
	}
}
