package db

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"
)

// migration is a single parsed *.sql file. Name is stored in the history row
// for operational visibility ("which migration ran when?").
type migration struct {
	Version int
	Name    string
	SQL     string
}

// Migrate applies every migration whose version is greater than the max
// applied version recorded in schema_migrations. Each file runs inside
// BEGIN IMMEDIATE / COMMIT; any SQL error aborts the batch and leaves the
// database at the most recent successfully committed version.
//
// `fsys` is typically the package-level MigrationsFS embed at the module
// root, and `root` is "migrations". Tests can pass an fstest.MapFS to drive
// synthetic version sequences.
func Migrate(ctx context.Context, d *DB, fsys fs.FS, root string) error {
	if d == nil || d.Writer == nil {
		return errors.New("db: Migrate called with nil writer")
	}

	// Bootstrap: without schema_migrations existing, 0001 creates it itself,
	// but on a re-run we still need to be able to SELECT before deciding
	// whether to apply. We probe first; if missing, current is -1 so every
	// migration runs (including the one that creates the table).
	current, err := currentVersion(ctx, d)
	if err != nil {
		return err
	}

	ms, err := loadMigrations(fsys, root)
	if err != nil {
		return err
	}

	applied := make([]int, 0, len(ms))
	for _, m := range ms {
		if m.Version <= current {
			continue
		}
		if err := applyOne(ctx, d, m); err != nil {
			return fmt.Errorf("migration %04d_%s: %w", m.Version, m.Name, err)
		}
		applied = append(applied, m.Version)
	}

	if len(applied) == 0 {
		d.Logger().Info("db migrations up-to-date",
			slog.Int("current_version", current),
		)
		return nil
	}

	d.Logger().Info("db migrations applied",
		slog.Any("versions", applied),
	)
	return nil
}

func applyOne(ctx context.Context, d *DB, m migration) error {
	tx, err := d.Writer.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
		return fmt.Errorf("exec: %w", err)
	}

	// The first migration creates schema_migrations itself, so only *after*
	// 0001 has run can we INSERT. For every migration we attempt the insert;
	// if the table was just created it will succeed, and for later versions
	// it is the normal book-keeping step.
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)`,
		m.Version, m.Name, time.Now().UTC().Unix(),
	); err != nil {
		return fmt.Errorf("record version: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func currentVersion(ctx context.Context, d *DB) (int, error) {
	row := d.Writer.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(version), -1) FROM schema_migrations`,
	)
	var v int
	if err := row.Scan(&v); err != nil {
		// Table doesn't exist yet -> treat as pre-migration state.
		if strings.Contains(err.Error(), "no such table") {
			return -1, nil
		}
		return 0, fmt.Errorf("read schema_migrations: %w", err)
	}
	return v, nil
}

func loadMigrations(fsys fs.FS, root string) ([]migration, error) {
	entries, err := fs.ReadDir(fsys, root)
	if err != nil {
		return nil, fmt.Errorf("read migrations dir: %w", err)
	}

	out := make([]migration, 0, len(entries))
	seen := make(map[int]string)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		v, nm, err := parseFilename(name)
		if err != nil {
			return nil, err
		}
		if prev, dup := seen[v]; dup {
			return nil, fmt.Errorf("duplicate migration version %d (%s and %s)", v, prev, name)
		}
		seen[v] = name

		data, err := fs.ReadFile(fsys, root+"/"+name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		out = append(out, migration{Version: v, Name: nm, SQL: string(data)})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

// parseFilename expects NNNN_description.sql. NNNN can be any width as long
// as it parses as an integer; four digits is the convention but we do not
// enforce it, so 00042_whatever.sql works fine.
func parseFilename(name string) (int, string, error) {
	base := strings.TrimSuffix(name, ".sql")
	idx := strings.IndexByte(base, '_')
	if idx <= 0 {
		return 0, "", fmt.Errorf("migration %q: expected NNNN_name.sql", name)
	}
	v, err := strconv.Atoi(base[:idx])
	if err != nil {
		return 0, "", fmt.Errorf("migration %q: bad version prefix: %w", name, err)
	}
	return v, base[idx+1:], nil
}
