// Package jira reads Jira's CSV export ("Export all fields") into the neutral external model. The parser is tolerant:
// rows it cannot use are skipped with a warning. Unreadable, oversized or non-Jira input returns an error, never a
// panic.
package jira

import (
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// ErrNotJiraExport is returned when the CSV has no Summary column, which every Jira export has.
var ErrNotJiraExport = apperror.WithCode(apperror.KindValidation, "import.not_jira_export",
	"El archivo no parece una exportacion de Jira: falta la columna Summary")

// columns are the header positions the parser reads. A repeated header gives several positions.
type columns struct {
	summary, key, issueType, status, statusCategory, priority []int
	assignee, reporter, created, updated, due, labels         []int
	components, description, parent, comments, attachments    []int
	projectKey, projectName, projectDescription               []int
}

func newColumns(header []string) columns {
	return columns{
		summary:            columnsNamed(header, "Summary"),
		key:                columnsNamed(header, "Issue key"),
		issueType:          columnsNamed(header, "Issue Type"),
		status:             columnsNamed(header, "Status"),
		statusCategory:     columnsNamed(header, "Status Category"),
		priority:           columnsNamed(header, "Priority"),
		assignee:           columnsNamed(header, "Assignee"),
		reporter:           columnsNamed(header, "Reporter"),
		created:            columnsNamed(header, "Created"),
		updated:            columnsNamed(header, "Updated"),
		due:                columnsNamed(header, "Due Date"),
		labels:             columnsNamed(header, "Labels"),
		components:         columnsNamed(header, "Component/s"),
		description:        columnsNamed(header, "Description"),
		parent:             columnsNamed(header, "Parent"),
		comments:           columnsNamed(header, "Comment"),
		attachments:        columnsNamed(header, "Attachment"),
		projectKey:         columnsNamed(header, "Project key"),
		projectName:        columnsNamed(header, "Project name"),
		projectDescription: columnsNamed(header, "Project description"),
	}
}

// projectBuild is a project under construction with its statuses, in order of first appearance.
type projectBuild struct {
	project    external.Project
	categories map[string]external.StatusCategory
	statuses   []string
}

// parser holds the state of one Parse call.
type parser struct {
	cols     columns
	seen     map[string]bool
	userSeen map[string]bool
	users    []external.User
	projects map[string]*projectBuild
	keys     []string
	warn     warnings
}

// Parse reads a Jira CSV export from r. Issues are grouped by project key in the order the file lists them. Each
// person is referenced by display name, because the export carries no account ids or emails. Parent links that point
// nowhere or close a cycle are removed and reported in Warnings.
func Parse(r io.Reader) (external.Workspace, error) {
	if r == nil {
		return external.Workspace{}, domain.ErrBadCSV
	}
	data, err := io.ReadAll(io.LimitReader(r, domain.MaxFileBytes+1))
	if err != nil {
		return external.Workspace{}, domain.ErrBadCSV
	}
	table, err := domain.ParseCSV(data)
	if err != nil {
		return external.Workspace{}, err
	}
	cols := newColumns(table.Header)
	if len(cols.summary) == 0 {
		return external.Workspace{}, ErrNotJiraExport
	}
	p := &parser{
		cols:     cols,
		seen:     map[string]bool{},
		userSeen: map[string]bool{},
		projects: map[string]*projectBuild{},
	}
	if len(cols.components) > 0 {
		p.warn.addf("components are not imported: the neutral model has no components")
	}
	for i, rec := range table.Rows {
		p.row(i+1, rec)
	}
	return p.workspace(), nil
}

// row reads one data row. n is the 1-based row number used in warnings.
func (p *parser) row(n int, rec []string) {
	summary := firstAt(rec, p.cols.summary)
	if summary == "" {
		p.warn.addf("row %d: no summary, row skipped", n)
		return
	}
	ref := firstAt(rec, p.cols.key)
	if ref == "" {
		ref = fmt.Sprintf("row-%d", n)
		p.warn.addf("row %d: no issue key, %s used", n, ref)
	}
	if p.seen[ref] {
		p.warn.addf("row %d: issue %s appears twice, row skipped", n, ref)
		return
	}
	p.seen[ref] = true

	pb := p.project(rec)
	issue := external.Issue{
		Ref:         ref,
		ParentRef:   firstAt(rec, p.cols.parent),
		Title:       summary,
		Description: firstAt(rec, p.cols.description),
		Type:        firstAt(rec, p.cols.issueType),
		Priority:    firstAt(rec, p.cols.priority),
		Status:      firstAt(rec, p.cols.status),
		Labels:      dedupe(valuesAt(rec, p.cols.labels)),
		Created:     p.dateTime(n, "created", firstAt(rec, p.cols.created)),
		Updated:     p.dateTime(n, "updated", firstAt(rec, p.cols.updated)),
		Due:         p.dueDay(n, firstAt(rec, p.cols.due)),
	}
	if name := p.userRef(firstAt(rec, p.cols.assignee)); name != "" {
		issue.AssigneeRefs = []string{name}
	}
	issue.ReporterRef = p.userRef(firstAt(rec, p.cols.reporter))
	if issue.Status != "" {
		p.noteStatus(n, pb, issue.Status, firstAt(rec, p.cols.statusCategory))
	}
	for _, cell := range valuesAt(rec, p.cols.comments) {
		c, note := parseComment(cell)
		if note != "" {
			p.warn.addf("row %d: %s", n, note)
		}
		c.AuthorRef = p.userRef(c.AuthorRef)
		issue.Comments = append(issue.Comments, c)
	}
	for _, cell := range valuesAt(rec, p.cols.attachments) {
		a, ok := parseAttachment(cell)
		if !ok {
			p.warn.addf("row %d: attachment skipped, expected date;author;name;http(s) url", n)
			continue
		}
		issue.Attachments = append(issue.Attachments, a)
	}
	pb.project.Issues = append(pb.project.Issues, issue)
}

// project returns the project of the row, creating it the first time its key appears.
func (p *parser) project(rec []string) *projectBuild {
	key := firstAt(rec, p.cols.projectKey)
	pb, ok := p.projects[key]
	if !ok {
		pb = &projectBuild{
			project:    external.Project{Key: key},
			categories: map[string]external.StatusCategory{},
		}
		p.projects[key] = pb
		p.keys = append(p.keys, key)
	}
	if pb.project.Name == "" {
		pb.project.Name = firstAt(rec, p.cols.projectName)
	}
	if pb.project.Description == "" {
		pb.project.Description = firstAt(rec, p.cols.projectDescription)
	}
	return pb
}

// noteStatus records the category of a status the first time the project shows it.
func (p *parser) noteStatus(n int, pb *projectBuild, name, category string) {
	if _, known := pb.categories[name]; known {
		return
	}
	c, ok := mapStatus(name, category)
	if !ok {
		p.warn.addf("row %d: status %q is not recognised, treated as to do", n, name)
	}
	pb.categories[name] = c
	pb.statuses = append(pb.statuses, name)
}

// userRef registers a person by display name and returns the reference, or "" for an empty name.
func (p *parser) userRef(name string) string {
	if name == "" {
		return ""
	}
	if !p.userSeen[name] {
		p.userSeen[name] = true
		p.users = append(p.users, external.User{Ref: name, Name: name})
	}
	return name
}

func (p *parser) dateTime(n int, field, value string) *time.Time {
	if value == "" {
		return nil
	}
	t, ok := parseDateTime(value)
	if !ok {
		p.warn.addf("row %d: %s date not recognised, left empty", n, field)
		return nil
	}
	return &t
}

func (p *parser) dueDay(n int, value string) *time.Time {
	t := p.dateTime(n, "due", value)
	if t == nil {
		return nil
	}
	day := calendarDay(*t)
	return &day
}

// workspace assembles the result once every row is read.
func (p *parser) workspace() external.Workspace {
	ws := external.Workspace{Source: external.SourceJira, Users: p.users}
	for _, key := range p.keys {
		pb := p.projects[key]
		pb.project.Statuses = orderStatuses(pb)
		ws.Projects = append(ws.Projects, pb.project)
	}
	linkParents(ws.Projects, &p.warn)
	ws.Warnings = p.warn.messages()
	return ws
}

// categoryRank orders statuses in workflow order: to do, in progress, done.
var categoryRank = map[external.StatusCategory]int{
	external.CategoryTodo:       0,
	external.CategoryInProgress: 1,
	external.CategoryDone:       2,
}

// orderStatuses lists the statuses of a project by category. Jira exports carry no workflow order, so statuses keep
// their order of first appearance inside each category.
func orderStatuses(pb *projectBuild) []external.Status {
	out := make([]external.Status, 0, len(pb.statuses))
	for _, name := range pb.statuses {
		out = append(out, external.Status{Name: name, Category: pb.categories[name]})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return categoryRank[out[i].Category] < categoryRank[out[j].Category]
	})
	return out
}
