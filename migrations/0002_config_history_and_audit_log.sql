-- Phase 4 adds the config-write audit trail and the general web-side audit log.
-- See Plans/data-model.md (config_history, audit_log sections) for column
-- rationale. The migration runner wraps this file in BEGIN IMMEDIATE/COMMIT,
-- so the whole batch either applies or rolls back. "user" is quoted because
-- it is a reserved word in some SQLite grammar contexts.

CREATE TABLE config_history (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    applied_at  INTEGER NOT NULL,
    daemon      TEXT    NOT NULL,
    path        TEXT    NOT NULL,
    before_sha  BLOB    NOT NULL,
    after_sha   BLOB    NOT NULL,
    diff        TEXT    NOT NULL,
    "user"      TEXT    NOT NULL,
    request_id  TEXT    NOT NULL,
    restart_ok  INTEGER NOT NULL
);

CREATE INDEX config_history_applied_idx ON config_history (applied_at DESC);
CREATE INDEX config_history_daemon_idx  ON config_history (daemon, applied_at DESC);

CREATE TABLE audit_log (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    ts          INTEGER NOT NULL,
    request_id  TEXT    NOT NULL,
    "user"      TEXT    NOT NULL,
    component   TEXT    NOT NULL,
    action      TEXT    NOT NULL,
    args_json   TEXT    NOT NULL,
    ok          INTEGER NOT NULL,
    error_code  TEXT,
    duration_ms INTEGER NOT NULL
);

CREATE INDEX audit_log_ts_idx     ON audit_log (ts DESC);
CREATE INDEX audit_log_action_idx ON audit_log (action, ts DESC);
