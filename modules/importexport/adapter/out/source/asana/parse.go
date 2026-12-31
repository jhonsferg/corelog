// Package asana reads the project CSV export of Asana and turns it into the neutral model of package external.
//
// The export has one row per task. Sections become statuses in the order they first appear. Completed tasks go to
// a single done status, because Asana does not record a section for a task once it is completed in this export.
// Parent tasks are written by name, so they are matched by name first and by Task ID second.
package asana

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// ErrMissingName reports an export without the Name column, which every task has.
var ErrMissingName = apperror.WithCode(apperror.KindValidation, "import.asana.missing_name",
	"El archivo de Asana no tiene la columna Name")

// Column names of the Asana project export, lowercased.
const (
	colTaskID        = "task id"
	colCreated       = "created at"
	colCompleted     = "completed at"
	colName          = "name"
	colSection       = "section/column"
	colAssignee      = "assignee"
	colAssigneeEmail = "assignee email"
	colStart         = "start date"
	colDue           = "due date"
	colTags          = "tags"
	colNotes         = "notes"
	colProjects      = "projects"
	colParent        = "parent task"
)

// Names given by the parser when the export does not carry one.
const (
	noSection      = "Sin sección"
	doneStatus     = "Completada"
	defaultProject = "Proyecto de Asana"
	rowRefPrefix   = "row-"
)

// task is one exported row, kept until the parent links and statuses are resolved.
type task struct {
	number     int
	issue      external.Issue
	name       string
	parentText string
	section    string
	done       bool
}

// builder collects the workspace while the rows are read.
type builder struct {
	cols      map[string]int
	tasks     []task
	refs      map[string]int
	users     []external.User
	userSeen  map[string]bool
	projCount map[string]int
	projOrder []string
	warnings  []string
	dropped   int
}

// Parse reads an Asana project CSV export. Only file-level problems are returned as errors. Rows that cannot be
// used are skipped, and values that exceed the CoreLog limits are trimmed; both are listed in Warnings.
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
	b := &builder{
		cols:      columnIndexes(table.Header),
		refs:      map[string]int{},
		userSeen:  map[string]bool{},
		projCount: map[string]int{},
	}
	if _, ok := b.cols[colName]; !ok {
		return external.Workspace{}, ErrMissingName
	}
	for i, rec := range table.Rows {
		b.add(i+1, rec)
	}
	if len(b.tasks) == 0 {
		return external.Workspace{}, domain.ErrEmptyFile
	}
	b.resolveParents()
	return b.workspace(), nil
}

// columnIndexes maps each lowercased header to its first column.
func columnIndexes(header []string) map[string]int {
	out := make(map[string]int, len(header))
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(h))
		if _, seen := out[key]; !seen {
			out[key] = i
		}
	}
	return out
}

// get returns the trimmed, sanitized cell of a column, or "" when the row is shorter or the column is absent.
func (b *builder) get(rec []string, column string) string {
	i, ok := b.cols[column]
	if !ok || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(domain.Sanitize(rec[i]))
}

// warn records a message for the report. Messages beyond the report limit are counted, not stored.
func (b *builder) warn(format string, args ...any) {
	if len(b.warnings) >= domain.MaxErrorReports {
		b.dropped++
		return
	}
	b.warnings = append(b.warnings, fmt.Sprintf(format, args...))
}

// add reads one data row. number is the 1-based data row number used in warnings.
func (b *builder) add(number int, rec []string) {
	name := b.get(rec, colName)
	if name == "" {
		b.warn("fila %d: sin nombre, se omite", number)
		return
	}
	ref := b.get(rec, colTaskID)
	if ref == "" {
		ref = rowRefPrefix + strconv.Itoa(number)
	}
	if _, dup := b.refs[ref]; dup {
		b.warn("fila %d: la tarea %s aparece más de una vez, se omite", number, ref)
		return
	}

	issue := external.Issue{Ref: ref}
	issue.Title = b.limit(number, "el nombre", name, domain.MaxSummary)
	issue.Description = b.limit(number, "las notas", b.get(rec, colNotes), domain.MaxDescription)
	issue.Created = b.timestamp(number, "la fecha de creación", rec)
	issue.Start = b.day(number, "la fecha de inicio", colStart, rec)
	issue.Due = b.day(number, "la fecha límite", colDue, rec)
	issue.Labels = b.labels(number, rec)
	if userRef, ok := b.person(rec); ok {
		issue.AssigneeRefs = []string{userRef}
	}

	projects := splitCell(b.get(rec, colProjects))
	for _, p := range projects {
		if b.projCount[p] == 0 {
			b.projOrder = append(b.projOrder, p)
		}
		b.projCount[p]++
	}

	b.refs[ref] = len(b.tasks)
	b.tasks = append(b.tasks, task{
		number:     number,
		issue:      issue,
		name:       name,
		parentText: b.get(rec, colParent),
		section:    b.get(rec, colSection),
		done:       b.get(rec, colCompleted) != "",
	})
}

// limit trims a value to max runes and warns when it does.
func (b *builder) limit(number int, label, value string, max int) string {
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	b.warn("fila %d: %s supera %d caracteres, se recorta", number, label, max)
	cut := 0
	for pos := range value {
		if cut == max {
			return value[:pos]
		}
		cut++
	}
	return value
}

// timestamp reads an RFC 3339 instant, such as the ones Asana writes for creation.
func (b *builder) timestamp(number int, label string, rec []string) *time.Time {
	v := b.get(rec, colCreated)
	if v == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		b.warn("fila %d: %s no es válida, se omite", number, label)
		return nil
	}
	t = t.UTC()
	return &t
}

// day reads a calendar day. The time of day is dropped, as the neutral model keeps days only.
func (b *builder) day(number int, label, column string, rec []string) *time.Time {
	v := b.get(rec, column)
	if v == "" {
		return nil
	}
	t, ok := domain.ParseDate(v)
	if !ok {
		b.warn("fila %d: %s no es válida, se omite", number, label)
		return nil
	}
	return &t
}

// labels splits the Tags cell. Items beyond the limits are skipped and reported.
func (b *builder) labels(number int, rec []string) []string {
	var out []string
	for _, item := range splitCell(b.get(rec, colTags)) {
		if len(out) == domain.MaxListItems {
			b.warn("fila %d: más de %d etiquetas, se omiten las demás", number, domain.MaxListItems)
			break
		}
		if utf8.RuneCountInString(item) > domain.MaxListItemLen {
			b.warn("fila %d: una etiqueta supera %d caracteres, se omite", number, domain.MaxListItemLen)
			continue
		}
		out = append(out, item)
	}
	return out
}

// person registers the assignee and returns the Ref that issues use to point at them. The email is the key when
// present, because it is the only identifier Asana writes for every person; otherwise the name is used.
func (b *builder) person(rec []string) (string, bool) {
	name := b.get(rec, colAssignee)
	email := strings.ToLower(b.get(rec, colAssigneeEmail))
	ref := email
	if ref == "" {
		ref = strings.ToLower(name)
	}
	if ref == "" {
		return "", false
	}
	if !b.userSeen[ref] {
		b.userSeen[ref] = true
		if name == "" {
			name = email
		}
		b.users = append(b.users, external.User{Ref: ref, Name: name, Email: email})
	}
	return ref, true
}

// splitCell splits a comma-separated cell, dropping empty items.
func splitCell(v string) []string {
	var out []string
	for _, item := range strings.Split(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// resolveParents links each task to its parent. A name is matched case-insensitively; a name shared by several
// tasks is ambiguous and is not linked. A link that would close a cycle, or that points at the task itself, is cut.
func (b *builder) resolveParents() {
	byName := map[string][]int{}
	for i, t := range b.tasks {
		key := strings.ToLower(t.name)
		byName[key] = append(byName[key], i)
	}
	parent := make([]int, len(b.tasks))
	for i, t := range b.tasks {
		parent[i] = -1
		if t.parentText == "" {
			continue
		}
		matches := byName[strings.ToLower(t.parentText)]
		switch {
		case len(matches) == 1:
			parent[i] = matches[0]
		case len(matches) > 1:
			b.warn("fila %d: el padre %q coincide con varias tareas, se omite", t.number, t.parentText)
		default:
			if j, ok := b.refs[t.parentText]; ok {
				parent[i] = j
			} else {
				b.warn("fila %d: el padre %q no está en el archivo, se omite", t.number, t.parentText)
			}
		}
		if parent[i] == i {
			parent[i] = -1
			b.warn("fila %d: una tarea no puede ser su propio padre, se omite", t.number)
		}
	}
	b.breakCycles(parent)
	for i := range b.tasks {
		if parent[i] >= 0 {
			b.tasks[i].issue.ParentRef = b.tasks[parent[i]].issue.Ref
		}
	}
}

// breakCycles walks each parent chain once. Every walk gets its own mark, so the whole pass is linear. When a walk
// reaches a task it already passed in the same walk, the link that closes the loop is removed.
func (b *builder) breakCycles(parent []int) {
	mark := make([]int, len(parent))
	for start := range parent {
		walk := start + 1
		prev := -1
		for cur := start; ; {
			if mark[cur] == walk {
				parent[prev] = -1
				b.warn("fila %d: el padre crea un ciclo, se omite", b.tasks[prev].number)
				break
			}
			if mark[cur] != 0 || parent[cur] < 0 {
				break
			}
			mark[cur] = walk
			prev = cur
			cur = parent[cur]
		}
	}
}

// workspace assembles the result from the collected tasks.
func (b *builder) workspace() external.Workspace {
	openNames := map[string]bool{}
	var statuses []external.Status
	for _, t := range b.tasks {
		if t.done {
			continue
		}
		name := sectionName(t.section)
		if !openNames[name] {
			openNames[name] = true
			statuses = append(statuses, external.Status{Name: name, Category: external.CategoryTodo})
		}
	}

	doneName := doneStatus
	for k := 2; openNames[doneName]; k++ {
		doneName = fmt.Sprintf("%s %d", doneStatus, k)
	}
	issues := make([]external.Issue, 0, len(b.tasks))
	hasDone := false
	for _, t := range b.tasks {
		issue := t.issue
		if t.done {
			issue.Status = doneName
			hasDone = true
		} else {
			issue.Status = sectionName(t.section)
		}
		issues = append(issues, issue)
	}
	if hasDone {
		statuses = append(statuses, external.Status{Name: doneName, Category: external.CategoryDone})
	}

	if b.dropped > 0 {
		b.warnings = append(b.warnings, fmt.Sprintf("se omitieron %d avisos más", b.dropped))
	}
	return external.Workspace{
		Source: external.SourceAsana,
		Projects: []external.Project{{
			Name:     b.projectName(),
			Statuses: statuses,
			Issues:   issues,
		}},
		Users:    b.users,
		Warnings: b.warnings,
	}
}

func sectionName(section string) string {
	if section == "" {
		return noSection
	}
	return section
}

// projectName picks the project the export is about: the project listed by the most tasks, since the exported
// project appears on every row and the other projects of a task appear only on some rows. Ties keep the first seen.
func (b *builder) projectName() string {
	best, bestN := "", 0
	for _, p := range b.projOrder {
		if n := b.projCount[p]; n > bestN {
			best, bestN = p, n
		}
	}
	if best == "" {
		return defaultProject
	}
	return best
}
