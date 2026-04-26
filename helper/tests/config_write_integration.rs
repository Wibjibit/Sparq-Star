//! Integration coverage for the `ConfigWrite` handler. We drive it through
//! the crate's public surface (`commands::config::handle_with_runtime`) rather
//! than the UDS, because the socket loop itself has no knob for redirecting
//! `/etc` to a tempdir — that's deliberate, those paths are part of the
//! privilege contract. `tests/roundtrip.rs` already proves the socket layer.

#![cfg(unix)]

use std::fs;

use sparq_helper::commands::config::{handle_with_runtime, ConfigRuntime};
use sparq_helper::protocol::{ConfigWriteArgs, ConfigWriteEntry};
use tempfile::tempdir;

#[test]
fn two_file_cascade_commits_and_audits() {
    let dir = tempdir().expect("tempdir");
    let audit = dir.path().join("audit.log");
    let rt = ConfigRuntime {
        path_root: Some(dir.path().to_path_buf()),
        audit_log: Some(audit.clone()),
        skip_restart: true,
    };

    let args = ConfigWriteArgs {
        writes: vec![
            ConfigWriteEntry {
                target: "mmdvmhost".into(),
                ini: "[General]\nCallsign=W1AW\nDuplex=1\n".into(),
                restart: "daemon".into(),
            },
            ConfigWriteEntry {
                target: "dmrgateway".into(),
                ini: "[General]\nID=1\n".into(),
                restart: "daemon".into(),
            },
        ],
        request_id: "itest-req-1".into(),
    };

    let resp = handle_with_runtime(42, args, &rt);
    assert!(resp.is_ok(), "expected success, got {:?}", resp);

    let a = fs::read_to_string(dir.path().join("mmdvmhost")).unwrap();
    let b = fs::read_to_string(dir.path().join("dmrgateway")).unwrap();
    assert!(a.contains("Callsign=W1AW"));
    assert!(b.contains("ID=1"));

    let lines: Vec<String> = fs::read_to_string(&audit)
        .unwrap()
        .lines()
        .map(str::to_string)
        .collect();
    assert_eq!(lines.len(), 2);
    for l in &lines {
        assert!(l.contains("\"cmd\":\"ConfigWrite\""));
        assert!(l.contains("itest-req-1"));
        assert!(l.contains("\"ini_hash_before\""));
        assert!(l.contains("\"ini_hash_after\""));
    }
}

#[test]
fn unknown_target_rejects_whole_request_no_side_effects() {
    let dir = tempdir().unwrap();
    let audit = dir.path().join("audit.log");
    let rt = ConfigRuntime {
        path_root: Some(dir.path().to_path_buf()),
        audit_log: Some(audit.clone()),
        skip_restart: true,
    };

    let args = ConfigWriteArgs {
        writes: vec![
            ConfigWriteEntry {
                target: "mmdvmhost".into(),
                ini: "[General]\nCallsign=W1AW\n".into(),
                restart: "none".into(),
            },
            ConfigWriteEntry {
                target: "evil-target".into(),
                ini: "[X]\nA=B\n".into(),
                restart: "none".into(),
            },
        ],
        request_id: "r".into(),
    };
    let resp = handle_with_runtime(1, args, &rt);
    assert!(!resp.is_ok());

    assert!(!dir.path().join("mmdvmhost").exists());
    assert!(!audit.exists());
}

#[test]
fn malformed_ini_rejected() {
    let dir = tempdir().unwrap();
    let audit = dir.path().join("audit.log");
    let rt = ConfigRuntime {
        path_root: Some(dir.path().to_path_buf()),
        audit_log: Some(audit),
        skip_restart: true,
    };
    let args = ConfigWriteArgs {
        writes: vec![ConfigWriteEntry {
            target: "mmdvmhost".into(),
            ini: "this line is not a section or key=value\n".into(),
            restart: "none".into(),
        }],
        request_id: "r".into(),
    };
    let resp = handle_with_runtime(1, args, &rt);
    assert!(!resp.is_ok());
    assert!(!dir.path().join("mmdvmhost").exists());
}
