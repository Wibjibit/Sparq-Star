-- Phase 3 initial schema.
--
-- The migration runner wraps this file in BEGIN IMMEDIATE / COMMIT, so we do
-- not use `IF NOT EXISTS`: any re-apply is prevented by the applied-version
-- check against schema_migrations, not by idempotent DDL. This keeps the
-- author-time intent loud and fails fast if two migrations ever collide on a
-- table name.

CREATE TABLE schema_migrations (
    version     INTEGER PRIMARY KEY,
    name        TEXT    NOT NULL,
    applied_at  INTEGER NOT NULL
);

CREATE TABLE calls (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    mode         TEXT    NOT NULL,
    slot         INTEGER,
    src_callsign TEXT    NOT NULL,
    src_id       INTEGER,
    dst_target   TEXT,
    source       TEXT    NOT NULL,
    rssi_dbm     INTEGER,
    ber_pct      REAL,
    loss_pct     REAL,
    started_at   INTEGER NOT NULL,
    ended_at     INTEGER,
    duration_ms  INTEGER,
    alias        TEXT
);

CREATE INDEX calls_started_at_idx   ON calls (started_at DESC);
CREATE INDEX calls_mode_started_idx ON calls (mode, started_at DESC);
CREATE INDEX calls_src_started_idx  ON calls (src_callsign, started_at DESC);

CREATE TABLE heard (
    callsign       TEXT NOT NULL,
    mode           TEXT NOT NULL,
    last_heard_at  INTEGER NOT NULL,
    last_call_id   INTEGER REFERENCES calls(id) ON DELETE SET NULL,
    count          INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (callsign, mode)
) WITHOUT ROWID;

CREATE INDEX heard_last_heard_idx ON heard (last_heard_at DESC);
