package domain

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

// Slack incoming webhooks receive a JSON message {"text": "..."} instead of the CoreLog envelope. The text uses
// Slack's mrkdwn, so &, < and > in user text are escaped as &amp;, &lt; and &gt;.
const (
	slackHost        = "hooks.slack.com"
	slackMaxText     = 3000 // bytes of the message text
	slackMaxValue    = 200  // runes of one user value before escaping
	slackMaxChanges  = 5    // changes listed in one message
	slackTruncMarker = "…"
)

// IsSlackURL reports whether the endpoint is a Slack incoming webhook: https, host exactly hooks.slack.com (any
// letter case, as DNS names are case-insensitive), no credentials and no port other than 443. Look-alikes such as
// hooks.slack.com.evil.test or hooks.slack.com@evil.test are not Slack endpoints.
func IsSlackURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	if p := u.Port(); p != "" && p != "443" {
		return false
	}
	return strings.ToLower(u.Hostname()) == slackHost
}

// slackEnvelope reads the fields of the v1 envelope that a Slack message shows.
type slackEnvelope struct {
	Event   string `json:"event"`
	Project *struct {
		Key  string `json:"key"`
		Name string `json:"name"`
	} `json:"project"`
	Issue *struct {
		Key     string `json:"key"`
		Summary string `json:"summary"`
		Status  string `json:"status"`
	} `json:"issue"`
	Actor *struct {
		Name string `json:"name"`
	} `json:"actor"`
	Changes json.RawMessage `json:"changes"`
}

type slackChange struct {
	Field string `json:"field"`
	From  any    `json:"from"`
	To    any    `json:"to"`
}

// slackEscaper escapes the three characters Slack requires in message text.
var slackEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// slackValue cuts a user value to slackMaxValue runes and escapes it. Our own markup is added around it unescaped.
func slackValue(s string) string {
	if utf8.RuneCountInString(s) > slackMaxValue {
		r := []rune(s)
		s = string(r[:slackMaxValue]) + slackTruncMarker
	}
	return slackEscaper.Replace(s)
}

// slackRaw renders a change value: strings as they are, anything else as its JSON text.
func slackRaw(v any) string {
	switch t := v.(type) {
	case nil:
		return "none"
	case string:
		return t
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

// SlackMessage turns a stored v1 envelope into a Slack message body {"text": "..."}. The text is capped at
// slackMaxText bytes; the cut never splits an escape sequence or a UTF-8 character.
func SlackMessage(payload []byte) ([]byte, error) {
	var env slackEnvelope
	if err := json.Unmarshal(payload, &env); err != nil {
		return nil, fmt.Errorf("el evento no es un JSON valido: %w", err)
	}
	lines := []string{"*CoreLog:* " + slackValue(env.Event)}
	if env.Issue != nil {
		line := "*" + slackValue(env.Issue.Key) + "* " + slackValue(env.Issue.Summary)
		if env.Issue.Status != "" {
			line += " (status: " + slackValue(env.Issue.Status) + ")"
		}
		lines = append(lines, line)
	}
	if env.Project != nil && env.Project.Name != "" {
		lines = append(lines, "Project: "+slackValue(env.Project.Name))
	}
	if env.Actor != nil && env.Actor.Name != "" {
		lines = append(lines, "By: "+slackValue(env.Actor.Name))
	}
	var changes []slackChange
	if len(env.Changes) > 0 && json.Unmarshal(env.Changes, &changes) == nil && len(changes) > 0 {
		lines = append(lines, "Changes:")
		for i, c := range changes {
			if i == slackMaxChanges {
				lines = append(lines, fmt.Sprintf("… and %d more", len(changes)-slackMaxChanges))
				break
			}
			lines = append(lines, fmt.Sprintf("• %s: %s → %s", slackValue(c.Field), slackValue(slackRaw(c.From)), slackValue(slackRaw(c.To))))
		}
	}
	text := capSlackText(strings.Join(lines, "\n"))
	return json.Marshal(struct {
		Text string `json:"text"`
	}{Text: text})
}

// capSlackText cuts the text to slackMaxText bytes. It backs up past an unfinished escape sequence and to a rune
// boundary, then marks the cut.
func capSlackText(s string) string {
	if len(s) <= slackMaxText {
		return s
	}
	cut := slackMaxText
	if i := strings.LastIndexByte(s[:cut], '&'); i >= 0 && !strings.Contains(s[i:cut], ";") {
		cut = i
	}
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + slackTruncMarker
}
