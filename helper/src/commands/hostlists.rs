//! `HostlistsRefresh` handler — fetch the canonical hostfile bundle from the
//! allow-listed upstream origin, verify every entry against the published
//! SHA-256 manifest, extract the interesting files, atomic-swap them into
//! `/usr/local/etc/`, and preserve per-file operator overrides under
//! `/etc/sparq/host-overrides/<name>.txt`.
//!
//! The download target is a single constant (`UPSTREAM_URL` below) rather
//! than a caller-supplied URL. This is the entire allow-list for the
//! refresh pipeline — fetching from anywhere else requires a code change
//! here and is visible in code review. The Go side must mirror this value
//! byte-for-byte; both sides reference `Plans/privilege-boundary.md`
//! command #16.
//!
//! The cadence floor (4h) is tracked via the mtime of `RUN_MARKER`. A
//! concurrent WPSD install uses `/var/run/hostfiles-up`; we deliberately
//! use a Sparq-owned path so the two daemons can't race each other.

use std::collections::BTreeMap;
use std::fs;
use std::io::{Read, Write};
use std::path::{Path, PathBuf};
use std::time::{Duration, Instant, SystemTime, UNIX_EPOCH};

use serde::Serialize;
use serde_json::json;
use thiserror::Error;

use crate::protocol::{HostFileName, HostlistsRefreshArgs, HostlistsRefreshResult, Response};

/// Canonical upstream. Single origin, allow-listed. Mirrors
/// `WPSD-Scripts/.wpsd-common-funcs:14`.
pub const UPSTREAM_URL: &str = "https://hostfiles.w0chp.net";

/// Installed-hostfiles directory consumed by MMDVMHost and friends.
pub const INSTALL_DIR: &str = "/usr/local/etc";

/// Where operator per-file overrides live. WPSD merged from `/root/*`;
/// Sparq relocates overrides under a single operator-controlled directory
/// to keep the privilege contract tight.
pub const OVERRIDES_DIR: &str = "/etc/sparq/host-overrides";

/// 4-hour cadence floor tracker. `force=true` bypasses.
pub const RUN_MARKER: &str = "/var/run/sparq-hostfiles-up";

/// Minimum seconds between non-forced refreshes. 4 hours matches WPSD.
pub const MIN_REFRESH_INTERVAL_SECS: u64 = 4 * 60 * 60;

/// Where the audit log lives. Mirrors config.rs's constant.
const AUDIT_LOG_PATH: &str = "/var/log/sparq/helper-audit.log";

/// Cap on the tar payload we're willing to buffer in memory. 32 MiB is a
/// comfortable 30x margin over the current ~1 MiB bundle.
const MAX_BUNDLE_BYTES: u64 = 32 * 1024 * 1024;

/// Cap on the manifest. A few KB; pad generously.
const MAX_MANIFEST_BYTES: u64 = 64 * 1024;

/// Cap on any single extracted entry we're willing to install. The real
/// numbers are well under this; the cap exists to keep a lying manifest
/// from asking us to write gigabytes to `/usr/local/etc`.
const MAX_ENTRY_BYTES: u64 = 64 * 1024 * 1024;

/// Behavioural overrides for tests. Production always uses `Default`.
#[derive(Debug, Clone, Default)]
pub struct HostlistsRuntime {
    /// Overrides `UPSTREAM_URL`. Test fixtures point this at a local
    /// hyper / TcpListener server so the real internet isn't involved.
    pub upstream_url: Option<String>,
    /// Overrides `INSTALL_DIR`.
    pub install_dir: Option<PathBuf>,
    /// Overrides `OVERRIDES_DIR`.
    pub overrides_dir: Option<PathBuf>,
    /// Overrides `RUN_MARKER`.
    pub run_marker: Option<PathBuf>,
    /// Overrides `AUDIT_LOG_PATH`.
    pub audit_log: Option<PathBuf>,
}

#[derive(Debug, Error)]
pub enum HostlistsError {
    #[error("cadence floor: last refresh was {age_secs}s ago; min is {min_secs}s (use force)")]
    CadenceFloor { age_secs: u64, min_secs: u64 },
    #[error("upstream fetch failed ({what}): {source}")]
    Fetch {
        what: &'static str,
        #[source]
        source: std::io::Error,
    },
    #[error("manifest malformed at line {line}: {reason}")]
    Manifest { line: usize, reason: String },
    #[error("sha256 mismatch for {file}: expected {expected}, got {got}")]
    Sha256Mismatch {
        file: String,
        expected: String,
        got: String,
    },
    #[error("archive read: {0}")]
    Archive(#[source] std::io::Error),
    #[error("bunzip2: {0}")]
    Bunzip2(String),
    #[error("install {file}: {source}")]
    Install {
        file: String,
        #[source]
        source: std::io::Error,
    },
    #[error("entry {file} missing from archive")]
    MissingEntry { file: String },
    #[error("entry {file} exceeds {max} bytes")]
    EntryTooBig { file: String, max: u64 },
}

/// Socket-facing entry point. Always returns a `Response`; never panics.
pub fn handle(id: u64, args: HostlistsRefreshArgs) -> Response {
    handle_with_runtime(id, args, &HostlistsRuntime::default())
}

pub fn handle_with_runtime(
    id: u64,
    args: HostlistsRefreshArgs,
    rt: &HostlistsRuntime,
) -> Response {
    let t0 = Instant::now();
    let job_id = make_job_id();
    let outcome = process(&args, rt, &job_id, t0);
    let duration_ms = t0.elapsed().as_millis() as i64;

    match outcome {
        Ok(mut result) => {
            result.duration_ms = duration_ms;
            append_audit_ok(rt, &job_id, &result);
            Response::ok_with_result(
                id,
                serde_json::to_value(result).unwrap_or(serde_json::Value::Null),
            )
        }
        Err(e) => {
            append_audit_err(rt, &job_id, &e, duration_ms);
            Response::err(id, e.to_string())
        }
    }
}

fn process(
    args: &HostlistsRefreshArgs,
    rt: &HostlistsRuntime,
    job_id: &str,
    _t0: Instant,
) -> Result<HostlistsRefreshResult, HostlistsError> {
    if !args.force {
        if let Some(age) = last_refresh_age(rt) {
            if age < Duration::from_secs(MIN_REFRESH_INTERVAL_SECS) {
                return Err(HostlistsError::CadenceFloor {
                    age_secs: age.as_secs(),
                    min_secs: MIN_REFRESH_INTERVAL_SECS,
                });
            }
        }
    }

    let base_url = rt
        .upstream_url
        .clone()
        .unwrap_or_else(|| UPSTREAM_URL.to_string());

    // 1. Download manifest.
    let manifest_url = format!("{}/hostfile-checksums", base_url.trim_end_matches('/'));
    let manifest_bytes = http_get(&manifest_url, MAX_MANIFEST_BYTES).map_err(|e| {
        HostlistsError::Fetch { what: "manifest", source: e }
    })?;

    // 2. Download bundle.
    let bundle_url = format!(
        "{}/wpsd-hostfiles.tar.bz2",
        base_url.trim_end_matches('/')
    );
    let bundle_bytes = http_get(&bundle_url, MAX_BUNDLE_BYTES).map_err(|e| {
        HostlistsError::Fetch { what: "bundle", source: e }
    })?;
    let bytes_downloaded = (manifest_bytes.len() + bundle_bytes.len()) as u64;

    // 3. Parse manifest — `<sha256> <filename>` per line.
    let manifest = parse_manifest(&manifest_bytes)?;

    // 4. Decompress bundle.
    let tar_bytes = bunzip2(&bundle_bytes)?;

    // 5. Extract into a tempdir under INSTALL_DIR for atomic rename.
    let install_dir = rt
        .install_dir
        .clone()
        .unwrap_or_else(|| PathBuf::from(INSTALL_DIR));
    fs::create_dir_all(&install_dir).map_err(|e| HostlistsError::Install {
        file: install_dir.to_string_lossy().into_owned(),
        source: e,
    })?;

    let extracted = extract_tar(&tar_bytes)?;

    // 6. Verify + select the canonical allow-listed files.
    let wanted: Vec<HostFileName> = match &args.files {
        Some(v) if !v.is_empty() => v.clone(),
        _ => HostFileName::ALL.to_vec(),
    };

    let mut files_updated: Vec<String> = Vec::new();

    for hf in &wanted {
        let name = hf.as_filename();

        // Some canonical bundle entries are compressed (DMRIds.dat.bz2,
        // user.csv.bz2); the web-side view names them by their
        // uncompressed installed filename.
        let (entry_name, decompress_bz2) = match *hf {
            HostFileName::DmrIds => ("DMRIds.dat.bz2", true),
            HostFileName::UserCsv => ("user.csv.bz2", true),
            _ => (name, false),
        };

        let raw = match extracted.get(entry_name) {
            Some(bytes) => bytes,
            None => return Err(HostlistsError::MissingEntry { file: name.to_string() }),
        };
        if raw.len() as u64 > MAX_ENTRY_BYTES {
            return Err(HostlistsError::EntryTooBig {
                file: entry_name.to_string(),
                max: MAX_ENTRY_BYTES,
            });
        }

        let expected_hex = manifest.get(entry_name).ok_or_else(|| HostlistsError::Manifest {
            line: 0,
            reason: format!("no checksum for {entry_name}"),
        })?;
        let got_hex = hex_sha256(raw);
        if &got_hex != expected_hex {
            return Err(HostlistsError::Sha256Mismatch {
                file: entry_name.to_string(),
                expected: expected_hex.clone(),
                got: got_hex,
            });
        }

        // Optionally bunzip2 before installing.
        let to_install = if decompress_bz2 { bunzip2(raw)? } else { raw.clone() };

        // Atomic rename into place, then optionally merge overrides.
        let final_path = install_dir.join(name);
        atomic_install(&final_path, &to_install).map_err(|e| HostlistsError::Install {
            file: name.to_string(),
            source: e,
        })?;

        let overrides_dir = rt
            .overrides_dir
            .clone()
            .unwrap_or_else(|| PathBuf::from(OVERRIDES_DIR));
        apply_override(&final_path, &overrides_dir.join(name))
            .map_err(|e| HostlistsError::Install { file: name.to_string(), source: e })?;

        files_updated.push(name.to_string());
    }

    // 7. Touch run-marker (best-effort — audit log tolerates failure).
    let marker = rt
        .run_marker
        .clone()
        .unwrap_or_else(|| PathBuf::from(RUN_MARKER));
    touch(&marker).ok();

    Ok(HostlistsRefreshResult {
        job_id: job_id.to_string(),
        files_updated,
        bytes_downloaded,
        // Any mismatch returns early with `Sha256Mismatch`, so reaching
        // this point means every selected file verified cleanly.
        sha256_verified: true,
        duration_ms: 0, // overwritten by caller
    })
}

fn last_refresh_age(rt: &HostlistsRuntime) -> Option<Duration> {
    let marker = rt
        .run_marker
        .clone()
        .unwrap_or_else(|| PathBuf::from(RUN_MARKER));
    let md = fs::metadata(&marker).ok()?;
    let mtime = md.modified().ok()?;
    SystemTime::now().duration_since(mtime).ok()
}

fn make_job_id() -> String {
    let now_ms = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_millis())
        .unwrap_or(0);
    format!("hostlists-{:x}-{}", now_ms, std::process::id())
}

fn http_get(url: &str, max_bytes: u64) -> std::io::Result<Vec<u8>> {
    let agent = ureq::AgentBuilder::new()
        .timeout_connect(Duration::from_secs(5))
        .timeout_read(Duration::from_secs(60))
        .timeout_write(Duration::from_secs(30))
        .build();
    let resp = agent
        .get(url)
        .set("User-Agent", "sparq-helper/hostlists")
        .call()
        .map_err(|e| std::io::Error::other(format!("ureq: {e}")))?;
    let mut reader = resp.into_reader().take(max_bytes + 1);
    let mut buf = Vec::new();
    reader
        .read_to_end(&mut buf)
        .map_err(|e| std::io::Error::other(format!("read: {e}")))?;
    if buf.len() as u64 > max_bytes {
        return Err(std::io::Error::other(format!(
            "response exceeds {max_bytes} bytes"
        )));
    }
    Ok(buf)
}

fn parse_manifest(bytes: &[u8]) -> Result<BTreeMap<String, String>, HostlistsError> {
    let text = std::str::from_utf8(bytes).map_err(|_| HostlistsError::Manifest {
        line: 0,
        reason: "not utf-8".into(),
    })?;
    let mut out = BTreeMap::new();
    for (i, raw) in text.lines().enumerate() {
        let line = raw.trim();
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        let mut parts = line.split_ascii_whitespace();
        let hash = parts.next().ok_or_else(|| HostlistsError::Manifest {
            line: i + 1,
            reason: "missing hash".into(),
        })?;
        let name = parts.next().ok_or_else(|| HostlistsError::Manifest {
            line: i + 1,
            reason: "missing filename".into(),
        })?;
        if hash.len() != 64 || !hash.chars().all(|c| c.is_ascii_hexdigit()) {
            return Err(HostlistsError::Manifest {
                line: i + 1,
                reason: "hash is not 64 hex chars".into(),
            });
        }
        out.insert(name.to_string(), hash.to_ascii_lowercase());
    }
    Ok(out)
}

fn bunzip2(bytes: &[u8]) -> Result<Vec<u8>, HostlistsError> {
    let mut out = Vec::with_capacity(bytes.len().saturating_mul(3));
    let mut decoder = bzip2_rs::DecoderReader::new(bytes);
    decoder
        .read_to_end(&mut out)
        .map_err(|e| HostlistsError::Bunzip2(e.to_string()))?;
    Ok(out)
}

fn extract_tar(tar_bytes: &[u8]) -> Result<BTreeMap<String, Vec<u8>>, HostlistsError> {
    let mut out = BTreeMap::new();
    let mut ar = tar::Archive::new(tar_bytes);
    for entry in ar.entries().map_err(HostlistsError::Archive)? {
        let mut entry = entry.map_err(HostlistsError::Archive)?;
        let path = entry.path().map_err(HostlistsError::Archive)?;
        // Match on basename only — never honour a path entry with slashes
        // that might try to escape our tempdir. We never write entries
        // using the tar's on-disk path; we copy to our own install_dir.
        let name = path
            .file_name()
            .map(|s| s.to_string_lossy().into_owned())
            .unwrap_or_default();
        if name.is_empty() {
            continue;
        }
        let mut buf = Vec::new();
        entry.read_to_end(&mut buf).map_err(HostlistsError::Archive)?;
        out.insert(name, buf);
    }
    Ok(out)
}

fn atomic_install(final_path: &Path, bytes: &[u8]) -> std::io::Result<()> {
    let parent = final_path
        .parent()
        .filter(|p| !p.as_os_str().is_empty())
        .map(|p| p.to_path_buf())
        .unwrap_or_else(|| PathBuf::from("."));
    fs::create_dir_all(&parent)?;
    let mut tmp = tempfile::NamedTempFile::new_in(&parent)?;
    tmp.as_file_mut().write_all(bytes)?;
    tmp.as_file_mut().sync_all()?;
    tmp.persist(final_path)
        .map_err(|e| std::io::Error::other(format!("persist: {e}")))?;
    Ok(())
}

/// Append every non-comment line from the override file to the installed
/// canonical file. WPSD used `grep -vFxf` to avoid duplicates; we do the
/// same here in-process.
fn apply_override(installed: &Path, override_path: &Path) -> std::io::Result<()> {
    let override_bytes = match fs::read(override_path) {
        Ok(b) => b,
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => return Ok(()),
        Err(e) => return Err(e),
    };
    let override_text = String::from_utf8_lossy(&override_bytes);
    let canonical = fs::read_to_string(installed).unwrap_or_default();
    let canonical_set: std::collections::HashSet<&str> = canonical.lines().collect();

    let mut appended: Vec<String> = Vec::new();
    for raw in override_text.lines() {
        let line = raw.trim_end();
        if line.trim().is_empty() || line.trim_start().starts_with('#') {
            continue;
        }
        if canonical_set.contains(line) {
            continue;
        }
        appended.push(line.to_string());
    }
    if appended.is_empty() {
        return Ok(());
    }

    let parent = installed
        .parent()
        .filter(|p| !p.as_os_str().is_empty())
        .map(|p| p.to_path_buf())
        .unwrap_or_else(|| PathBuf::from("."));
    let mut tmp = tempfile::NamedTempFile::new_in(&parent)?;
    {
        let f = tmp.as_file_mut();
        f.write_all(canonical.as_bytes())?;
        if !canonical.ends_with('\n') && !canonical.is_empty() {
            f.write_all(b"\n")?;
        }
        for line in &appended {
            f.write_all(line.as_bytes())?;
            f.write_all(b"\n")?;
        }
        f.sync_all()?;
    }
    tmp.persist(installed)
        .map_err(|e| std::io::Error::other(format!("persist override: {e}")))?;
    Ok(())
}

fn touch(path: &Path) -> std::io::Result<()> {
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent).ok();
    }
    // Truncate rewrites mtime; zero-byte payload keeps disk usage minimal.
    let mut f = fs::OpenOptions::new()
        .create(true)
        .write(true)
        .truncate(true)
        .open(path)?;
    f.write_all(b"")?;
    f.sync_all().ok();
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

// Hand-rolled SHA-256 shared with config.rs. Kept private here to avoid a
// cross-module cycle; same implementation.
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
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab,
        0x5be0cd19,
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
            w[i] = u32::from_be_bytes([
                chunk[i * 4],
                chunk[i * 4 + 1],
                chunk[i * 4 + 2],
                chunk[i * 4 + 3],
            ]);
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

#[derive(Debug, Serialize)]
struct AuditLine<'a> {
    ts: String,
    cmd: &'a str,
    job_id: &'a str,
    caller_pid: i64,
    ok: bool,
    files_updated: &'a [String],
    bytes_downloaded: u64,
    sha256_verified: bool,
    duration_ms: i64,
    #[serde(skip_serializing_if = "Option::is_none")]
    error: Option<String>,
}

fn append_audit_ok(rt: &HostlistsRuntime, job_id: &str, result: &HostlistsRefreshResult) {
    let line = AuditLine {
        ts: iso8601_utc_now(),
        cmd: "HostlistsRefresh",
        job_id,
        caller_pid: std::process::id() as i64,
        ok: true,
        files_updated: &result.files_updated,
        bytes_downloaded: result.bytes_downloaded,
        sha256_verified: result.sha256_verified,
        duration_ms: result.duration_ms,
        error: None,
    };
    append_audit(rt, &line);
}

fn append_audit_err(
    rt: &HostlistsRuntime,
    job_id: &str,
    err: &HostlistsError,
    duration_ms: i64,
) {
    let empty: Vec<String> = Vec::new();
    let line = AuditLine {
        ts: iso8601_utc_now(),
        cmd: "HostlistsRefresh",
        job_id,
        caller_pid: std::process::id() as i64,
        ok: false,
        files_updated: &empty,
        bytes_downloaded: 0,
        sha256_verified: false,
        duration_ms,
        error: Some(err.to_string()),
    };
    append_audit(rt, &line);
}

fn append_audit(rt: &HostlistsRuntime, line: &AuditLine<'_>) {
    let path = rt
        .audit_log
        .clone()
        .unwrap_or_else(|| PathBuf::from(AUDIT_LOG_PATH));
    if let Some(parent) = path.parent() {
        let _ = fs::create_dir_all(parent);
    }
    let record = json!({
        "ts": line.ts,
        "cmd": line.cmd,
        "job_id": line.job_id,
        "caller_pid": line.caller_pid,
        "ok": line.ok,
        "files_updated": line.files_updated,
        "bytes_downloaded": line.bytes_downloaded,
        "sha256_verified": line.sha256_verified,
        "duration_ms": line.duration_ms,
        "error": line.error,
    });
    let serialized = serde_json::to_string(&record).unwrap_or_else(|_| "{}".to_string());
    let mut f = match fs::OpenOptions::new().create(true).append(true).open(&path) {
        Ok(f) => f,
        Err(_) => return,
    };
    let _ = writeln!(f, "{}", serialized);
}

fn iso8601_utc_now() -> String {
    let ms = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_millis() as i64)
        .unwrap_or(0);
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
    let month_lengths = [
        31u32,
        if is_leap(year) { 29 } else { 28 },
        31,
        30,
        31,
        30,
        31,
        31,
        30,
        31,
        30,
        31,
    ];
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

    #[test]
    fn parse_manifest_basic() {
        let text = b"abcd1234abcd1234abcd1234abcd1234abcd1234abcd1234abcd1234abcd1234  foo.txt\n# comment\nfeedfeedfeedfeedfeedfeedfeedfeedfeedfeedfeedfeedfeedfeedfeedfeed  bar.bin\n";
        let m = parse_manifest(text).unwrap();
        assert_eq!(m.len(), 2);
        assert!(m.contains_key("foo.txt"));
        assert!(m.contains_key("bar.bin"));
    }

    #[test]
    fn parse_manifest_rejects_short_hash() {
        let text = b"deadbeef  foo.txt\n";
        assert!(parse_manifest(text).is_err());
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
    fn hostfile_name_roundtrip() {
        for hf in HostFileName::ALL {
            let name = hf.as_filename();
            let back = HostFileName::from_filename(name).expect("roundtrip");
            assert_eq!(back.as_filename(), name);
        }
    }

    #[test]
    fn apply_override_appends_only_new_lines() {
        let dir = tempfile::tempdir().unwrap();
        let installed = dir.path().join("DMR_Hosts.txt");
        fs::write(&installed, "AAA;host.a;1.2.3.4;1234\nBBB;host.b;5.6.7.8;1234\n").unwrap();
        let override_path = dir.path().join("override.txt");
        fs::write(
            &override_path,
            "# comment\nBBB;host.b;5.6.7.8;1234\nCCC;host.c;9.9.9.9;1234\n",
        )
        .unwrap();
        apply_override(&installed, &override_path).unwrap();
        let after = fs::read_to_string(&installed).unwrap();
        assert!(after.contains("AAA;host.a"));
        assert!(after.contains("CCC;host.c"));
        assert_eq!(after.matches("BBB;host.b").count(), 1);
    }

    #[test]
    fn cadence_floor_blocks_recent_refresh() {
        let dir = tempfile::tempdir().unwrap();
        let marker = dir.path().join("marker");
        fs::write(&marker, b"").unwrap();
        let rt = HostlistsRuntime {
            run_marker: Some(marker),
            ..Default::default()
        };
        let args = HostlistsRefreshArgs { force: false, files: None };
        let resp = handle_with_runtime(1, args, &rt);
        assert!(!resp.is_ok());
    }

    #[test]
    fn force_bypasses_cadence_floor() {
        // We can't exercise the whole pipeline without a network fixture,
        // but we can at least prove that setting `force=true` does NOT
        // error out with CadenceFloor: it errors out later in the fetch.
        let dir = tempfile::tempdir().unwrap();
        let marker = dir.path().join("marker");
        fs::write(&marker, b"").unwrap();
        let rt = HostlistsRuntime {
            run_marker: Some(marker),
            upstream_url: Some("http://127.0.0.1:1/invalid".to_string()),
            audit_log: Some(dir.path().join("audit.log")),
            install_dir: Some(dir.path().join("etc")),
            overrides_dir: Some(dir.path().join("ov")),
        };
        let args = HostlistsRefreshArgs { force: true, files: None };
        let resp = handle_with_runtime(1, args, &rt);
        // Still an error (fetch can't reach the invalid server) but the
        // error string must NOT be the cadence-floor one.
        let s = serde_json::to_string(&resp).unwrap();
        assert!(s.contains("upstream fetch failed"), "got: {s}");
        assert!(!s.contains("cadence floor"), "got: {s}");
    }
}
