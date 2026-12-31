package clickup

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// bracketList reads a list cell such as "[a, b]" or "a, b". A JSON array of strings is read as JSON first, so
// items may contain commas. Empty items are dropped.
func bracketList(s string) []string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		var items []string
		if err := json.Unmarshal([]byte(s), &items); err == nil {
			return cleanItems(items)
		}
		s = s[1 : len(s)-1]
	}
	return cleanItems(strings.Split(s, ","))
}

func cleanItems(items []string) []string {
	var out []string
	for _, it := range items {
		it = strings.Trim(strings.TrimSpace(domain.Sanitize(it)), `"'`)
		it = strings.TrimSpace(it)
		if it != "" {
			out = append(out, it)
		}
	}
	return out
}

// rawAttachment is one entry of a JSON attachments cell.
type rawAttachment struct {
	Title string `json:"title"`
	Name  string `json:"name"`
	URL   string `json:"url"`
}

// parseAttachments reads either a JSON array of objects with title or name and url, or a bracketed list of
// links or file names. Attachments are only listed: nothing is downloaded.
func parseAttachments(s string) ([]external.Attachment, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if strings.HasPrefix(s, "[") && strings.Contains(s, "{") {
		var raw []rawAttachment
		if err := json.Unmarshal([]byte(s), &raw); err != nil {
			return nil, err
		}
		out := make([]external.Attachment, 0, len(raw))
		for _, a := range raw {
			name := firstNonEmpty(a.Title, a.Name, a.URL)
			if name == "" {
				continue
			}
			out = append(out, external.Attachment{Name: name, URL: a.URL})
		}
		return out, nil
	}
	var out []external.Attachment
	for _, item := range bracketList(s) {
		out = append(out, attachmentFromItem(item))
	}
	return out, nil
}

// attachmentFromItem names a link after its last path segment. Items that are not http(s) links keep their text
// as the name and have no URL.
func attachmentFromItem(item string) external.Attachment {
	if !strings.HasPrefix(item, "http://") && !strings.HasPrefix(item, "https://") {
		return external.Attachment{Name: item}
	}
	name := item
	if i := strings.IndexAny(name, "?#"); i >= 0 {
		name = name[:i]
	}
	name = name[strings.LastIndex(name, "/")+1:]
	if name == "" {
		name = item
	}
	return external.Attachment{Name: name, URL: item}
}

// rawComment is one entry of a JSON comments cell. Keys are read from either of their common names.
type rawComment struct {
	Author  string          `json:"author"`
	User    string          `json:"user"`
	Text    string          `json:"text"`
	Body    string          `json:"body"`
	Date    json.RawMessage `json:"date"`
	Created json.RawMessage `json:"created"`
}

// parseComments reads a JSON array of comment objects. An unreadable cell returns an error and no comments.
func parseComments(s string) ([]external.Comment, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var raw []rawComment
	if err := json.Unmarshal([]byte(s), &raw); err != nil {
		return nil, err
	}
	out := make([]external.Comment, 0, len(raw))
	for _, c := range raw {
		created := rawTime(c.Date)
		if created == nil {
			created = rawTime(c.Created)
		}
		out = append(out, external.Comment{
			AuthorRef: domain.Sanitize(strings.TrimSpace(firstNonEmpty(c.Author, c.User))),
			Body:      domain.Sanitize(firstNonEmpty(c.Text, c.Body)),
			Created:   created,
		})
	}
	return out, nil
}

// rawTime reads a JSON date value, either a string or a number. It returns nil when the value is missing or
// unreadable.
func rawTime(raw json.RawMessage) *time.Time {
	s := strings.Trim(strings.TrimSpace(string(raw)), `"`)
	if s == "" || s == "null" {
		return nil
	}
	t, ok := parseTimestamp(s)
	if !ok {
		return nil
	}
	return &t
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}
