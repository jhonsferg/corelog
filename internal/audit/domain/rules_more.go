package domain

// fixed builds a rule whose summary is the actor followed by a fixed Spanish phrase.
func fixed(entityType, phrase string) Rule {
	return Rule{EntityType: entityType, Summary: func(a string, _ map[string]any) string { return a + " " + phrase }}
}

// keyed builds a rule whose summary names the issue key when the payload has one.
func keyed(entityType, phrase string) Rule {
	return Rule{EntityType: entityType, Summary: func(a string, p map[string]any) string {
		if k := str(p, "key"); k != "" {
			return a + " " + phrase + " " + k
		}
		return a + " " + phrase
	}}
}

func init() {
	more := map[string]Rule{
		"project.restored":                {EntityType: "project", Summary: func(a string, p map[string]any) string { return a + " restored the project" + named(p, "name") }},
		"invitation.resent":               fixed("invitation", "resent an invitation to the organization"),
		"invitation.revoked":              fixed("invitation", "revoked an invitation to the organization"),
		"issue.created":                   keyed("issue", "created the issue"),
		"issue.updated":                   keyed("issue", "updated the issue"),
		"issue.deleted":                   keyed("issue", "deleted the issue"),
		"issue.restored":                  keyed("issue", "restored the issue"),
		"issue.transitioned":              keyed("issue", "changed the status of the issue"),
		"issue.link_added":                keyed("issue", "added a link to the issue"),
		"issue.link_removed":              keyed("issue", "removed a link from the issue"),
		"issue.worklogged":                keyed("issue", "logged time on the issue"),
		"comment.created":                 fixed("comment", "commented on an issue"),
		"version.released":                {EntityType: "version", Summary: func(a string, p map[string]any) string { return a + " released the version" + named(p, "name") }},
		"sprint.started":                  fixed("sprint", "started a sprint"),
		"sprint.completed":                fixed("sprint", "completed a sprint"),
		"user.two_factor_enabled":         fixed("user", "enabled two-step authentication"),
		"user.two_factor_disabled":        fixed("user", "disabled two-step authentication"),
		"user.recovery_code_used":         fixed("user", "used a recovery code"),
		"user.recovery_codes_regenerated": fixed("user", "regenerated their recovery codes"),
		"legal.consent_recorded":          fixed("user_consent", "accepted legal documents"),
		"legal.consent_revoked":           fixed("user_consent", "revoked a consent"),
		"legal.document_published":        {EntityType: "legal_document", Summary: func(a string, p map[string]any) string { return a + " published a legal document" + named(p, "slug") }},
		"auth.password_reset_requested":   fixed("user", "requested a password reset"),
		"auth.password_reset":             fixed("user", "reset their password"),
		"auth.password_changed":           fixed("user", "changed their password"),
		"auth.email_verified":             fixed("user", "verified their email address"),
		"auth.account_locked":             fixed("user", "was temporarily locked after failed attempts"),
		"auth.token_revoked":              fixed("api_token", "revoked an access token"),
		"webhook.created":                 {EntityType: "webhook", Summary: func(a string, p map[string]any) string { return a + " created a webhook" + named(p, "name") }},
		"webhook.updated":                 {EntityType: "webhook", Summary: func(a string, p map[string]any) string { return a + " updated a webhook" + named(p, "name") }},
		"webhook.deleted":                 {EntityType: "webhook", Summary: func(a string, p map[string]any) string { return a + " deleted a webhook" + named(p, "name") }},
		"automation.rule_created": {EntityType: "automation_rule", Summary: func(a string, p map[string]any) string {
			return a + " created an automation rule" + named(p, "name")
		}},
		"automation.rule_updated": {EntityType: "automation_rule", Summary: func(a string, p map[string]any) string {
			return a + " updated an automation rule" + named(p, "name")
		}},
		"automation.rule_deleted": {EntityType: "automation_rule", Summary: func(a string, p map[string]any) string {
			return a + " deleted an automation rule" + named(p, "name")
		}},
		"import.completed": fixed("import_job", "imported issues from CSV"),
	}
	for k, v := range more {
		if _, exists := DefaultRules[k]; !exists {
			DefaultRules[k] = v
		}
	}
}
