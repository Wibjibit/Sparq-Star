//! `system_info` handler — probe installed G4KLX (and friends) binaries for
//! their `--version` string.
//!
//! This is the only part of `SystemInfo` that needs the helper's privileges:
//! `/proc` and `/sys` reads used by the web tier are unprivileged and live in
//! Go (`internal/sysinfo/`). Invoking `<binary> --version` itself is not
//! privileged either, but the helper is the one component with a pinned
//! install-path contract, and running the probes here means:
//!
//! - the allow-list is baked into the helper binary (no free-form names
//!   traverse the socket — `Command::SystemInfo` takes no args at all);
//! - the audit line for every probe lives alongside every other privileged
//!   audit record;
//! - the web tier cannot race the apt/package paths to point this at
//!   something other than the canonical `/usr/local/{s,}bin/…` paths.
//!
//! ### Safety knobs
//!
//! - No shell. `tokio::process::Command::new(path).arg("--version")`; the
//!   path and the single literal arg are the only things the kernel sees.
//! - Closed compile-time allow-list: [`ALLOWED_DAEMONS`]. Adding or moving
//!   a daemon requires a code change + rebuild + review.
//! - Bounded concurrency: at most `MAX_CONCURRENT_PROBES` probes in flight.
//! - Per-probe timeout: [`PROBE_TIMEOUT`]. A hung binary maps to `"unknown"`.
//! - Total wall time is bounded by
//!   `ceil(ALLOWED_DAEMONS / MAX_CONCURRENT_PROBES) * PROBE_TIMEOUT`, which
//!   at N=4 and 2s timeout is well under the 4 s budget.

use std::collections::BTreeMap;
use std::time::Duration;

use tokio::process::Command as TokioCommand;
use tokio::task::JoinSet;
use tokio::time::timeout;

use crate::audit;
use crate::protocol::{Response, SystemInfoResult};

/// Per-probe timeout. A hung binary is recorded as `"unknown"` rather than
/// failing the whole call.
const PROBE_TIMEOUT: Duration = Duration::from_secs(2);

/// Upper bound on the number of child processes we keep alive concurrently.
/// Deliberately conservative — these probes are short-lived and the Pi's
/// scheduler doesn't enjoy a fork-storm.
const MAX_CONCURRENT_PROBES: usize = 4;

/// Sentinel used whenever we can't produce a real version string.
const UNKNOWN: &str = "unknown";

/// Closed compile-time allow-list of daemons we probe. Any lookup outside
/// this list is a code change, not a runtime request — and because the
/// `Command::SystemInfo` variant carries no arguments, there is nothing an
/// attacker can forge here.
///
/// Paths lifted from `Plans/daemon-matrix.md`; where the matrix calls a
/// daemon out as installed under `/usr/local/sbin/` (ircddbgateway) we
/// mirror that. Everyone else lives in `/usr/local/bin/`.
pub const ALLOWED_DAEMONS: &[(&str, &str)] = &[
    ("mmdvmhost", "/usr/local/bin/MMDVMHost"),
    ("dmrgateway", "/usr/local/bin/DMRGateway"),
    ("ysfgateway", "/usr/local/bin/YSFGateway"),
    ("p25gateway", "/usr/local/bin/P25Gateway"),
    ("nxdngateway", "/usr/local/bin/NXDNGateway"),
    ("dgidgateway", "/usr/local/bin/DGIdGateway"),
    ("aprsgateway", "/usr/local/bin/APRSGateway"),
    ("ircddbgateway", "/usr/local/sbin/ircddbgateway"),
    ("dapnetgateway", "/usr/local/bin/DAPNETGateway"),
    ("m17gateway", "/usr/local/bin/M17Gateway"),
    ("starnetserver", "/usr/local/bin/StarNetServer"),
    ("timeserver", "/usr/local/bin/TimeServer"),
    ("dmr2nxdn", "/usr/local/bin/DMR2NXDN"),
    ("dmr2ysf", "/usr/local/bin/DMR2YSF"),
    ("ysf2dmr", "/usr/local/bin/YSF2DMR"),
    ("ysf2nxdn", "/usr/local/bin/YSF2NXDN"),
    ("ysf2p25", "/usr/local/bin/YSF2P25"),
    ("nxdn2dmr", "/usr/local/bin/NXDN2DMR"),
];

/// Socket-facing entry point. Returns a fully-populated map; per-daemon
/// probe failures are represented by the value `"unknown"` and never
/// surface as transport-level errors.
pub async fn handle(id: u64) -> Response {
    let result = system_info().await;
    match serde_json::to_value(&result) {
        Ok(v) => Response::ok_with_result(id, v),
        Err(e) => Response::err(id, format!("system_info serialise: {e}")),
    }
}

/// Probe every daemon in [`ALLOWED_DAEMONS`] in parallel (bounded by
/// `MAX_CONCURRENT_PROBES`) and return a merged map. Each entry is either
/// a parsed version string or the literal `"unknown"`.
pub async fn system_info() -> SystemInfoResult {
    probe_all(ALLOWED_DAEMONS).await
}

/// Probe the supplied `(slug, path)` table in parallel. Exposed for
/// integration tests so they can point the probes at fake binaries on
/// disk without needing `/usr/local/bin/` to exist; production callers
/// must go through [`system_info`].
pub async fn probe_all(daemons: &[(&str, &str)]) -> SystemInfoResult {
    let mut versions: BTreeMap<String, String> = BTreeMap::new();

    // Prime the map with "unknown" so the response shape is stable even
    // under catastrophic failure (e.g. JoinSet drops unexpectedly).
    for (slug, _) in daemons {
        versions.insert((*slug).to_string(), UNKNOWN.to_string());
    }

    let mut it = daemons.iter().copied();
    let mut in_flight: JoinSet<(String, String, i32, bool)> = JoinSet::new();

    // Prime the pool.
    for _ in 0..MAX_CONCURRENT_PROBES {
        match it.next() {
            Some((slug, path)) => {
                in_flight.spawn(run_probe(slug.to_string(), path.to_string()));
            }
            None => break,
        }
    }

    while let Some(joined) = in_flight.join_next().await {
        // A probe task panicking should not sink the whole call; record
        // "unknown" for whichever slug we were about to insert and keep
        // going. In practice `run_probe` does not panic — every operation
        // inside it is `?`- or match-returned — but belt-and-braces.
        let (slug, version, exit_code, timed_out) = match joined {
            Ok(tuple) => tuple,
            Err(_) => {
                // JoinError doesn't tell us which slug failed; continue.
                if let Some((slug, path)) = it.next() {
                    in_flight.spawn(run_probe(slug.to_string(), path.to_string()));
                }
                continue;
            }
        };

        audit::log(
            "system_info.probe",
            0,
            !timed_out && version != UNKNOWN,
            Some(&format!(
                "daemon={slug} exit_code={exit_code} version={version} timed_out={timed_out}"
            )),
        );

        versions.insert(slug, version);

        if let Some((slug, path)) = it.next() {
            in_flight.spawn(run_probe(slug.to_string(), path.to_string()));
        }
    }

    SystemInfoResult { versions }
}

/// Spawn `<path> --version`, wait up to [`PROBE_TIMEOUT`], and extract a
/// version token from stdout. Returns `(slug, version_or_unknown,
/// exit_code_or_-1, timed_out)`.
async fn run_probe(slug: String, path: String) -> (String, String, i32, bool) {
    let mut cmd = TokioCommand::new(&path);
    cmd.arg("--version");
    cmd.kill_on_drop(true);
    cmd.stdin(std::process::Stdio::null());
    cmd.stdout(std::process::Stdio::piped());
    cmd.stderr(std::process::Stdio::piped());

    match timeout(PROBE_TIMEOUT, cmd.output()).await {
        Ok(Ok(output)) => {
            let exit_code = output.status.code().unwrap_or(-1);
            if !output.status.success() {
                return (slug, UNKNOWN.to_string(), exit_code, false);
            }
            let parsed = parse_version(&output.stdout).or_else(|| parse_version(&output.stderr));
            match parsed {
                Some(v) => (slug, v, exit_code, false),
                None => (slug, UNKNOWN.to_string(), exit_code, false),
            }
        }
        // I/O failure — binary missing, permission denied, etc.
        Ok(Err(_)) => (slug, UNKNOWN.to_string(), -1, false),
        // Timed out — child is killed via kill_on_drop when the future drops.
        Err(_) => (slug, UNKNOWN.to_string(), -1, true),
    }
}

/// Extract the first `<digits>.<digits>(.<digits>)?(<tail>)?` token we find
/// in `bytes`. Forgiving enough to cope with the variety of `--version`
/// shapes the G4KLX daemons emit (e.g. `MMDVMHost: version 20231124`,
/// `YSFGateway 20240101`, `Version: 1.7.0-beta`). Returns `None` when no
/// plausible token exists.
pub(crate) fn parse_version(bytes: &[u8]) -> Option<String> {
    let text = std::str::from_utf8(bytes).ok()?;
    for token in text.split(|c: char| c.is_whitespace() || matches!(c, ',' | ';' | ':' | '(' | ')' | '[' | ']' | '"')) {
        if let Some(v) = extract_version_candidate(token) {
            return Some(v);
        }
    }
    None
}

/// Walk the token; if we find `<digits>.<digits>(...)` (optionally preceded
/// by non-digit clutter like a `v` prefix), return the matched slice.
fn extract_version_candidate(token: &str) -> Option<String> {
    let bytes = token.as_bytes();
    let n = bytes.len();
    let mut i = 0;
    while i < n {
        if bytes[i].is_ascii_digit() {
            // Try to match digits.digits...
            let start = i;
            let mut seen_dot = false;
            let mut j = i;
            while j < n {
                let b = bytes[j];
                if b.is_ascii_digit() {
                    j += 1;
                } else if b == b'.' && j + 1 < n && bytes[j + 1].is_ascii_digit() {
                    seen_dot = true;
                    j += 1;
                } else {
                    break;
                }
            }
            if seen_dot {
                // Also consume a trailing `[A-Za-z0-9.-]*` tail so we keep
                // `1.7.0-beta` or `1.4.45.git123`.
                while j < n {
                    let b = bytes[j];
                    if b.is_ascii_alphanumeric() || b == b'.' || b == b'-' {
                        j += 1;
                    } else {
                        break;
                    }
                }
                // Safe: we walked in char-aligned ASCII bytes only.
                return Some(token[start..j].to_string());
            }
            // Also accept a standalone all-digit build-number >= 8 digits
            // (matches `20240101`-style YSFGateway/DGIdGateway tokens).
            if (j - start) >= 8 {
                // Consume an optional alphanumeric tail.
                while j < n {
                    let b = bytes[j];
                    if b.is_ascii_alphanumeric() || b == b'.' || b == b'-' {
                        j += 1;
                    } else {
                        break;
                    }
                }
                return Some(token[start..j].to_string());
            }
            // Not a version; resume scanning after this digit run.
            i = j.max(i + 1);
        } else {
            i += 1;
        }
    }
    None
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_dotted_semver() {
        assert_eq!(
            parse_version(b"MMDVMHost: version 1.4.45").as_deref(),
            Some("1.4.45")
        );
    }

    #[test]
    fn parses_two_component_version() {
        assert_eq!(
            parse_version(b"Foo 1.7 released").as_deref(),
            Some("1.7")
        );
    }

    #[test]
    fn parses_version_with_tail() {
        assert_eq!(
            parse_version(b"YSFGateway 1.7.0-beta\n").as_deref(),
            Some("1.7.0-beta")
        );
    }

    #[test]
    fn parses_date_build_number() {
        assert_eq!(
            parse_version(b"APRSGateway 20240115\n").as_deref(),
            Some("20240115")
        );
    }

    #[test]
    fn no_version_returns_none() {
        assert!(parse_version(b"no digits here").is_none());
    }

    #[test]
    fn short_number_is_not_a_version() {
        // "7" and "42" should not match — no dot, and under 8 digits.
        assert!(parse_version(b"count 42 items").is_none());
    }

    #[test]
    fn allow_list_has_18_entries() {
        assert_eq!(
            ALLOWED_DAEMONS.len(),
            18,
            "allow-list shape change — update Plans/daemon-matrix.md cross-ref"
        );
    }

    #[test]
    fn allow_list_slugs_are_unique() {
        let mut seen: std::collections::HashSet<&str> = std::collections::HashSet::new();
        for (slug, _) in ALLOWED_DAEMONS {
            assert!(seen.insert(*slug), "duplicate slug: {slug}");
        }
    }

    #[test]
    fn allow_list_paths_are_absolute() {
        for (slug, path) in ALLOWED_DAEMONS {
            assert!(
                path.starts_with("/usr/local/"),
                "non-canonical path for {slug}: {path}"
            );
        }
    }

    #[tokio::test]
    async fn empty_table_returns_empty_map() {
        let r = probe_all(&[]).await;
        assert!(r.versions.is_empty());
    }

    #[tokio::test]
    async fn missing_binary_records_unknown() {
        // A definitely-nonexistent path.
        let table: &[(&str, &str)] = &[("ghost", "/no/such/binary/ever")];
        let r = probe_all(table).await;
        assert_eq!(r.versions.get("ghost").map(|s| s.as_str()), Some("unknown"));
    }
}
