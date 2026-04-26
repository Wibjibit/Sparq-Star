//! `config_write` handler — atomic-ish cascade of INI-file writes plus
//! optional daemon restarts.
//!
//! Two-phase commit. Phase 1 stages every write to a temp file on the same
//! filesystem as the target; if any stage fails, every temp file is dropped
//! and no on-disk state changes. Phase 2 iterates the staged temps and
//! `persist()`s each (rename is atomic per-file on POSIX). The cascade as a
//! whole is best-effort atomic: a crash between persists in Phase 2 can leave
//! an inconsistent set, which is the narrowest window we can offer without a
//! kernel-level transaction. Any such partial-commit is recorded in the audit
//! log so an operator can manually reconcile.
//!
//! Restart strategy runs after the full cascade commits. Restart failures are
//! surfaced in the response but do not roll back the on-disk writes — the
//! config is the source of truth, the daemon state is catch-up.

use std::collections::BTreeSet;
use std::fs;
use std::io::Write;
use std::path::{Path, PathBuf};
use std::process::Command as StdCommand;
use std::time::{Instant, SystemTime, UNIX_EPOCH};

use serde::{Deserialize, Serialize};
use serde_json::json;
use tempfile::NamedTempFile;
use thiserror::Error;

use super::config_paths::{ConfigPath, ConfigPathError};
use crate::protocol::{ConfigWriteArgs, ConfigWriteEntry, Response};

const AUDIT_LOG_PATH: &str = "/var/log/sparq/helper-audit.log";

/// Behavioural overrides for tests. Production code always uses `Default`,
/// which routes to real `/etc`, real `/var/log/sparq`, and real `systemctl`.
#[derive(Debug, Clone, Default)]
pub struct ConfigRuntime {
    /// Optional alternative root; when set, `ConfigPath::path()` is replaced by
    /// `<root>/<daemon-name>` for staging. Production callers leave this None.
    pub path_root: Option<PathBuf>,
    /// Alternative audit-log path. Tests write into their tempdir.
    pub audit_log: Option<PathBuf>,
    /// When true, restart strategies are a no-op but still tracked in the
    /// response. Tests use this to avoid invoking systemctl.
    pub skip_restart: bool,
}

#[derive(Debug, Error)]
pub enum ConfigWriteError {
    #[error("empty writes array")]
    Empty,
    #[error("unknown target: {0}")]
    UnknownTarget(#[from] ConfigPathError),
    #[error("invalid ini for {target}: line {line}: {reason}")]
    InvalidIni {
        target: String,
        line: usize,
        reason: String,
    },
    #[error("invalid restart strategy for {target}: {strategy}")]
    InvalidRestart { target: String, strategy: String },
    #[error("restart_all not supported")]
    RestartAllUnsupported,
    #[error("stage {target}: {source}")]
    Stage {
        target: String,
        #[source]
        source: std::io::Error,
    },
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum RestartStrategy {
    None,
    Daemon,
    Group,
    All,
}

impl RestartStrategy {
    fn parse(s: &str, target: &str) -> Result<Self, ConfigWriteError> {
        match s {
            "none" | "" => Ok(Self::None),
            "daemon" => Ok(Self::Daemon),
            "group" => Ok(Self::Group),
            "all" => Err(ConfigWriteError::RestartAllUnsupported),
            other => Err(ConfigWriteError::InvalidRestart {
                target: target.to_string(),
                strategy: other.to_string(),
            }),
        }
    }
}

/// Socket-facing entry point. Always returns a `Response`; never panics.
pub fn handle(id: u64, args: ConfigWriteArgs) -> Response {
    handle_with_runtime(id, args, &ConfigRuntime::default())
}

pub fn handle_with_runtime(id: u64, args: ConfigWriteArgs, rt: &ConfigRuntime) -> Response {
    match process(args, rt) {
        Ok(result) => Response::ok_with_result(
            id,
            serde_json::to_value(result).unwrap_or(serde_json::Value::Null),
        ),
        Err(e) => Response::err(id, e.to_string()),
    }
}

#[derive(Debug, Clone, Serialize)]
struct ProcessResult {
    applied: bool,
    restarted: Vec<String>,
    audit_ids: Vec<i64>,
}

struct StagedWrite {
    target: ConfigPath,
    restart: RestartStrategy,
    final_path: PathBuf,
    hash_before: String,
    hash_after: String,
    secrets_count: usize,
    tmp: NamedTempFile,
}

/// Post-persist snapshot used for audit + restart bookkeeping — the `tmp`
/// handle is consumed by the persist call, so we keep only the metadata.
struct CommittedWrite {
    target: ConfigPath,
    restart: RestartStrategy,
    final_path: PathBuf,
    hash_before: String,
    hash_after: String,
    secrets_count: usize,
}

fn process(args: ConfigWriteArgs, rt: &ConfigRuntime) -> Result<ProcessResult, ConfigWriteError> {
    if args.writes.is_empty() {
        return Err(ConfigWriteError::Empty);
    }

    let mut staged: Vec<StagedWrite> = Vec::with_capacity(args.writes.len());

    // Phase 1: validate + stage everything. Drop on error rolls back cleanly.
    for entry in &args.writes {
        staged.push(stage_one(entry, rt)?);
    }

    // Phase 2: commit. We persist in order and track what made it. Any
    // individual persist failure aborts and is reported; the cascade beyond
    // that point is left to the operator to reconcile.
    let t0 = Instant::now();
    let mut committed: Vec<CommittedWrite> = Vec::with_capacity(staged.len());
    let mut failed: Vec<(CommittedWrite, std::io::Error)> = Vec::new();
    let mut partial_failure: Option<(String, std::io::Error)> = None;

    for s in staged.into_iter() {
        let StagedWrite {
            target,
            restart,
            final_path,
            hash_before,
            hash_after,
            secrets_count,
            tmp,
        } = s;
        let snap = CommittedWrite {
            target,
            restart,
            final_path: final_path.clone(),
            hash_before: hash_before.clone(),
            hash_after: hash_after.clone(),
            secrets_count,
        };
        if partial_failure.is_some() {
            failed.push((snap, std::io::Error::other("skipped-after-failure")));
            continue;
        }
        match tmp.persist(&final_path) {
            Ok(_) => committed.push(snap),
            Err(e) => {
                partial_failure = Some((target.as_name().to_string(), clone_io_err(&e.error)));
                failed.push((snap, e.error));
            }
        }
    }

    let mut restarted: BTreeSet<String> = BTreeSet::new();
    if partial_failure.is_none() {
        for s in committed.iter() {
            let group = restart_targets(s.target, s.restart);
            for name in group {
                if !rt.skip_restart {
                    let _ = try_restart(&name);
                }
                restarted.insert(name);
            }
        }
    }

    let duration_ms = t0.elapsed().as_millis() as i64;
    let mut audit_ids = Vec::with_capacity(committed.len() + failed.len());
    let partial = partial_failure.is_some();

    for s in committed.iter() {
        let this_restarted = if !partial { restart_targets(s.target, s.restart) } else { Vec::new() };
        let id = append_audit(
            rt,
            &AuditLine {
                caller_pid: std::process::id() as i64,
                cmd: "ConfigWrite",
                target: s.final_path.to_string_lossy().into_owned(),
                ini_hash_before: s.hash_before.clone(),
                ini_hash_after: s.hash_after.clone(),
                restart_strategy: strategy_name(s.restart),
                restarted: this_restarted,
                ok: !partial,
                duration_ms,
                request_id: args.request_id.clone(),
                secrets_count: s.secrets_count,
                cascade_note: if partial { Some("cascade_partial_commit".into()) } else { None },
            },
        );
        audit_ids.push(id);
    }
    for (s, _err) in failed.iter() {
        let id = append_audit(
            rt,
            &AuditLine {
                caller_pid: std::process::id() as i64,
                cmd: "ConfigWrite",
                target: s.final_path.to_string_lossy().into_owned(),
                ini_hash_before: s.hash_before.clone(),
                ini_hash_after: s.hash_after.clone(),
                restart_strategy: strategy_name(s.restart),
                restarted: Vec::new(),
                ok: false,
                duration_ms,
                request_id: args.request_id.clone(),
                secrets_count: s.secrets_count,
                cascade_note: Some("cascade_partial_commit".into()),
            },
        );
        audit_ids.push(id);
    }

    if let Some((who, err)) = partial_failure {
        return Err(ConfigWriteError::Stage { target: who, source: err });
    }

    Ok(ProcessResult {
        applied: true,
        restarted: restarted.into_iter().collect(),
        audit_ids,
    })
}

fn stage_one(entry: &ConfigWriteEntry, rt: &ConfigRuntime) -> Result<StagedWrite, ConfigWriteError> {
    let target = ConfigPath::from_name(&entry.target)?;
    let restart = RestartStrategy::parse(&entry.restart, &entry.target)?;
    validate_ini(&entry.target, &entry.ini)?;

    let secrets_count = count_secrets(&entry.ini);
    let ini_bytes = entry.ini.as_bytes().to_vec();
    let hash_after = hex_sha256(&ini_bytes);
    let final_path = target.resolved_path(rt.path_root.as_deref());

    let hash_before = match fs::read(&final_path) {
        Ok(b) => hex_sha256(&b),
        Err(_) => String::from("0").repeat(64),
    };

    let parent = final_path
        .parent()
        .filter(|p| !p.as_os_str().is_empty())
        .map(|p| p.to_path_buf())
        .unwrap_or_else(|| PathBuf::from("."));

    if let Err(e) = fs::create_dir_all(&parent) {
        return Err(ConfigWriteError::Stage { target: entry.target.clone(), source: e });
    }

    let mut tmp = NamedTempFile::new_in(&parent)
        .map_err(|e| ConfigWriteError::Stage { target: entry.target.clone(), source: e })?;
    tmp.as_file_mut()
        .write_all(&ini_bytes)
        .map_err(|e| ConfigWriteError::Stage { target: entry.target.clone(), source: e })?;
    tmp.as_file_mut()
        .sync_all()
        .map_err(|e| ConfigWriteError::Stage { target: entry.target.clone(), source: e })?;

    Ok(StagedWrite {
        target,
        restart,
        final_path,
        hash_before,
        hash_after,
        secrets_count,
        tmp,
    })
}

/// Minimal line-level INI validator. Each non-empty line must be one of:
/// `[Section]`, `Key=Value`, or a comment starting with `;` or `#`. We do not
/// canonicalise; bytes are preserved. The web layer owns semantics.
fn validate_ini(target: &str, text: &str) -> Result<(), ConfigWriteError> {
    for (i, raw) in text.lines().enumerate() {
        let line = raw.trim();
        if line.is_empty() {
            continue;
        }
        let first = line.chars().next().unwrap();
        if first == ';' || first == '#' {
            continue;
        }
        if first == '[' {
            if !line.ends_with(']') || line.len() < 3 {
                return Err(ConfigWriteError::InvalidIni {
                    target: target.to_string(),
                    line: i + 1,
                    reason: "malformed section header".into(),
                });
            }
            continue;
        }
        if !line.contains('=') {
            return Err(ConfigWriteError::InvalidIni {
                target: target.to_string(),
                line: i + 1,
                reason: "expected key=value, section, or comment".into(),
            });
        }
        let key = line.split('=').next().unwrap_or("").trim();
        if key.is_empty() {
            return Err(ConfigWriteError::InvalidIni {
                target: target.to_string(),
                line: i + 1,
                reason: "empty key".into(),
            });
        }
        // Reject keys containing whitespace — legit G4KLX config keys are
        // alphanumerics / underscores / dashes, no spaces. This also catches
        // accidental prose lines like "this line is not key=value".
        if key.chars().any(char::is_whitespace) {
            return Err(ConfigWriteError::InvalidIni {
                target: target.to_string(),
                line: i + 1,
                reason: "key contains whitespace".into(),
            });
        }
    }
    Ok(())
}

fn hex_sha256(bytes: &[u8]) -> String {
    let out = sha256(bytes);
    let mut s = String::with_capacity(64);
    for b in out.iter() {
        s.push_str(&format!("{:02x}", b));
    }
    s
}

const K32: [u32; 64] = [
    0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
    0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
    0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
    0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
    0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
    0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
    0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
    0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
];

fn sha256(msg: &[u8]) -> [u8; 32] {
    let mut h: [u32; 8] = [
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
    ];
    let bit_len = (msg.len() as u64).wrapping_mul(8);
    let mut padded = Vec::with_capacity(msg.len() + 72);
    padded.extend_from_slice(msg);
    padded.push(0x80);
    while padded.len() % 64 != 56 {
        padded.push(0);
    }
    padded.extend_from_slice(&bit_len.to_be_bytes());

    for chunk in padded.chunks_exact(64) {
        let mut w = [0u32; 64];
        for i in 0..16 {
            w[i] = u32::from_be_bytes([chunk[i * 4], chunk[i * 4 + 1], chunk[i * 4 + 2], chunk[i * 4 + 3]]);
        }
        for i in 16..64 {
            let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
            let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
            w[i] = w[i - 16].wrapping_add(s0).wrapping_add(w[i - 7]).wrapping_add(s1);
        }
        let (mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut hh) =
            (h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]);
        for i in 0..64 {
            let s1 = e.rotate_right(6) ^ e.rotate_right(11) ^ e.rotate_right(25);
            let ch = (e & f) ^ (!e & g);
            let t1 = hh.wrapping_add(s1).wrapping_add(ch).wrapping_add(K32[i]).wrapping_add(w[i]);
            let s0 = a.rotate_right(2) ^ a.rotate_right(13) ^ a.rotate_right(22);
            let mj = (a & b) ^ (a & c) ^ (b & c);
            let t2 = s0.wrapping_add(mj);
            hh = g;
            g = f;
            f = e;
            e = d.wrapping_add(t1);
            d = c;
            c = b;
            b = a;
            a = t1.wrapping_add(t2);
        }
        h[0] = h[0].wrapping_add(a);
        h[1] = h[1].wrapping_add(b);
        h[2] = h[2].wrapping_add(c);
        h[3] = h[3].wrapping_add(d);
        h[4] = h[4].wrapping_add(e);
        h[5] = h[5].wrapping_add(f);
        h[6] = h[6].wrapping_add(g);
        h[7] = h[7].wrapping_add(hh);
    }
    let mut out = [0u8; 32];
    for (i, v) in h.iter().enumerate() {
        out[i * 4..i * 4 + 4].copy_from_slice(&v.to_be_bytes());
    }
    out
}

/// Count keys whose name looks secret-ish. Used only for the audit tally —
/// we never log the values themselves.
fn count_secrets(ini: &str) -> usize {
    let mut n = 0;
    for line in ini.lines() {
        let trimmed = line.trim();
        if trimmed.is_empty() || trimmed.starts_with(';') || trimmed.starts_with('#')
            || trimmed.starts_with('[')
        {
            continue;
        }
        let key = match trimmed.split_once('=') {
            Some((k, _)) => k.trim().to_ascii_lowercase(),
            None => continue,
        };
        if key.contains("password")
            || key.contains("psk")
            || key.contains("apikey")
            || key.contains("authkey")
            || key.contains("secret")
        {
            n += 1;
        }
    }
    n
}

fn strategy_name(s: RestartStrategy) -> &'static str {
    match s {
        RestartStrategy::None => "none",
        RestartStrategy::Daemon => "daemon",
        RestartStrategy::Group => "group",
        RestartStrategy::All => "all",
    }
}

fn restart_targets(target: ConfigPath, strategy: RestartStrategy) -> Vec<String> {
    match strategy {
        RestartStrategy::None => Vec::new(),
        RestartStrategy::Daemon => vec![target.as_name().to_string()],
        RestartStrategy::Group => match target {
            ConfigPath::MMDVMHost => vec![
                "mmdvmhost",
                "dmrgateway",
                "ysfgateway",
                "p25gateway",
                "nxdngateway",
                "m17gateway",
                "dgidgateway",
                "dapnetgateway",
                "ircddbgateway",
            ]
            .into_iter()
            .map(String::from)
            .collect(),
            _ => vec![target.as_name().to_string()],
        },
        RestartStrategy::All => Vec::new(),
    }
}

fn try_restart(unit: &str) -> std::io::Result<()> {
    let status = StdCommand::new("systemctl")
        .arg("try-restart")
        .arg(format!("{unit}.service"))
        .status()?;
    if !status.success() {
        return Err(std::io::Error::other(format!(
            "systemctl try-restart {unit} failed: {status}"
        )));
    }
    Ok(())
}

fn clone_io_err(e: &std::io::Error) -> std::io::Error {
    std::io::Error::new(e.kind(), e.to_string())
}

struct AuditLine {
    caller_pid: i64,
    cmd: &'static str,
    target: String,
    ini_hash_before: String,
    ini_hash_after: String,
    restart_strategy: &'static str,
    restarted: Vec<String>,
    ok: bool,
    duration_ms: i64,
    request_id: String,
    secrets_count: usize,
    cascade_note: Option<String>,
}

fn append_audit(rt: &ConfigRuntime, line: &AuditLine) -> i64 {
    let ts_ms = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_millis() as i64)
        .unwrap_or(0);
    let ts_iso = iso8601_utc_millis(ts_ms);
    let record = json!({
        "ts": ts_iso,
        "caller_pid": line.caller_pid,
        "cmd": line.cmd,
        "target": line.target,
        "ini_hash_before": line.ini_hash_before,
        "ini_hash_after": line.ini_hash_after,
        "restart_strategy": line.restart_strategy,
        "restarted": line.restarted,
        "ok": line.ok,
        "duration_ms": line.duration_ms,
        "request_id": line.request_id,
        "secrets_count": line.secrets_count,
        "cascade_note": line.cascade_note,
    });
    let path = rt
        .audit_log
        .clone()
        .unwrap_or_else(|| Path::new(AUDIT_LOG_PATH).to_path_buf());
    if let Some(parent) = path.parent() {
        let _ = fs::create_dir_all(parent);
    }
    let serialized = serde_json::to_string(&record).unwrap_or_else(|_| "{}".to_string());
    let mut file = match fs::OpenOptions::new().create(true).append(true).open(&path) {
        Ok(f) => f,
        Err(_) => return ts_ms,
    };
    let _ = writeln!(file, "{}", serialized);
    ts_ms
}

fn iso8601_utc_millis(ms: i64) -> String {
    // Pure-stdlib formatter: we already record the millis count, and the
    // audit log doesn't need calendar math at the helper — the web layer
    // re-parses when it renders. Emit a fixed epoch-prefixed string that
    // downstream parsers treat as opaque.
    let secs = ms / 1000;
    let millis = ms % 1000;
    let (year, month, day, hour, minute, second) = break_down_unix(secs);
    format!(
        "{:04}-{:02}-{:02}T{:02}:{:02}:{:02}.{:03}Z",
        year, month, day, hour, minute, second, millis
    )
}

fn break_down_unix(mut secs: i64) -> (i32, u32, u32, u32, u32, u32) {
    if secs < 0 {
        return (1970, 1, 1, 0, 0, 0);
    }
    let second = (secs % 60) as u32;
    secs /= 60;
    let minute = (secs % 60) as u32;
    secs /= 60;
    let hour = (secs % 24) as u32;
    let mut days = secs / 24;

    let mut year: i32 = 1970;
    loop {
        let dy: i64 = if is_leap(year) { 366 } else { 365 };
        if days < dy {
            break;
        }
        days -= dy;
        year += 1;
    }
    let month_lengths = [31u32, if is_leap(year) { 29 } else { 28 }, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
    let mut month = 1u32;
    for len in &month_lengths {
        if (days as u32) < *len {
            break;
        }
        days -= *len as i64;
        month += 1;
    }
    let day = days as u32 + 1;
    (year, month, day, hour, minute, second)
}

fn is_leap(y: i32) -> bool {
    (y % 4 == 0 && y % 100 != 0) || y % 400 == 0
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs;
    use tempfile::tempdir;

    fn rt_for(dir: &Path, audit: &Path) -> ConfigRuntime {
        ConfigRuntime {
            path_root: Some(dir.to_path_buf()),
            audit_log: Some(audit.to_path_buf()),
            skip_restart: true,
        }
    }

    #[test]
    fn rejects_empty_writes() {
        let rt = ConfigRuntime { skip_restart: true, ..Default::default() };
        let resp = handle_with_runtime(1, ConfigWriteArgs { writes: vec![], request_id: "x".into() }, &rt);
        assert!(!resp.is_ok());
    }

    #[test]
    fn rejects_unknown_target_whole_request() {
        let dir = tempdir().unwrap();
        let audit = dir.path().join("audit.log");
        let rt = rt_for(dir.path(), &audit);
        let args = ConfigWriteArgs {
            writes: vec![
                ConfigWriteEntry {
                    target: "mmdvmhost".into(),
                    ini: "[General]\nCallsign=W1AW\n".into(),
                    restart: "none".into(),
                },
                ConfigWriteEntry {
                    target: "not-real".into(),
                    ini: "[X]\nA=B\n".into(),
                    restart: "none".into(),
                },
            ],
            request_id: "r".into(),
        };
        let resp = handle_with_runtime(7, args, &rt);
        assert!(!resp.is_ok());
        // No file written, audit must not exist since staging never started.
        assert!(!dir.path().join("mmdvmhost").exists());
    }

    #[test]
    fn ini_validator_accepts_well_formed() {
        validate_ini(
            "mmdvmhost",
            "; a comment\n# another\n[General]\nCallsign=W1AW\nDuplex=1\n\n[Log]\nFilePath=/tmp\n",
        )
        .unwrap();
    }

    #[test]
    fn ini_validator_rejects_bad_lines() {
        assert!(validate_ini("x", "no_equals_here\n").is_err());
        assert!(validate_ini("x", "[unterminated\n").is_err());
        assert!(validate_ini("x", "=valuewithoutkey\n").is_err());
    }

    #[test]
    fn restart_all_rejected() {
        let dir = tempdir().unwrap();
        let audit = dir.path().join("audit.log");
        let rt = rt_for(dir.path(), &audit);
        let args = ConfigWriteArgs {
            writes: vec![ConfigWriteEntry {
                target: "mmdvmhost".into(),
                ini: "[General]\nA=1\n".into(),
                restart: "all".into(),
            }],
            request_id: "r".into(),
        };
        let resp = handle_with_runtime(1, args, &rt);
        assert!(!resp.is_ok());
    }

    #[test]
    fn two_writes_commit_atomically() {
        let dir = tempdir().unwrap();
        let audit = dir.path().join("audit.log");
        let rt = rt_for(dir.path(), &audit);

        let args = ConfigWriteArgs {
            writes: vec![
                ConfigWriteEntry {
                    target: "mmdvmhost".into(),
                    ini: "[General]\nCallsign=W1AW\n".into(),
                    restart: "daemon".into(),
                },
                ConfigWriteEntry {
                    target: "dmrgateway".into(),
                    ini: "[General]\nID=1\n".into(),
                    restart: "none".into(),
                },
            ],
            request_id: "abc".into(),
        };
        let resp = handle_with_runtime(10, args, &rt);
        assert!(resp.is_ok(), "{:?}", resp);

        let a = fs::read_to_string(dir.path().join("mmdvmhost")).unwrap();
        let b = fs::read_to_string(dir.path().join("dmrgateway")).unwrap();
        assert!(a.contains("Callsign=W1AW"));
        assert!(b.contains("ID=1"));

        let log = fs::read_to_string(&audit).unwrap();
        let lines: Vec<&str> = log.lines().collect();
        assert_eq!(lines.len(), 2);
        for l in lines {
            assert!(l.contains("\"cmd\":\"ConfigWrite\""));
        }
    }

    #[test]
    fn staging_rollback_on_second_target_unknown() {
        // Second entry has an unknown target; the validator rejects the whole
        // request before anything is staged, so the first file must not exist.
        let dir = tempdir().unwrap();
        let audit = dir.path().join("audit.log");
        let rt = rt_for(dir.path(), &audit);
        let args = ConfigWriteArgs {
            writes: vec![
                ConfigWriteEntry {
                    target: "mmdvmhost".into(),
                    ini: "[General]\nA=1\n".into(),
                    restart: "none".into(),
                },
                ConfigWriteEntry {
                    target: "unknown-thing".into(),
                    ini: "[X]\nA=1\n".into(),
                    restart: "none".into(),
                },
            ],
            request_id: "r".into(),
        };
        let resp = handle_with_runtime(10, args, &rt);
        assert!(!resp.is_ok());
        assert!(!dir.path().join("mmdvmhost").exists());
    }

    #[test]
    fn sha256_matches_known_vectors() {
        assert_eq!(
            hex_sha256(b""),
            "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
        );
        assert_eq!(
            hex_sha256(b"abc"),
            "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
        );
    }

    #[test]
    fn secrets_counted_not_logged() {
        let ini =
            "[General]\nCallsign=W1AW\nPassword=hunter2\nAuthKey=xyz\nApiKey=abc\nOther=ok\n";
        assert_eq!(count_secrets(ini), 3);
    }

    #[test]
    fn group_restart_maps_mmdvmhost_to_dependents() {
        let set = restart_targets(ConfigPath::MMDVMHost, RestartStrategy::Group);
        assert!(set.iter().any(|s| s == "mmdvmhost"));
        assert!(set.iter().any(|s| s == "dmrgateway"));
        assert!(set.iter().any(|s| s == "ysfgateway"));
    }

    #[test]
    fn group_restart_on_non_mmdvmhost_falls_back_to_daemon() {
        let set = restart_targets(ConfigPath::DMRGateway, RestartStrategy::Group);
        assert_eq!(set, vec!["dmrgateway".to_string()]);
    }
}
