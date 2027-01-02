// Package apitoken holds the entities of the API token tables.
package apitoken

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// Token is a row of api_tokens.
type Token struct {
	bun.BaseModel `bun:"table:api_tokens,alias:t"`

	ID         uuid.UUID  `bun:"id,pk,type:uuid,default:gen_random_uuid()"`
	UserID     uuid.UUID  `bun:"user_id,type:uuid,notnull"`
	Name       string     `bun:"name,notnull"`
	TokenHash  string     `bun:"token_hash,notnull"`
	Prefix     string     `bun:"prefix,notnull"`
	Scopes     []string   `bun:"scopes,array,notnull"`
	ExpiresAt  *time.Time `bun:"expires_at"`
	LastUsedAt *time.Time `bun:"last_used_at"`
	RevokedAt  *time.Time `bun:"revoked_at"`
	CreatedAt  time.Time  `bun:"created_at,notnull,default:now()"`
	DeletedAt  *time.Time `bun:"deleted_at"`
}
