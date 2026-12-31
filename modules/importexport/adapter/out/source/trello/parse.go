// Package trello reads the JSON export of a Trello board and produces the neutral external model. Lists become
// statuses in position order, cards become issues, checklists are appended to the card description as Markdown
// task lists, and commentCard actions become comments. Archived lists and cards are skipped and counted in the
// workspace warnings. Size and count limits are the ones of the CSV import in the domain package.
package trello

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// Errors returned by Parse. Size and row limits reuse the domain errors.
var (
	ErrInvalidExport   = apperror.WithCode(apperror.KindValidation, "import.invalid_trello", "El archivo no es un export JSON de Trello valido")
	ErrTooManyStatuses = apperror.WithCode(apperror.KindValidation, "import.too_many_statuses", "El tablero supera el maximo de 100 listas abiertas")
)

const (
	defaultProjectName = "Tablero sin nombre"
	defaultStatusName  = "Lista sin nombre"
	commentAction      = "commentCard"
	completeState      = "complete"
)

// Parse reads a Trello board export in JSON. It fails for input over the file limit, for invalid JSON, for an
// object without lists or cards, for more than 100 open lists and for more than 20000 cards. Anything else that
// cannot be imported is skipped and reported in Workspace.Warnings.
func Parse(r io.Reader) (external.Workspace, error) {
	data, err := io.ReadAll(io.LimitReader(r, domain.MaxFileBytes+1))
	if err != nil {
		return external.Workspace{}, fmt.Errorf("trello: leer el export: %w", err)
	}
	if len(data) > domain.MaxFileBytes {
		return external.Workspace{}, domain.ErrFileTooLarge
	}
	var b board
	if err := json.Unmarshal(data, &b); err != nil || (b.Lists == nil && b.Cards == nil) {
		return external.Workspace{}, ErrInvalidExport
	}
	return convert(&b)
}

// report counts what was skipped or truncated. Its warnings are listed in a fixed order.
type report struct {
	archivedLists, archivedCards, noID, unnamedCards, unknownLists int
	duplicateLists, duplicateCards, unknownMembers, badDates       int
	titlesCut, descriptionsCut, labelsDropped, labelsCut           int
}

func (r report) warnings() []string {
	items := []struct {
		n    int
		text string
	}{
		{r.archivedLists, "listas archivadas omitidas"},
		{r.archivedCards, "tarjetas archivadas omitidas"},
		{r.noID, "tarjetas sin identificador omitidas"},
		{r.unnamedCards, "tarjetas sin nombre omitidas"},
		{r.unknownLists, "tarjetas en listas inexistentes omitidas"},
		{r.duplicateLists, "listas duplicadas omitidas"},
		{r.duplicateCards, "tarjetas duplicadas omitidas"},
		{r.unknownMembers, "referencias a miembros desconocidos omitidas"},
		{r.badDates, "fechas no validas omitidas"},
		{r.titlesCut, fmt.Sprintf("titulos truncados a %d caracteres", domain.MaxSummary)},
		{r.descriptionsCut, fmt.Sprintf("descripciones truncadas a %d caracteres", domain.MaxDescription)},
		{r.labelsDropped, fmt.Sprintf("etiquetas omitidas por el maximo de %d por tarjeta", domain.MaxListItems)},
		{r.labelsCut, fmt.Sprintf("etiquetas truncadas a %d caracteres", domain.MaxListItemLen)},
	}
	var out []string
	for _, it := range items {
		if it.n > 0 {
			out = append(out, fmt.Sprintf("%s: %d", it.text, it.n))
		}
	}
	return out
}

// converter holds the lookups built from the board while the workspace is assembled.
type converter struct {
	rep         report
	lists       map[string]list   // every list by id, archived ones included
	names       map[string]string // status name of each open list by id
	members     map[string]member
	boardLabels map[string]label
	referenced  map[string]bool // users that issues or comments point at
	userDone    map[string]bool
	extraSeen   map[string]bool
	extraUsers  []external.User // comment authors that are not board members
}

func newConverter(b *board) *converter {
	c := &converter{
		lists:       map[string]list{},
		names:       map[string]string{},
		members:     map[string]member{},
		boardLabels: map[string]label{},
		referenced:  map[string]bool{},
		userDone:    map[string]bool{},
		extraSeen:   map[string]bool{},
	}
	for _, m := range b.Members {
		if _, ok := c.members[m.ID]; ok || m.ID == "" {
			continue
		}
		c.members[m.ID] = m
	}
	for _, l := range b.Labels {
		if _, ok := c.boardLabels[l.ID]; ok || l.ID == "" {
			continue
		}
		c.boardLabels[l.ID] = l
	}
	return c
}

// convert builds the workspace from a decoded board. Only the list and card limits make it fail.
func convert(b *board) (external.Workspace, error) {
	c := newConverter(b)
	open := c.register(b.Lists)
	if len(open) > domain.MaxColumns {
		return external.Workspace{}, ErrTooManyStatuses
	}
	if len(b.Cards) > domain.MaxRows {
		return external.Workspace{}, domain.ErrTooManyRows
	}
	statuses := c.statuses(open)
	issues := c.issues(b.Cards, groupChecklists(b.Checklists))
	index := make(map[string]int, len(issues))
	for i, iss := range issues {
		index[iss.Ref] = i
	}
	c.attachComments(issues, index, b.Actions)
	attachFiles(issues, index, attachmentsOf(b))

	name := oneLine(b.Name)
	if name == "" {
		name = defaultProjectName
	}
	desc, cut := truncate(clean(b.Desc), domain.MaxDescription)
	if cut {
		c.rep.descriptionsCut++
	}
	return external.Workspace{
		Source: external.SourceTrello,
		Projects: []external.Project{{
			Name:        name,
			Description: desc,
			Statuses:    statuses,
			Issues:      issues,
		}},
		Users:    c.users(b.Members),
		Warnings: c.rep.warnings(),
	}, nil
}

// register keeps the first copy of each list and returns the open ones in position order.
func (c *converter) register(all []list) []list {
	var open []list
	for _, l := range all {
		if l.ID == "" {
			continue
		}
		if _, seen := c.lists[l.ID]; seen {
			c.rep.duplicateLists++
			continue
		}
		c.lists[l.ID] = l
		if l.Closed {
			c.rep.archivedLists++
			continue
		}
		open = append(open, l)
	}
	sort.SliceStable(open, func(i, j int) bool { return open[i].Pos < open[j].Pos })
	return open
}

// statuses turns the open lists into statuses and remembers their names.
func (c *converter) statuses(open []list) []external.Status {
	out := make([]external.Status, 0, len(open))
	for i, l := range open {
		name := oneLine(l.Name)
		if name == "" {
			name = defaultStatusName
		}
		c.names[l.ID] = name
		out = append(out, external.Status{Name: name, Category: categoryAt(i, len(open))})
	}
	return out
}

// categoryAt marks the first list as to do, the last as done and the others as in progress. Trello has no
// categories, so this is an assumption of the parser.
func categoryAt(i, n int) external.StatusCategory {
	switch i {
	case 0:
		return external.CategoryTodo
	case n - 1:
		return external.CategoryDone
	default:
		return external.CategoryInProgress
	}
}

func groupChecklists(all []checklist) map[string][]checklist {
	out := map[string][]checklist{}
	for _, cl := range all {
		out[cl.IDCard] = append(out[cl.IDCard], cl)
	}
	return out
}

// issues converts the cards in board order: list position first, then card position.
func (c *converter) issues(cards []card, checklists map[string][]checklist) []external.Issue {
	sorted := make([]card, len(cards))
	copy(sorted, cards)
	sort.SliceStable(sorted, func(i, j int) bool {
		li, lj := c.lists[sorted[i].IDList].Pos, c.lists[sorted[j].IDList].Pos
		if li != lj {
			return li < lj
		}
		return sorted[i].Pos < sorted[j].Pos
	})
	seen := map[string]bool{}
	var out []external.Issue
	for _, cd := range sorted {
		if iss, ok := c.issue(cd, seen, checklists[cd.ID]); ok {
			out = append(out, iss)
		}
	}
	return out
}

// issue converts one card. It returns false when the card is skipped, and counts the reason.
func (c *converter) issue(cd card, seen map[string]bool, checklists []checklist) (external.Issue, bool) {
	switch {
	case cd.ID == "":
		c.rep.noID++
		return external.Issue{}, false
	case seen[cd.ID]:
		c.rep.duplicateCards++
		return external.Issue{}, false
	}
	seen[cd.ID] = true

	l, known := c.lists[cd.IDList]
	switch {
	case cd.Closed || (known && l.Closed):
		c.rep.archivedCards++
		return external.Issue{}, false
	case !known:
		c.rep.unknownLists++
		return external.Issue{}, false
	}
	title := oneLine(cd.Name)
	if title == "" {
		c.rep.unnamedCards++
		return external.Issue{}, false
	}
	title, cut := truncate(title, domain.MaxSummary)
	if cut {
		c.rep.titlesCut++
	}
	return external.Issue{
		Ref:          cd.ID,
		Title:        title,
		Status:       c.names[cd.IDList],
		Description:  c.description(cd.Desc, checklists),
		AssigneeRefs: c.assignees(cd),
		Labels:       c.labels(cd),
		Created:      objectIDTime(cd.ID),
		Updated:      c.instant(cd.DateLastActivity),
		Due:          c.day(cd.Due),
		Start:        c.day(cd.Start),
	}, true
}

// description joins the card description and its checklists, separated by a blank line.
func (c *converter) description(desc string, checklists []checklist) string {
	var parts []string
	if d := clean(desc); d != "" {
		parts = append(parts, d)
	}
	for _, cl := range checklists {
		if block := checklistBlock(cl); block != "" {
			parts = append(parts, block)
		}
	}
	out, cut := truncate(strings.Join(parts, "\n\n"), domain.MaxDescription)
	if cut {
		c.rep.descriptionsCut++
	}
	return out
}

// checklistBlock renders a checklist as a bold heading and a Markdown task list, items in position order.
// A checklist without usable items renders as an empty string.
func checklistBlock(cl checklist) string {
	items := make([]checkItem, len(cl.CheckItems))
	copy(items, cl.CheckItems)
	sort.SliceStable(items, func(i, j int) bool { return items[i].Pos < items[j].Pos })
	var lines []string
	for _, it := range items {
		name := oneLine(it.Name)
		if name == "" {
			continue
		}
		box := " "
		if it.State == completeState {
			box = "x"
		}
		lines = append(lines, "- ["+box+"] "+name)
	}
	if len(lines) == 0 {
		return ""
	}
	head := oneLine(cl.Name)
	if head == "" {
		head = "Checklist"
	}
	return "**" + head + "**\n\n" + strings.Join(lines, "\n")
}

// labels returns the distinct label names of a card. Unnamed labels fall back to their colour, and labels beyond
// the per-card limit are dropped.
func (c *converter) labels(cd card) []string {
	var out []string
	seen := map[string]bool{}
	for _, id := range cd.IDLabels {
		name := c.labelName(cd, id)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		if len(out) == domain.MaxListItems {
			c.rep.labelsDropped++
			continue
		}
		name, cut := truncate(name, domain.MaxListItemLen)
		if cut {
			c.rep.labelsCut++
		}
		out = append(out, name)
	}
	return out
}

// labelName looks the label up on the board first, then in the labels embedded in the card.
func (c *converter) labelName(cd card, id string) string {
	lb, ok := c.boardLabels[id]
	if !ok {
		for _, e := range cd.Labels {
			if e.ID == id {
				lb, ok = e, true
				break
			}
		}
	}
	if !ok {
		return ""
	}
	if name := oneLine(lb.Name); name != "" {
		return name
	}
	return oneLine(lb.Color)
}

// assignees returns the distinct members of a card that the board lists. Unknown members are dropped and counted.
func (c *converter) assignees(cd card) []string {
	var refs []string
	seen := map[string]bool{}
	for _, id := range cd.IDMembers {
		if seen[id] {
			continue
		}
		seen[id] = true
		if _, ok := c.members[id]; !ok {
			c.rep.unknownMembers++
			continue
		}
		c.referenced[id] = true
		refs = append(refs, id)
	}
	return refs
}

// attachComments adds commentCard actions to their issues, oldest first. Blank comments are dropped.
func (c *converter) attachComments(issues []external.Issue, index map[string]int, actions []action) {
	for _, a := range actions {
		if a.Type != commentAction || a.Data.Card == nil {
			continue
		}
		i, ok := index[a.Data.Card.ID]
		body := clean(a.Data.Text)
		if !ok || body == "" {
			continue
		}
		issues[i].Comments = append(issues[i].Comments, external.Comment{
			AuthorRef: c.author(a.IDMemberCreator, a.MemberCreator),
			Body:      body,
			Created:   c.instant(a.Date),
		})
	}
	for i := range issues {
		cs := issues[i].Comments
		sort.SliceStable(cs, func(x, y int) bool { return before(cs[x].Created, cs[y].Created) })
	}
}

// author returns the reference of a comment author and records the author as a user.
func (c *converter) author(id string, creator *member) string {
	if id == "" {
		return ""
	}
	c.referenced[id] = true
	if _, ok := c.members[id]; ok || c.extraSeen[id] {
		return id
	}
	c.extraSeen[id] = true
	m := member{ID: id}
	if creator != nil {
		m = *creator
		m.ID = id
	}
	c.extraUsers = append(c.extraUsers, userOf(m))
	return id
}

// attachmentsOf gathers the attachments of every card: the board-level array first, then the per-card arrays.
// Each entry carries the id of its card in IDCard.
func attachmentsOf(b *board) []attachment {
	out := append([]attachment(nil), b.Attachments...)
	for _, cd := range b.Cards {
		for _, at := range cd.Attachments {
			at.IDCard = cd.ID
			out = append(out, at)
		}
	}
	return out
}

// attachFiles lists the attachments of the issues. The same attachment can appear at board level and inside its
// card, so entries are deduplicated by card and attachment id, or by card, name and URL when there is no id.
// Files are never downloaded.
func attachFiles(issues []external.Issue, index map[string]int, files []attachment) {
	type key struct{ card, id, name, url string }
	seen := map[key]bool{}
	for _, at := range files {
		i, ok := index[at.IDCard]
		name, url := oneLine(at.Name), clean(at.URL)
		if !ok || (name == "" && url == "") {
			continue
		}
		k := key{card: at.IDCard, id: at.ID}
		if at.ID == "" {
			k = key{card: at.IDCard, name: name, url: url}
		}
		if seen[k] {
			continue
		}
		seen[k] = true
		issues[i].Attachments = append(issues[i].Attachments, external.Attachment{Name: name, URL: url})
	}
}

// users lists the members that issues or comments point at, in board order, then the other comment authors.
func (c *converter) users(members []member) []external.User {
	var out []external.User
	for _, m := range members {
		if m.ID == "" || !c.referenced[m.ID] || c.userDone[m.ID] {
			continue
		}
		c.userDone[m.ID] = true
		out = append(out, userOf(m))
	}
	return append(out, c.extraUsers...)
}

// instant parses an ISO 8601 timestamp. Empty input gives nil; unreadable input is counted.
func (c *converter) instant(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		c.rep.badDates++
		return nil
	}
	t = t.UTC()
	return &t
}

// day returns the UTC calendar day of a timestamp at 00:00 UTC, as the external model requires.
func (c *converter) day(s string) *time.Time {
	t := c.instant(s)
	if t == nil {
		return nil
	}
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return &d
}

// objectIDTime reads the creation time that Trello encodes in the first eight hex digits of its 24-digit ids.
func objectIDTime(id string) *time.Time {
	if len(id) != 24 {
		return nil
	}
	sec, err := strconv.ParseInt(id[:8], 16, 64)
	if err != nil {
		return nil
	}
	t := time.Unix(sec, 0).UTC()
	return &t
}

// before orders optional times, with nil first.
func before(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b != nil
	}
	return a.Before(*b)
}

func userOf(m member) external.User {
	name := oneLine(m.FullName)
	if name == "" {
		name = oneLine(m.Username)
	}
	if name == "" {
		name = m.ID
	}
	return external.User{Ref: m.ID, Name: name}
}

// truncate cuts s to at most limit runes and reports whether it did.
func truncate(s string, limit int) (string, bool) {
	if utf8.RuneCountInString(s) <= limit {
		return s, false
	}
	return string([]rune(s)[:limit]), true
}

// clean removes control characters and surrounding spaces. Line breaks are kept.
func clean(s string) string {
	return strings.TrimSpace(domain.Sanitize(s))
}

// oneLine is clean with every run of whitespace collapsed to one space, for names and titles.
func oneLine(s string) string {
	return strings.Join(strings.Fields(clean(s)), " ")
}
