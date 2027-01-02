// Package schema holds the entities, one file per table. SQL migrations remain the source of the database
// schema; these definitions only describe it to the client.
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/persistence/column"
)

// APIToken is a row of api_tokens.
type APIToken struct{ ent.Schema }

// Annotations names the table.
func (APIToken) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "api_tokens"}}
}

// Fields of the token.
func (APIToken) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New),
		field.UUID("user_id", uuid.UUID{}),
		field.String("name"),
		field.String("token_hash").Sensitive(),
		field.String("prefix"),
		field.Other("scopes", column.TextArray{}).SchemaType(map[string]string{dialect.Postgres: "text[]"}),
		field.Time("expires_at").Optional().Nillable(),
		field.Time("last_used_at").Optional().Nillable(),
		field.Time("revoked_at").Optional().Nillable(),
		field.Time("created_at"),
		field.Time("deleted_at").Optional().Nillable(),
	}
}
