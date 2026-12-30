package domain

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/platform/apperror"
)

// Feed kinds: a comment is one entry, and the changes of one patch form one history entry.
const (
	FeedKindComment = "comment"
	FeedKindHistory = "history"
)

// Feed filters accepted by the activity endpoint.
const (
	ActivityFilterAll      = "all"
	ActivityFilterComments = "comments"
	ActivityFilterHistory  = "history"
)

// Page size bounds of the activity feed.
const (
	DefaultActivityLimit = 25
	MaxActivityLimit     = 100
)

var (
	ErrInvalidActivityFilter = apperror.WithCode(apperror.KindValidation, "issue.invalid_activity_filter", "the activity filter must be all, comments or history")
	ErrInvalidActivityLimit  = apperror.WithCode(apperror.KindValidation, "issue.invalid_activity_limit", "the limit must be between 1 and 100")
	ErrInvalidActivityCursor = apperror.WithCode(apperror.KindValidation, "issue.invalid_activity_cursor", "the activity cursor is not valid")
)

// fieldLabels maps the internal field names of changes to the names shown in the feed.
var fieldLabels = map[string]string{
	"fix_versions":               "Fix versions",
	"affects_versions":           "Affected versions",
	"components":                 "Components",
	"summary":                    "Summary",
	"description":                "Description",
	"status":                     "Status",
	"priority":                   "Priority",
	"assignee":                   "Assignee",
	"assignee_id":                "Assignee",
	"reporter":                   "Reporter",
	"issue_type":                 "Type",
	"labels":                     "Labels",
	"due_date":                   "Due date",
	"start_date":                 "Start date",
	"story_points":               "Story points",
	"original_estimate":          "Original estimate",
	"remaining_estimate":         "Remaining estimate",
	"flagged":                    "Flagged",
	"parent":                     "Parent",
	"links":                      "Links",
	"resolution":                 "Resolution",
	"project":                    "Project",
	"sprint":                     "Sprint",
	"original_estimate_seconds":  "Original estimate",
	"remaining_estimate_seconds": "Remaining estimate",
}

// FieldLabel returns the name of a changed field. Unknown fields keep their internal name.
func FieldLabel(field string) string {
	if label, ok := fieldLabels[field]; ok {
		return label
	}
	return field
}

// ParseActivityFilter validates the filter query value. An empty value means all.
func ParseActivityFilter(value string) (string, error) {
	switch value {
	case "":
		return ActivityFilterAll, nil
	case ActivityFilterAll, ActivityFilterComments, ActivityFilterHistory:
		return value, nil
	}
	return "", ErrInvalidActivityFilter
}

// NormalizeActivityLimit applies the default page size and rejects sizes outside 1..MaxActivityLimit.
func NormalizeActivityLimit(limit int, given bool) (int, error) {
	if !given {
		return DefaultActivityLimit, nil
	}
	if limit < 1 || limit > MaxActivityLimit {
		return 0, ErrInvalidActivityLimit
	}
	return limit, nil
}

// ActivityCursor is the position after the last entry of a page. Entries are ordered by time, kind and id,
// all descending, so the triple is unique and the order is stable when timestamps are equal.
type ActivityCursor struct {
	At   time.Time `json:"t"`
	Kind string    `json:"k"`
	ID   uuid.UUID `json:"i"`
}

// EncodeActivityCursor returns the opaque form of the cursor.
func EncodeActivityCursor(c ActivityCursor) string {
	raw, _ := json.Marshal(c) // the struct has only plain fields, marshaling cannot fail
	return base64.RawURLEncoding.EncodeToString(raw)
}

// DecodeActivityCursor parses an opaque cursor. An empty value means the first page.
func DecodeActivityCursor(value string) (*ActivityCursor, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, ErrInvalidActivityCursor
	}
	var c ActivityCursor
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, ErrInvalidActivityCursor
	}
	if c.At.IsZero() || (c.Kind != FeedKindComment && c.Kind != FeedKindHistory) || c.ID == uuid.Nil {
		return nil, ErrInvalidActivityCursor
	}
	c.At = c.At.UTC()
	return &c, nil
}
