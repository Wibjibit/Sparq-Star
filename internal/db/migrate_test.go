package db

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// moduleRoot points at the module root (two levels up from internal/db).
func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("abs module root: %v", err)
	}
	return root
}

func TestMigrateAppliesAllAndIsIdempotent(t *testing.T) {
	t.Parallel()

	d, err := Open(":memory:", quietLogger())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	ctx := context.Background()
	fsys := os.DirFS(moduleRoot(t))

	if err := Migrate(ctx, d, fsys, "migrations"); err != nil {
		t.Fatalf("first migrate: %v", err)
	}

	// Re-running must be a no-op.
	if err := Migrate(ctx, d, fsys, "migrations"); err != nil {
		t.Fatalf("second migrate: %v", err)
	}

	var count int
	if err := d.Writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if count < 1 {
		t.Errorf("schema_migrations rows = %d, want >= 1", count)
	}

	for _, name := range []string{"calls", "heard", "schema_migrations", "config_history", "audit_log"} {
		var got string
		err := d.Writer.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, name,
		).Scan(&got)
		if err != nil {
			t.Errorf("table %s missing: %v", name, err)
		}
	}

	for _, idx := range []string{
		"calls_started_at_idx",
		"calls_mode_started_idx",
		"calls_src_started_idx",
		"heard_last_heard_idx",
	} {
		var got string
		err := d.Writer.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type='index' AND name=?`, idx,
		).Scan(&got)
		if err != nil {
			t.Errorf("index %s missing: %v", idx, err)
		}
	}
}

func TestMigrateHaltsOnSQLError(t *testing.T) {
	t.Parallel()

	d, err := Open(":memory:", quietLogger())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	bad := fstest.MapFS{
		"migrations/0001_init.sql": {Data: []byte(
			`CREATE TABLE schema_migrations (
                version INTEGER PRIMARY KEY,
                name TEXT NOT NULL,
                applied_at INTEGER NOT NULL);`,
		)},
		"migrations/0002_bogus.sql":      {Data: []byte("NOT VALID SQL;")},
		"migrations/0003_never_runs.sql": {Data: []byte("CREATE TABLE u (id INTEGER);")},
	}

	err = Migrate(context.Background(), d, bad, "migrations")
	if err == nil {
		t.Fatal("expected migrate error, got nil")
	}

	var v int
	if err := d.Writer.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&v); err != nil {
		t.Fatalf("read version: %v", err)
	}
	if v != 1 {
		t.Errorf("version after partial migrate = %d, want 1", v)
	}

	var n int
	if err := d.Writer.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='u'`,
	).Scan(&n); err != nil {
		t.Fatalf("check u: %v", err)
	}
	if n != 0 {
		t.Error("migration after failure was applied")
	}
}

func TestParseFilename(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in      string
		wantV   int
		wantN   string
		wantErr bool
	}{
		{"0001_init.sql", 1, "init", false},
		{"0042_add_thing.sql", 42, "add_thing", false},
		{"bogus.sql", 0, "", true},
		{"_leading.sql", 0, "", true},
	}
	for _, c := range cases {
		v, n, err := parseFilename(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("%s: expected err", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.in, err)
			continue
		}
		if v != c.wantV || n != c.wantN {
			t.Errorf("%s: got (%d,%s) want (%d,%s)", c.in, v, n, c.wantV, c.wantN)
		}
	}
}
