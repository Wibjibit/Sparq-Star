//! Integration coverage for the Phase 6a `SystemInfo` handler: exercise the
//! real `tokio::process::Command` probe path end-to-end against fabricated
//! fake daemons on disk.
//!
//! Each fake daemon is a tiny POSIX shell script we drop into a tempdir,
//! `chmod +x`, and feed to `probe_all` via its `(slug, path)` signature so
//! the production allow-list stays untouched. The three probe outcomes we
//! care about are:
//!
//!   * happy path — prints an MMDVMHost-style banner → version extracted;
//!   * slow path  — hangs 5 s → wrapped-in-timeout → `"unknown"`;
//!   * missing path — binary never existed → `"unknown"`.

#![cfg(unix)]

use std::fs;
use std::os::unix::fs::PermissionsExt;
use std::path::{Path, PathBuf};

use sparq_helper::commands::system;

fn make_script(dir: &Path, name: &str, body: &str) -> PathBuf {
    let path = dir.join(name);
    fs::write(&path, body).expect("write fake daemon");
    let mut perms = fs::metadata(&path).unwrap().permissions();
    perms.set_mode(0o755);
    fs::set_permissions(&path, perms).unwrap();
    path
}

#[tokio::test(flavor = "current_thread")]
async fn happy_path_extracts_version() {
    let dir = tempfile::tempdir().unwrap();
    let path = make_script(
        dir.path(),
        "MMDVMHost",
        "#!/bin/sh\necho 'MMDVMHost: version 1.4.45'\nexit 0\n",
    );

    let table: Vec<(&str, &str)> = vec![("mmdvmhost", path.to_str().unwrap())];
    let r = system::probe_all(&table).await;
    assert_eq!(
        r.versions.get("mmdvmhost").map(String::as_str),
        Some("1.4.45"),
        "versions: {:?}",
        r.versions
    );
}

#[tokio::test(flavor = "current_thread")]
async fn hanging_binary_times_out_to_unknown() {
    let dir = tempfile::tempdir().unwrap();
    // Sleep longer than the 2 s probe timeout so the kill_on_drop path fires.
    let path = make_script(
        dir.path(),
        "SlowDaemon",
        "#!/bin/sh\nsleep 5\necho 'SlowDaemon: version 9.9.9'\n",
    );

    let start = std::time::Instant::now();
    let table: Vec<(&str, &str)> = vec![("slowd", path.to_str().unwrap())];
    let r = system::probe_all(&table).await;
    let elapsed = start.elapsed();

    assert_eq!(
        r.versions.get("slowd").map(String::as_str),
        Some("unknown"),
        "timed-out probe must record unknown; versions: {:?}",
        r.versions
    );
    assert!(
        elapsed < std::time::Duration::from_secs(4),
        "probe_all took {elapsed:?}; per-probe timeout should fire at ~2s"
    );
}

#[tokio::test(flavor = "current_thread")]
async fn missing_binary_records_unknown() {
    let table: &[(&str, &str)] = &[("ghost", "/definitely/not/a/real/path/GhostDaemon")];
    let r = system::probe_all(table).await;
    assert_eq!(
        r.versions.get("ghost").map(String::as_str),
        Some("unknown"),
    );
}

#[tokio::test(flavor = "current_thread")]
async fn nonzero_exit_records_unknown() {
    let dir = tempfile::tempdir().unwrap();
    let path = make_script(
        dir.path(),
        "AngryDaemon",
        "#!/bin/sh\necho 'bad flag' >&2\nexit 2\n",
    );
    let table: Vec<(&str, &str)> = vec![("angry", path.to_str().unwrap())];
    let r = system::probe_all(&table).await;
    assert_eq!(
        r.versions.get("angry").map(String::as_str),
        Some("unknown"),
    );
}

#[tokio::test(flavor = "current_thread")]
async fn unparseable_output_records_unknown() {
    let dir = tempfile::tempdir().unwrap();
    let path = make_script(
        dir.path(),
        "QuietDaemon",
        "#!/bin/sh\necho 'hello there no numbers at all'\n",
    );
    let table: Vec<(&str, &str)> = vec![("quiet", path.to_str().unwrap())];
    let r = system::probe_all(&table).await;
    assert_eq!(
        r.versions.get("quiet").map(String::as_str),
        Some("unknown"),
    );
}

#[tokio::test(flavor = "current_thread")]
async fn mixed_batch_keeps_per_daemon_outcomes() {
    let dir = tempfile::tempdir().unwrap();
    let ok_path = make_script(
        dir.path(),
        "GoodDaemon",
        "#!/bin/sh\necho 'GoodDaemon 1.2.3-beta'\n",
    );
    let ymd_path = make_script(
        dir.path(),
        "DateDaemon",
        "#!/bin/sh\necho 'DateDaemon 20240115'\n",
    );

    let table: Vec<(&str, &str)> = vec![
        ("good", ok_path.to_str().unwrap()),
        ("date", ymd_path.to_str().unwrap()),
        ("ghost", "/no/such/path/Missing"),
    ];
    let r = system::probe_all(&table).await;

    assert_eq!(r.versions.get("good").map(String::as_str), Some("1.2.3-beta"));
    assert_eq!(r.versions.get("date").map(String::as_str), Some("20240115"));
    assert_eq!(r.versions.get("ghost").map(String::as_str), Some("unknown"));
}

#[tokio::test(flavor = "current_thread")]
async fn system_info_never_fails_against_empty_filesystem() {
    // Production entry point — installed binaries don't exist under CI's
    // filesystem but the call must still return a stable shape with every
    // allow-listed slug present and set to "unknown".
    let r = system::system_info().await;
    assert_eq!(r.versions.len(), system::ALLOWED_DAEMONS.len());
    for (slug, _) in system::ALLOWED_DAEMONS {
        assert!(
            r.versions.contains_key(*slug),
            "slug {slug} missing from system_info result",
        );
    }
}
