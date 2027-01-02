// Package entity lists every Bun entity so the schema check can cover all of them. Each area of the
// database has its own package below this one.
package entity

import "github.com/jhonsferg/corelog/platform/persistence/entity/apitoken"

// All returns one pointer per entity. A new entity must be added here.
func All() []any {
	return []any{
		(*apitoken.Token)(nil),
	}
}
