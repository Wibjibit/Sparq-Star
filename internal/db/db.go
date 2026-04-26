// Package db owns the SQLite connection for sparq-web.
//
// A single *sql.DB pair is used: the writer (MaxOpenConns=1) serialises all
// mutations behind SQLite's single-writer discipline; the reader (?mode=ro,
// MaxOpenConns=4) lets dashboard queries run concurrently against WAL
// snapshots without blocking the writer. Pragmas are applied via the
// modernc.org/sqlite driver's `_pragma=` URI params so they survive pool
// churn — a pragma issued with Exec would only bind to whichever pooled
// connection serviced that call.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const driverName = "sqlite"

// pragmas are applied on every connection opened by the driver. Order is
// preserved in the generated URI; callers debugging pool behaviour can log
// the exact DSN and reproduce it by hand with the sqlite3 CLI.
var pragmas = []string{
	"journal_mode(WAL)",
	"synchronous(NORMAL)",
	"foreign_keys(ON)",
	"busy_timeout(5000)",
	"cache_size(-8000)",
	"temp_store(MEMORY)",
	"auto_vacuum(INCREMENTAL)",
	"page_size(4096)",
}

// DB bundles the writer and reader handles plus the slog instance used for
// open/migration logging. Callers operate on Writer for mutating queries and
// Reader for read-only queries; repo code receives these through a narrow
// interface rather than *DB itself, so tests can swap in a single in-memory
// handle.
type DB struct {
	Writer *sql.DB
	Reader *sql.DB
	log    *slog.Logger
	path   string
}

// Open builds the writer/reader pair against `path`. Pass ":memory:" to get a
// shared in-memory database useful for tests — modernc.org/sqlite treats the
// empty path and ":memory:" as distinct namespaces, so repeated Open calls do
// not collide.
func Open(path string, log *slog.Logger) (*DB, error) {
	if log == nil {
		log = slog.Default()
	}

	writerDSN, err := buildDSN(path, false)
	if err != nil {
		return nil, err
	}

	writer, err := sql.Open(driverName, writerDSN)
	if err != nil {
		return nil, fmt.Errorf("db open writer: %w", err)
	}
	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)
	writer.SetConnMaxLifetime(0)

	if err := writer.PingContext(context.Background()); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("db ping writer: %w", err)
	}

	// An in-memory database has no usable read-only handle because each open
	// sees a fresh empty DB. Reuse the writer so tests still function.
	var reader *sql.DB
	if isMemory(path) {
		reader = writer
	} else {
		readerDSN, err := buildDSN(path, true)
		if err != nil {
			_ = writer.Close()
			return nil, err
		}
		reader, err = sql.Open(driverName, readerDSN)
		if err != nil {
			_ = writer.Close()
			return nil, fmt.Errorf("db open reader: %w", err)
		}
		reader.SetMaxOpenConns(4)
		reader.SetMaxIdleConns(2)
		reader.SetConnMaxLifetime(0)

		if err := reader.PingContext(context.Background()); err != nil {
			_ = writer.Close()
			_ = reader.Close()
			return nil, fmt.Errorf("db ping reader: %w", err)
		}
	}

	log.Info("db opened",
		slog.String("path", path),
		slog.Any("pragmas", pragmas),
	)

	return &DB{
		Writer: writer,
		Reader: reader,
		log:    log,
		path:   path,
	}, nil
}

// Close shuts down both pool handles. Errors from the reader are only
// surfaced if the writer closed cleanly — a failed writer close is usually
// the interesting signal.
func (d *DB) Close() error {
	if d == nil {
		return nil
	}
	var werr, rerr error
	if d.Writer != nil {
		werr = d.Writer.Close()
	}
	if d.Reader != nil && d.Reader != d.Writer {
		rerr = d.Reader.Close()
	}
	if werr != nil {
		return werr
	}
	return rerr
}

// Logger exposes the slog instance the DB was opened with so the migration
// runner can log through the same handle without storing its own copy.
func (d *DB) Logger() *slog.Logger { return d.log }

// Path returns the path the DB was opened with — handy for diagnostic logs.
func (d *DB) Path() string { return d.path }

// NowUnixMs returns the current UTC time as unix milliseconds, the repo layer
// convention for all timestamp columns in the calls/heard tables.
func NowUnixMs() int64 {
	return time.Now().UTC().UnixMilli()
}

// ToUnixMs converts a time.Time to unix milliseconds UTC.
func ToUnixMs(t time.Time) int64 { return t.UTC().UnixMilli() }

// FromUnixMs converts unix milliseconds back to a UTC time.Time.
func FromUnixMs(ms int64) time.Time { return time.UnixMilli(ms).UTC() }

func buildDSN(path string, readOnly bool) (string, error) {
	if path == "" {
		return "", errors.New("db: empty path")
	}

	q := url.Values{}
	for _, p := range pragmas {
		q.Add("_pragma", p)
	}
	q.Set("_txlock", "immediate")
	if readOnly {
		q.Set("mode", "ro")
	}

	// modernc.org/sqlite accepts either a bare path or a file: URI. The bare
	// form is friendlier for Windows test paths (drive letters otherwise
	// confuse net/url) so we keep that and append the query string manually.
	return path + "?" + q.Encode(), nil
}

func isMemory(path string) bool {
	return path == ":memory:" || strings.HasPrefix(path, "file::memory:")
}
