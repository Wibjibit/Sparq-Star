//! Phase 1 bootprep stub.
//!
//! Full behaviour (firstboot FS expand, GPIO modem reset, NetworkManager WiFi
//! seed) lands in Phase 6. For now this just drops the sentinel file so the
//! systemd oneshot's `ConditionPathExists=!/var/lib/sparq/.bootprepped` guard
//! flips on the first run and the unit stays green on every subsequent boot.

use std::fs;
use std::io;
use std::path::{Path, PathBuf};

#[cfg(unix)]
use std::os::unix::fs::PermissionsExt;

const STATE_DIR: &str = "/var/lib/sparq";
const SENTINEL_NAME: &str = ".bootprepped";

/// Run the Phase 1 stub against the default state dir and return an exit code.
pub fn run_stub() -> i32 {
    eprintln!("sparq-helper: bootprep stub — nothing to do in Phase 1");
    match write_sentinel(Path::new(STATE_DIR)) {
        Ok(_) => 0,
        Err(e) => {
            eprintln!("sparq-helper: bootprep failed to write sentinel: {e}");
            1
        }
    }
}

/// Ensure `dir` exists and write an empty sentinel file inside it.
///
/// Mode setting is best-effort: on dev environments (WSL, containers) the
/// caller may not have permission to chmod — that's fine, this is a gate, not
/// a security boundary.
pub fn write_sentinel(dir: &Path) -> io::Result<PathBuf> {
    match fs::create_dir_all(dir) {
        Ok(()) => {}
        Err(e) if e.kind() == io::ErrorKind::AlreadyExists => {}
        Err(e) => return Err(e),
    }

    #[cfg(unix)]
    {
        // Best-effort: 0750 on the state dir. Ignore failures.
        let _ = fs::set_permissions(dir, fs::Permissions::from_mode(0o750));
    }

    let sentinel = dir.join(SENTINEL_NAME);
    {
        let _f = fs::OpenOptions::new()
            .write(true)
            .create(true)
            .truncate(false)
            .open(&sentinel)?;
    }

    #[cfg(unix)]
    {
        let _ = fs::set_permissions(&sentinel, fs::Permissions::from_mode(0o644));
    }

    Ok(sentinel)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn write_sentinel_creates_file() {
        let tmp = tempfile::tempdir().expect("tempdir");
        let path = write_sentinel(tmp.path()).expect("write_sentinel");
        assert!(path.exists(), "sentinel should exist at {path:?}");
        assert_eq!(path.file_name().unwrap(), ".bootprepped");

        let meta = fs::metadata(&path).expect("metadata");
        assert!(meta.is_file());
        assert_eq!(meta.len(), 0, "sentinel should be empty");
    }

    #[test]
    fn write_sentinel_is_idempotent() {
        let tmp = tempfile::tempdir().expect("tempdir");
        let first = write_sentinel(tmp.path()).expect("first");
        let second = write_sentinel(tmp.path()).expect("second");
        assert_eq!(first, second);
        assert!(second.exists());
    }
}
