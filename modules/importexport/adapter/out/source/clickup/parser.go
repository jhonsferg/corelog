// Package clickup reads the task CSV export of ClickUp into the neutral external model. Each list becomes a
// project, statuses are categorised by name, and dates may be epoch milliseconds or text. No sample export is
// checked into the repository: the column names and the JSON-like cells are assumptions, covered by testdata.
package clickup

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// Column names, lowercased and trimmed as the header is matched.
const (
	colTaskID      = "task id"
	colTaskName    = "task name"
	colTaskContent = "task content"
	colStatus      = "status"
	colDateCreated = "date created"
	colDueDate     = "due date"
	colStartDate   = "start date"
	colParentID    = "parent id"
	colAssignees   = "assignees"
	colTags        = "tags"
	colPriority    = "priority"
	colListName    = "list name"
	colFolderName  = "folder name"
	colSpaceName   = "space name"
	colAttachments = "attachments"
	colComments    = "comments"
)

// requiredColumns must be present in the header; the other columns are optional.
var requiredColumns = []string{colTaskID, colTaskName, colListName}

// Parse reads a ClickUp task export. The file is limited as every import is (size, rows and columns, see
// domain.ParseCSV). Rows that cannot be used are skipped and described in Workspace.Warnings; over-long values
// are cut to the limits of the domain and reported the same way.
func Parse(r io.Reader) (external.Workspace, error) {
	if r == nil {
		return external.Workspace{}, domain.ErrEmptyFile
	}
	data, err := io.ReadAll(io.LimitReader(r, domain.MaxFileBytes+1))
	if err != nil {
		return external.Workspace{}, domain.ErrBadCSV
	}
	if len(data) > domain.MaxFileBytes {
		return external.Workspace{}, domain.ErrFileTooLarge
	}
	table, err := domain.ParseCSV(data)
	if err != nil {
		return external.Workspace{}, err
	}
	cols := columnIndex(table.Header)
	for _, name := range requiredColumns {
		if _, ok := cols[name]; !ok {
			return external.Workspace{}, errMissingColumn(name)
		}
	}
	p := newParser(cols)
	for i, rec := range table.Rows {
		p.addRow(i+1, rec)
	}
	return p.result(), nil
}

func errMissingColumn(name string) error {
	return apperror.WithCode(apperror.KindValidation, "import.clickup_missing_column",
		"Falta la columna obligatoria de ClickUp: "+name)
}

// columnIndex maps each lowercased header name to its first column.
func columnIndex(header []string) map[string]int {
	idx := make(map[string]int, len(header))
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(h))
		if _, dup := idx[key]; !dup && key != "" {
			idx[key] = i
		}
	}
	return idx
}

// listKey identifies a ClickUp list: the same list name can exist in two folders or spaces.
type listKey struct {
	space, folder, list string
}

type parser struct {
	cols     map[string]int
	ws       external.Workspace
	projects map[listKey]int
	refs     map[string]bool
	users    map[string]bool
	warnings reporter
}

func newParser(cols map[string]int) *parser {
	return &parser{
		cols:     cols,
		ws:       external.Workspace{Source: external.SourceClickUp},
		projects: map[listKey]int{},
		refs:     map[string]bool{},
		users:    map[string]bool{},
	}
}

// addRow turns one data row into an issue of its list. n is the 1-based data row number, used in warnings.
func (p *parser) addRow(n int, rec []string) {
	ref := p.cell(rec, colTaskID)
	if ref == "" {
		p.warnings.add("fila %d: sin Task ID, se omite", n)
		return
	}
	if p.refs[ref] {
		p.warnings.add("fila %d: Task ID %s repetido, se omite", n, ref)
		return
	}
	title := p.cell(rec, colTaskName)
	if title == "" {
		p.warnings.add("fila %d: sin nombre de tarea, se omite", n)
		return
	}
	list := p.cell(rec, colListName)
	if list == "" {
		p.warnings.add("fila %d: sin lista, se omite", n)
		return
	}
	p.refs[ref] = true

	key := listKey{space: p.cell(rec, colSpaceName), folder: p.cell(rec, colFolderName), list: list}
	proj := p.project(key)

	status := p.cell(rec, colStatus)
	if status != "" && !hasStatus(proj.Statuses, status) {
		proj.Statuses = append(proj.Statuses, external.Status{Name: status, Category: categorize(status)})
	}

	assignees := p.list(n, p.cell(rec, colAssignees), "los asignados")
	for _, a := range assignees {
		p.addUser(a)
	}
	comments, err := parseComments(p.cell(rec, colComments))
	if err != nil {
		p.warnings.add("fila %d: los comentarios no se pueden leer, se omiten", n)
		comments = nil
	}
	for _, c := range comments {
		p.addUser(c.AuthorRef)
	}
	attachments, err := parseAttachments(p.cell(rec, colAttachments))
	if err != nil {
		p.warnings.add("fila %d: los adjuntos no se pueden leer, se omiten", n)
		attachments = nil
	}

	proj.Issues = append(proj.Issues, external.Issue{
		Ref:          ref,
		ParentRef:    p.cell(rec, colParentID),
		Title:        p.limit(n, "el nombre", title, domain.MaxSummary),
		Description:  p.limit(n, "la descripcion", p.cell(rec, colTaskContent), domain.MaxDescription),
		Priority:     p.cell(rec, colPriority),
		Status:       status,
		AssigneeRefs: assignees,
		Labels:       p.list(n, p.cell(rec, colTags), "las etiquetas"),
		Created:      p.date(n, p.cell(rec, colDateCreated), "la fecha de creacion", false),
		Due:          p.date(n, p.cell(rec, colDueDate), "la fecha de vencimiento", true),
		Start:        p.date(n, p.cell(rec, colStartDate), "la fecha de inicio", true),
		Comments:     comments,
		Attachments:  attachments,
	})
}

// project returns the project of a list, creating it on first use. The pointer is valid until the next
// project is created, so callers use it within one row.
func (p *parser) project(key listKey) *external.Project {
	idx, ok := p.projects[key]
	if !ok {
		idx = len(p.ws.Projects)
		p.projects[key] = idx
		p.ws.Projects = append(p.ws.Projects, external.Project{Name: key.list, Description: describe(key)})
	}
	return &p.ws.Projects[idx]
}

// describe names the space and folder that contain a list.
func describe(key listKey) string {
	var parts []string
	for _, s := range []string{key.space, key.folder} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " / ")
}

func hasStatus(statuses []external.Status, name string) bool {
	return slices.ContainsFunc(statuses, func(s external.Status) bool { return s.Name == name })
}

// addUser registers a person once. ClickUp names people only by name, so the name is the reference.
func (p *parser) addUser(name string) {
	if name == "" || p.users[name] {
		return
	}
	p.users[name] = true
	u := external.User{Ref: name, Name: name}
	if strings.Contains(name, "@") {
		u.Email = strings.ToLower(name)
	}
	p.ws.Users = append(p.ws.Users, u)
}

// list reads a list cell and applies the item limits of the domain.
func (p *parser) list(n int, value, label string) []string {
	items := bracketList(value)
	if len(items) > domain.MaxListItems {
		p.warnings.add("fila %d: %s supera %d elementos, se recortan", n, label, domain.MaxListItems)
		items = items[:domain.MaxListItems]
	}
	for i := range items {
		items[i] = p.limit(n, label+" (elemento)", items[i], domain.MaxListItemLen)
	}
	return items
}

// date reads a date cell. Due and start dates keep only the calendar day. A value that cannot be read is
// ignored with a warning.
func (p *parser) date(n int, value, label string, calendarDay bool) *time.Time {
	if value == "" {
		return nil
	}
	t, ok := parseTimestamp(value)
	if !ok {
		p.warnings.add("fila %d: %s no es una fecha valida, se ignora", n, label)
		return nil
	}
	if calendarDay {
		t = dayOf(t)
	}
	return &t
}

// limit cuts s to maxLen characters and reports the cut.
func (p *parser) limit(n int, label, s string, maxLen int) string {
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	p.warnings.add("fila %d: %s supera %d caracteres, se recorta", n, label, maxLen)
	return string([]rune(s)[:maxLen])
}

// cell returns the trimmed, sanitized value of a named column, or "" when the column or the cell is missing.
func (p *parser) cell(rec []string, col string) string {
	idx, ok := p.cols[col]
	if !ok || idx >= len(rec) {
		return ""
	}
	return strings.TrimSpace(domain.Sanitize(rec[idx]))
}

// result sorts each project's statuses as a workflow and returns the workspace.
func (p *parser) result() external.Workspace {
	for i := range p.ws.Projects {
		slices.SortStableFunc(p.ws.Projects[i].Statuses, func(a, b external.Status) int {
			return categoryRank(a.Category) - categoryRank(b.Category)
		})
	}
	p.ws.Warnings = p.warnings.list()
	return p.ws
}

// reporter keeps at most domain.MaxErrorReports warnings and counts the rest.
type reporter struct {
	messages []string
	dropped  int
}

func (r *reporter) add(format string, args ...any) {
	if len(r.messages) >= domain.MaxErrorReports {
		r.dropped++
		return
	}
	r.messages = append(r.messages, fmt.Sprintf(format, args...))
}

func (r *reporter) list() []string {
	if r.dropped > 0 {
		r.messages = append(r.messages, fmt.Sprintf("se omitieron %d advertencias mas", r.dropped))
	}
	return r.messages
}
