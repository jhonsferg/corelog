package domain

import "strings"

// TemplateLabel returns the Spanish name and description shown for a template. Unknown templates return
// empty strings; callers check the template with TemplateWorkflow first.
func TemplateLabel(template string) (name, description string) {
	switch strings.ToLower(strings.TrimSpace(template)) {
	case TemplateScrum:
		return "Scrum", "Workflow with review before closing the work, meant for teams that plan in sprints."
	case TemplateKanban:
		return "Kanban", "Continuous workflow with review, without separate closing phases, meant for flow-based teams."
	case TemplateTaskTracking:
		return "Task tracking", "Simple three-status workflow to track pending, in progress and done tasks."
	case TemplateBugTracking:
		return "Bug tracking", "Workflow for quality issues: confirmation, resolution and closing."
	}
	return "", ""
}
