// Package persistence is the shared data model of the PostgreSQL adapters: the Bun entities of the tables
// and the check that keeps them in step with the migrated schema. Only adapter/out/postgres packages import it;
// domain and application code stay free of the ORM, and the SQL migrations remain the source of the schema.
package persistence
