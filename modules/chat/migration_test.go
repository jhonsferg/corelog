package chat_test

import (
	"os"
	"testing"

	"github.com/jhonsferg/corelog/platform/database/testdb"
)

// The chat migration is idempotent: the up file applies again without error, the down file removes every chat table,
// and the up file restores them. testdb has already applied the whole migrations directory once.
const (
	chatUp   = "../../migrations/postgres/000066_chat.up.sql"
	chatDown = "../../migrations/postgres/000066_chat.down.sql"
)

func TestChatMigrationRoundTrip(t *testing.T) {
	db := testdb.New(t)

	countChatTables := func() int {
		t.Helper()
		var n int
		if err := db.Get(&n, `SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name LIKE 'chat!_%' ESCAPE '!'`); err != nil {
			t.Fatal(err)
		}
		return n
	}
	run := func(path string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}

	const tables = 5
	if n := countChatTables(); n != tables {
		t.Fatalf("chat tables after migrate = %d, want %d", n, tables)
	}
	run(chatUp)
	if n := countChatTables(); n != tables {
		t.Fatalf("chat tables after re-applying up = %d, want %d", n, tables)
	}
	run(chatDown)
	if n := countChatTables(); n != 0 {
		t.Fatalf("chat tables after down = %d, want 0", n)
	}
	run(chatUp)
	if n := countChatTables(); n != tables {
		t.Fatalf("chat tables after up again = %d, want %d", n, tables)
	}
}
