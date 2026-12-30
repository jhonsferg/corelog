// Package orgscope narrows the list and aggregate queries of a request to the organization the client is
// working in. The client names it in the X-Organization-ID header. The scope only ever removes rows: the
// visibility rules of the caller still apply on top of it.
package orgscope

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// Header is the request header that carries the active organization.
const Header = "X-Organization-ID"

type ctxKey struct{}

// With returns a context scoped to the organization.
func With(ctx context.Context, organizationID uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxKey{}, organizationID)
}

// From returns the organization of the context, if it has one.
func From(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	return id, ok
}

// Middleware puts the organization of the header in the request context. A missing or malformed header
// leaves the request unscoped, as for the clients that do not send it.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, err := uuid.Parse(r.Header.Get(Header)); err == nil {
			r = r.WithContext(With(r.Context(), id))
		}
		next.ServeHTTP(w, r)
	})
}

// And returns " AND column = '<organization>'" for a scoped context and "" otherwise. The value is a parsed
// UUID, so it is safe to inline and does not disturb the numbering of the query arguments. column must be a
// constant of the calling query.
func And(ctx context.Context, column string) string {
	id, ok := From(ctx)
	if !ok {
		return ""
	}
	return " AND " + column + " = '" + id.String() + "'"
}
