//! Audit-log stub.
//!
//! Phase 1 writes one JSON line per dispatched command to stderr. Phase 4 will
//! append the same line to `/var/log/sparq/helper-audit.log`; keeping the
//! shape stable here means the later change is additive.

use serde::Serialize;
use std::time::{SystemTime, UNIX_EPOCH};

#[derive(Serialize)]
struct AuditRecord<'a> {
    ts_unix_ms: u128,
    cmd: &'a str,
    id: u64,
    ok: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    error: Option<&'a str>,
}

/// Emit a single audit line for the given dispatch outcome.
///
/// Intentionally infallible: an audit-log failure must never crash the socket
/// handler. Serialisation of a fixed struct of primitives cannot fail in
/// practice, but we fall back to a hand-rolled line rather than `unwrap`.
pub fn log(cmd_name: &str, id: u64, ok: bool, error: Option<&str>) {
    let ts_unix_ms = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_millis())
        .unwrap_or(0);
    let rec = AuditRecord { ts_unix_ms, cmd: cmd_name, id, ok, error };
    match serde_json::to_string(&rec) {
        Ok(line) => eprintln!("{line}"),
        Err(_) => eprintln!(
            r#"{{"ts_unix_ms":{ts_unix_ms},"cmd":"{cmd_name}","id":{id},"ok":{ok},"error":"audit_serialize_failed"}}"#
        ),
    }
}
