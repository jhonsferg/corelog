package domain

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// SourceCSV is the upload format of a CoreLog CSV, and the default when the upload names no source.
const SourceCSV = "csv"

// ErrUnknownSource is returned when the upload field "source" names no supported format.
var ErrUnknownSource = apperror.WithCode(apperror.KindValidation, "import.unknown_source",
	"Origen de importacion no admitido: usa csv, jira, trello, linear, asana o clickup")

// externalSources are the names the upload field "source" accepts besides "csv".
var externalSources = map[string]external.Source{
	"jira":    external.SourceJira,
	"trello":  external.SourceTrello,
	"linear":  external.SourceLinear,
	"asana":   external.SourceAsana,
	"clickup": external.SourceClickUp,
}

// ExternalSource returns the source named by the upload field "source" (already lowercased and trimmed). The bool
// is false for unknown names. "csv" is not an external source: it is the default upload format.
func ExternalSource(name string) (external.Source, bool) {
	s, ok := externalSources[name]
	return s, ok
}

// Columns of the table generated from an external export. The mapped names are the ones SuggestMapping recognises.
// The other names are not aliases, so they start unmapped: the user can map them by hand, and the import ignores
// them otherwise.
const (
	colSourceKey    = "Clave original"
	colSummary      = "Summary"
	colDescription  = "Description"
	colType         = "Issue Type"
	colPriority     = "Priority"
	colStatus       = "Status"
	colAssignee     = "Assignee"
	colReporter     = "Reporter"
	colLabels       = "Labels"
	colDue          = "Due Date"
	colStart        = "Start Date"
	colProject      = "Proyecto de origen"
	colStatusOrig   = "Estado original"
	colTypeOrig     = "Tipo original"
	colPriorityOrig = "Prioridad original"
	colAssigneeOrig = "Responsable original"
	colReporterOrig = "Informador original"
	colParentOrig   = "Padre original"
)

// generatedHeader is the column order of the CSV built from an external export.
var generatedHeader = []string{colSourceKey, colSummary, colDescription, colType, colPriority, colStatus,
	colAssignee, colReporter, colLabels, colDue, colStart, colProject, colStatusOrig, colTypeOrig,
	colPriorityOrig, colAssigneeOrig, colReporterOrig, colParentOrig}

// Limits of the generated rows that the import flow enforces (see ParseRow).
const (
	untitledTitle = "Sin título"
	maxLabelsRow  = MaxListItems
	// Statuses CoreLog ships in its default workflows. Only the category is known from the export, so issues
	// in progress or done are moved to these names; to do stays at the initial status.
	defaultInProgressStatus = "En curso"
	defaultDoneStatus       = "Hecho"
)

// typeKeys maps issue type names of the sources (English and Spanish) to the legacy keys of the default catalog.
// The importer resolves a legacy key whatever the organization named the type.
var typeKeys = map[string]string{
	"epic": "epic", "épica": "epic", "epica": "epic",
	"story": "story", "historia": "story",
	"task": "task", "tarea": "task",
	"bug": "bug", "error": "bug",
	"sub-task": "subtask", "subtask": "subtask", "subtarea": "subtask",
}

// priorityKeys maps priority names of the sources to the legacy keys of the default catalog.
var priorityKeys = map[string]string{
	"highest": "critical", "blocker": "critical", "critical": "critical", "urgent": "critical",
	"máxima": "critical", "maxima": "critical", "urgente": "critical",
	"high": "high", "major": "high", "alta": "high",
	"medium": "medium", "media": "medium",
	"low": "low", "minor": "low", "lowest": "low", "trivial": "low",
	"baja": "low", "mínima": "low", "minima": "low",
}

// noPriority are the names that mean the source has no priority at all.
var noPriority = map[string]bool{"": true, "none": true, "no priority": true, "sin prioridad": true}

// Warning templates. Each one is written with the number of rows it applies to.
const (
	warnUntitled    = "%d incidencias sin título: se importaron como «Sin título»."
	warnTitle       = "%d títulos superan 255 caracteres: se recortaron y el título completo se añadió a la descripción."
	warnDescription = "%d descripciones superan 100000 caracteres: se recortó el texto de más."
	warnLabels      = "%d incidencias tienen etiquetas recortadas o descartadas (máximo 20 de 50 caracteres cada una)."
	warnStatus      = "%d incidencias pasan a «En curso» o «Hecho»: si el flujo de la organización no tiene esos estados, esas filas fallan."
	warnPeople      = "%d incidencias tienen responsable o informador con correo: esas personas deben ser miembros de la organización o la fila falla."
	warnUnmapped    = "%d valores de «%s» no tienen equivalente en CoreLog: quedaron en esa columna, sin mapear."
	warnRowLimit    = "Solo se importan las primeras 20000 incidencias (límite de filas); el resto se omitió."
	warnSizeLimit   = "Solo se importan las incidencias que caben en 10 MiB; el resto se omitió."
)

// WorkspaceCSV converts an export of another tool into the CSV file the import flow reads. Every project of the export
// goes into the table, with its name in "Proyecto de origen". Values that have no equivalent in CoreLog (users without
// an email, parents, unknown types or priorities, extra assignees) are kept in unmapped columns and reported in the
// returned warnings, which begin with the parser warnings. The file never exceeds MaxRows issues or MaxFileBytes.
func WorkspaceCSV(ws external.Workspace) ([]byte, []string, error) {
	c := newConverter(ws)
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(generatedHeader); err != nil {
		return nil, nil, err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, nil, err
	}
	written := 0
	stop := false
	for _, p := range ws.Projects {
		cats := map[string]external.StatusCategory{}
		for _, s := range p.Statuses {
			cats[strings.ToLower(strings.TrimSpace(s.Name))] = s.Category
		}
		for _, is := range p.Issues {
			if written == MaxRows {
				c.rowLimit = true
				stop = true
				break
			}
			before := buf.Len()
			cells := c.row(p, is, cats)
			record := make([]string, len(generatedHeader))
			for i, h := range generatedHeader {
				record[i] = cells[h]
			}
			if err := w.Write(record); err != nil {
				return nil, nil, err
			}
			w.Flush()
			if err := w.Error(); err != nil {
				return nil, nil, err
			}
			if buf.Len() > MaxFileBytes {
				buf.Truncate(before)
				c.sizeLimit = true
				stop = true
				break
			}
			written++
		}
		if stop {
			break
		}
	}
	return buf.Bytes(), append(append([]string(nil), ws.Warnings...), c.warnings()...), nil
}

// converter holds the lookups and the counters of one conversion.
type converter struct {
	users  map[string]external.User
	issues map[string]external.Issue

	untitled, titles, descriptions, labels, statusMoves, people int
	unmapped                                                    map[string]int
	unmappedOrder                                               []string
	rowLimit, sizeLimit                                         bool
}

func newConverter(ws external.Workspace) *converter {
	c := &converter{users: map[string]external.User{}, issues: map[string]external.Issue{}, unmapped: map[string]int{}}
	for _, u := range ws.Users {
		c.users[u.Ref] = u
	}
	for _, p := range ws.Projects {
		for _, is := range p.Issues {
			c.issues[is.Ref] = is
		}
	}
	return c
}

// warnings lists the conversion notes in a fixed order, only for the cases that happened.
func (c *converter) warnings() []string {
	var out []string
	add := func(n int, tmpl string) {
		if n > 0 {
			out = append(out, fmt.Sprintf(tmpl, n))
		}
	}
	add(c.untitled, warnUntitled)
	add(c.titles, warnTitle)
	add(c.descriptions, warnDescription)
	add(c.labels, warnLabels)
	add(c.statusMoves, warnStatus)
	add(c.people, warnPeople)
	for _, col := range c.unmappedOrder {
		out = append(out, fmt.Sprintf(warnUnmapped, c.unmapped[col], col))
	}
	if c.rowLimit {
		out = append(out, warnRowLimit)
	}
	if c.sizeLimit {
		out = append(out, warnSizeLimit)
	}
	return out
}

// keep stores a value in an unmapped column. Values already in the column are joined with ", ".
func (c *converter) keep(cells map[string]string, col, value string) {
	if value == "" {
		return
	}
	if cells[col] != "" {
		cells[col] += ", " + value
	} else {
		cells[col] = value
	}
	if c.unmapped[col] == 0 {
		c.unmappedOrder = append(c.unmappedOrder, col)
	}
	c.unmapped[col]++
}

// row converts one issue of one project into the cells of the generated table, keyed by column name.
func (c *converter) row(p external.Project, is external.Issue, cats map[string]external.StatusCategory) map[string]string {
	cells := map[string]string{}
	cells[colSourceKey] = oneLine(is.Ref)
	cells[colProject] = oneLine(p.Name)
	if cells[colProject] == "" {
		cells[colProject] = oneLine(p.Key)
	}

	title := oneLine(is.Title)
	if title == "" {
		title = untitledTitle
		c.untitled++
	}
	var extra []string
	cells[colSummary] = title
	if utf8.RuneCountInString(title) > MaxSummary {
		cells[colSummary] = truncRunes(title, MaxSummary)
		extra = append(extra, "### Título completo\n\n"+title)
		c.titles++
	}
	if len(is.Comments) > 0 {
		extra = append(extra, c.comments(is.Comments))
	}
	if len(is.Attachments) > 0 {
		extra = append(extra, c.attachments(is.Attachments))
	}
	cells[colDescription] = c.fit(strings.TrimSpace(is.Description), strings.Join(extra, "\n\n"))

	if t := strings.TrimSpace(is.Type); t != "" {
		if key, ok := typeKeys[strings.ToLower(t)]; ok {
			cells[colType] = key
		} else {
			c.keep(cells, colTypeOrig, t)
		}
	}
	if pr := strings.TrimSpace(is.Priority); !noPriority[strings.ToLower(pr)] {
		if key, ok := priorityKeys[strings.ToLower(pr)]; ok {
			cells[colPriority] = key
		} else {
			c.keep(cells, colPriorityOrig, pr)
		}
	}

	cells[colStatusOrig] = oneLine(is.Status)
	switch cats[strings.ToLower(strings.TrimSpace(is.Status))] {
	case external.CategoryInProgress:
		cells[colStatus] = defaultInProgressStatus
		c.statusMoves++
	case external.CategoryDone:
		cells[colStatus] = defaultDoneStatus
		c.statusMoves++
	}

	c.assignees(cells, is)
	if is.ReporterRef != "" {
		u := c.user(is.ReporterRef)
		if email := c.email(u); email != "" {
			cells[colReporter] = email
			c.people++
		} else {
			c.keep(cells, colReporterOrig, displayName(u, is.ReporterRef))
		}
	}

	cells[colLabels] = c.labelCell(is.Labels)
	if is.Due != nil {
		cells[colDue] = is.Due.UTC().Format("2006-01-02")
	}
	if is.Start != nil {
		cells[colStart] = is.Start.UTC().Format("2006-01-02")
	}
	if is.ParentRef != "" {
		parent := oneLine(is.ParentRef)
		if pi, ok := c.issues[is.ParentRef]; ok && oneLine(pi.Title) != "" {
			parent += " " + oneLine(pi.Title)
		}
		c.keep(cells, colParentOrig, parent)
	}
	return cells
}

// assignees maps the first assignee with an email; the others and the ones without email keep their names.
func (c *converter) assignees(cells map[string]string, is external.Issue) {
	mapped := false
	for _, ref := range is.AssigneeRefs {
		u := c.user(ref)
		if email := c.email(u); email != "" && !mapped {
			cells[colAssignee] = email
			mapped = true
			c.people++
			continue
		}
		c.keep(cells, colAssigneeOrig, displayName(u, ref))
	}
}

// user returns the person of a reference, or the zero person when the export does not list it.
func (c *converter) user(ref string) external.User {
	return c.users[ref]
}

// email returns the lowercased email of a person when it is valid for the importer, otherwise "".
func (c *converter) email(u external.User) string {
	e := strings.ToLower(strings.TrimSpace(u.Email))
	if strings.ContainsAny(e, " ,;") || !looksLikeEmail(e) {
		return ""
	}
	return e
}

// displayName is the name of a person, falling back to the email and then to the reference.
func displayName(u external.User, ref string) string {
	if n := oneLine(u.Name); n != "" {
		return n
	}
	if e := strings.TrimSpace(u.Email); e != "" {
		return e
	}
	return oneLine(ref)
}

// labelCell joins the labels with commas, the separator the importer splits on. Labels are cut to the list limits.
func (c *converter) labelCell(labels []string) string {
	var out []string
	cut := false
	for _, raw := range labels {
		for _, part := range strings.FieldsFunc(raw, isListSeparator) {
			l := oneLine(part)
			if l == "" {
				continue
			}
			if len(out) == maxLabelsRow {
				cut = true
				break
			}
			if utf8.RuneCountInString(l) > MaxListItemLen {
				l = truncRunes(l, MaxListItemLen)
				cut = true
			}
			out = append(out, l)
		}
	}
	if cut {
		c.labels++
	}
	return strings.Join(out, ",")
}

// comments renders the comments under a Spanish heading, each with its author and date.
func (c *converter) comments(comments []external.Comment) string {
	var b strings.Builder
	b.WriteString("### Comentarios de origen")
	for _, cm := range comments {
		b.WriteString("\n\n**" + displayName(c.user(cm.AuthorRef), cm.AuthorRef) + "**")
		if cm.Created != nil {
			b.WriteString(" (" + cm.Created.UTC().Format("2006-01-02") + ")")
		}
		if body := strings.TrimSpace(cm.Body); body != "" {
			b.WriteString(":\n\n" + body)
		}
	}
	return b.String()
}

// attachments lists the attachments under a Spanish heading. Files are not downloaded: only their names and links.
func (c *converter) attachments(attachments []external.Attachment) string {
	var b strings.Builder
	b.WriteString("### Adjuntos de origen")
	for _, a := range attachments {
		name := oneLine(a.Name)
		if name == "" {
			name = "adjunto"
		}
		b.WriteString("\n\n- " + name)
		if u := strings.TrimSpace(a.URL); u != "" {
			b.WriteString(": " + u)
		}
	}
	return b.String()
}

// fit joins the description with the appended sections and keeps the result within MaxDescription characters. The
// appended text is the part cut first.
func (c *converter) fit(base, extra string) string {
	text := base
	if extra != "" {
		if text != "" {
			text += "\n\n"
		}
		text += extra
	}
	if utf8.RuneCountInString(text) > MaxDescription {
		c.descriptions++
		return truncRunes(text, MaxDescription)
	}
	return text
}

// oneLine collapses all whitespace, including line breaks, into single spaces.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// isListSeparator reports the characters the importer splits list cells on.
func isListSeparator(r rune) bool { return r == ',' || r == ';' }

// truncRunes keeps the first n characters of s.
func truncRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
