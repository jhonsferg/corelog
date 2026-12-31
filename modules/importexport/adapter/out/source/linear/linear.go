// Package linear reads the issues CSV export of Linear and produces the neutral model of the importexport module.
//
// Mapping decisions:
//   - One external project per Linear team. Workflow states belong to a team, so a team is the only unit whose
//     statuses are coherent. Linear projects span teams and would mix workflows, so they are not mapped and the
//     Linear project column is not imported (the neutral model has no place for it).
//   - The project key is the prefix of the issue ID ("ENG" in "ENG-12").
//   - Statuses are the state names of the export, grouped into categories by name (see status.go).
//   - Creator and assignee are display names; a name is also the user reference.
//   - The export has no issue type, start date, comments or attachments, so those fields stay empty.
package linear

import (
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// Column names of the export, lowercased. The required columns must exist; the others are read when present.
const (
	colID          = "id"
	colTeam        = "team"
	colTitle       = "title"
	colDescription = "description"
	colStatus      = "status"
	colPriority    = "priority"
	colCreator     = "creator"
	colAssignee    = "assignee"
	colLabels      = "labels"
	colCreated     = "created"
	colUpdated     = "updated"
	colDueDate     = "due date"
	colParent      = "parent issue"
)

// requiredColumns must be present in the header of the export.
var requiredColumns = []string{colID, colTeam, colTitle, colStatus}

// timestampLayouts are the layouts of the Created and Updated columns, tried in order.
var timestampLayouts = []string{
	time.RFC3339,
	"2006-01-02 15:04:05 -0700",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
}

func missingColumn(name string) error {
	return apperror.WithCode(apperror.KindValidation, "import.linear_missing_column",
		"El export de Linear no tiene la columna obligatoria: "+name)
}

// Parse reads a Linear issues CSV export. It returns an error only when the file as a whole cannot be used: size,
// encoding, CSV syntax, row or column limits, or a missing required column. A row that breaks a rule is skipped
// and reported in Workspace.Warnings. Parse does not panic on malformed input.
func Parse(r io.Reader) (external.Workspace, error) {
	if r == nil {
		return external.Workspace{}, domain.ErrBadCSV
	}
	// One byte beyond the limit is read so that domain.ParseCSV can report an oversized file.
	data, err := io.ReadAll(io.LimitReader(r, domain.MaxFileBytes+1))
	if err != nil {
		return external.Workspace{}, domain.ErrBadCSV
	}
	table, err := domain.ParseCSV(data)
	if err != nil {
		return external.Workspace{}, err
	}
	cols := columnIndex(table.Header)
	for _, name := range requiredColumns {
		if _, ok := cols[name]; !ok {
			return external.Workspace{}, missingColumn(name)
		}
	}
	b := newBuilder(cols)
	for i, rec := range table.Rows {
		b.add(i+1, rec)
	}
	return b.finish(), nil
}

// columnIndex maps each lowercased header name to its first column position.
func columnIndex(header []string) map[string]int {
	cols := make(map[string]int, len(header))
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(h))
		if _, dup := cols[key]; !dup && key != "" {
			cols[key] = i
		}
	}
	return cols
}

// builder accumulates the workspace row by row.
type builder struct {
	cols       map[string]int
	ids        map[string]bool
	projects   map[string]*external.Project
	teams      []string
	statusSeen map[string]bool
	users      map[string]bool
	ws         external.Workspace
	dropped    int
}

func newBuilder(cols map[string]int) *builder {
	return &builder{
		cols:       cols,
		ids:        map[string]bool{},
		projects:   map[string]*external.Project{},
		statusSeen: map[string]bool{},
		users:      map[string]bool{},
		ws:         external.Workspace{Source: external.SourceLinear},
	}
}

// warn records a message for the user. Warnings stop at domain.MaxErrorReports; the rest are counted.
func (b *builder) warn(msg string) {
	if len(b.ws.Warnings) < domain.MaxErrorReports {
		b.ws.Warnings = append(b.ws.Warnings, msg)
		return
	}
	b.dropped++
}

// add imports one data row. number is the 1-based data row number, used when the row has no ID.
func (b *builder) add(number int, rec []string) {
	cell := func(name string) string {
		i, ok := b.cols[name]
		if !ok || i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(domain.Sanitize(rec[i]))
	}
	id := cell(colID)
	if id == "" {
		b.warn(fmt.Sprintf("fila %d: falta el ID, fila omitida", number))
		return
	}
	if b.ids[id] {
		b.warn(id + ": el ID aparece mas de una vez, fila omitida")
		return
	}
	team, title, description, status := cell(colTeam), cell(colTitle), cell(colDescription), cell(colStatus)
	if reason := reject(team, title, description, status); reason != "" {
		b.warn(id + ": " + reason + ", fila omitida")
		return
	}
	b.ids[id] = true

	project := b.projectFor(team, id)
	b.addStatus(project, status)
	creator, assignee := cell(colCreator), cell(colAssignee)
	issue := external.Issue{
		Ref:         id,
		ParentRef:   b.parent(id, cell(colParent)),
		Title:       title,
		Description: description,
		Priority:    cell(colPriority),
		Status:      status,
		ReporterRef: creator,
		Labels:      b.labels(id, cell(colLabels)),
		Created:     b.when(id, "Created", cell(colCreated), parseTimestamp),
		Updated:     b.when(id, "Updated", cell(colUpdated), parseTimestamp),
		Due:         b.when(id, "Due Date", cell(colDueDate), domain.ParseDate),
	}
	if assignee != "" {
		issue.AssigneeRefs = []string{assignee}
	}
	b.user(creator)
	b.user(assignee)
	project.Issues = append(project.Issues, issue)
}

// reject returns why a row cannot be imported, or an empty string when it can.
func reject(team, title, description, status string) string {
	switch {
	case team == "":
		return "falta el equipo"
	case title == "":
		return "falta el titulo"
	case utf8.RuneCountInString(title) > domain.MaxSummary:
		return fmt.Sprintf("el titulo supera %d caracteres", domain.MaxSummary)
	case utf8.RuneCountInString(description) > domain.MaxDescription:
		return fmt.Sprintf("la descripcion supera %d caracteres", domain.MaxDescription)
	case status == "":
		return "falta el estado"
	}
	return ""
}

// projectFor returns the project of a team, creating it on the first issue of the team. The key comes from the
// issue ID of that first issue.
func (b *builder) projectFor(team, id string) *external.Project {
	if p, ok := b.projects[team]; ok {
		return p
	}
	p := &external.Project{Key: keyOf(id), Name: team}
	b.projects[team] = p
	b.teams = append(b.teams, team)
	return p
}

// keyOf returns the project key of an issue ID: "ENG" for "ENG-12", empty when the ID has no dash.
func keyOf(id string) string {
	i := strings.LastIndexByte(id, '-')
	if i <= 0 {
		return ""
	}
	return id[:i]
}

// addStatus registers a state name in the project the first time it appears, with its category.
func (b *builder) addStatus(p *external.Project, name string) {
	seen := p.Name + "\x00" + name
	if b.statusSeen[seen] {
		return
	}
	b.statusSeen[seen] = true
	category, known := categoryOf(name)
	if !known {
		b.warn(fmt.Sprintf("equipo %s: estado desconocido %q, se trata como pendiente", p.Name, name))
	}
	p.Statuses = append(p.Statuses, external.Status{Name: name, Category: category})
}

// parent returns the parent reference of an issue. An issue cannot be its own parent.
func (b *builder) parent(id, value string) string {
	if value == id {
		b.warn(id + ": la incidencia es su propio padre, se ignora")
		return ""
	}
	return value
}

// labels splits the Labels cell on commas. Labels over the length limit are dropped, and labels beyond the
// item limit are dropped with one warning.
func (b *builder) labels(id, value string) []string {
	var out []string
	for _, p := range strings.Split(value, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if len(out) == domain.MaxListItems {
			b.warn(fmt.Sprintf("%s: mas de %d etiquetas, se descartan las demas", id, domain.MaxListItems))
			break
		}
		if utf8.RuneCountInString(p) > domain.MaxListItemLen {
			b.warn(fmt.Sprintf("%s: una etiqueta supera %d caracteres, se omite", id, domain.MaxListItemLen))
			continue
		}
		out = append(out, p)
	}
	return out
}

// when parses a date cell. An invalid date is reported and left empty; the issue is still imported.
func (b *builder) when(id, column, value string, parse func(string) (time.Time, bool)) *time.Time {
	if value == "" {
		return nil
	}
	t, ok := parse(value)
	if !ok {
		b.warn(fmt.Sprintf("%s: fecha no valida en %s, se deja vacia", id, column))
		return nil
	}
	return &t
}

// user registers a person the first time a name is referenced. A name that looks like an email is kept as email.
func (b *builder) user(name string) {
	if name == "" || b.users[name] {
		return
	}
	b.users[name] = true
	u := external.User{Ref: name, Name: name}
	if looksLikeEmail(name) {
		u.Email = name
	}
	b.ws.Users = append(b.ws.Users, u)
}

// finish orders the statuses, builds the projects in first-seen order and adds the warning count.
func (b *builder) finish() external.Workspace {
	for _, team := range b.teams {
		p := b.projects[team]
		p.Statuses = orderStatuses(p.Statuses)
		b.ws.Projects = append(b.ws.Projects, *p)
	}
	if b.dropped > 0 {
		b.ws.Warnings = append(b.ws.Warnings, fmt.Sprintf("se omitieron %d avisos mas", b.dropped))
	}
	return b.ws
}

// parseTimestamp reads a Linear timestamp. Values without a zone are read as UTC.
func parseTimestamp(s string) (time.Time, bool) {
	for _, layout := range timestampLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// looksLikeEmail is a loose check: one @ with text on both sides, a dot after it and no spaces.
func looksLikeEmail(s string) bool {
	at := strings.IndexByte(s, '@')
	return at > 0 && at < len(s)-3 && strings.Contains(s[at:], ".") && !strings.ContainsAny(s, " ,;")
}
