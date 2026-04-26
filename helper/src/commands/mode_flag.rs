//! `mode_flag_set` handler — atomic touch / delete of allow-listed
//! mode-enablement flag files.
//!
//! The closed [`ModeFlag`] enum is the only way a caller can name a flag; no
//! arbitrary path string ever crosses the socket. Create-when-missing is done
//! via `OpenOptions::create(true).write(true)`; delete is `remove_file` with
//! "already absent" treated as success so the operation is idempotent (the
//! legacy pair was `sudo touch ...` / `sudo rm -rf ...`).
//!
//! Parent directory creation is limited to the fixed prefix (`/etc`) — which
//! already exists on any Pi — so we do not call `create_dir_all` here; a
//! missing `/etc` would indicate something much worse than a flag-file toggle
//! could fix.

use std::fs;
use std::io::ErrorKind;
use std::path::{Path, PathBuf};

use serde_json::json;

use crate::protocol::{ModeFlagSetArgs, Response};

/// Behavioural overrides for tests. Production code always uses `Default`,
/// which routes to real `/etc`.
#[derive(Debug, Clone, Default)]
pub struct ModeFlagRuntime {
    /// Optional alternative root; when set, the resolved flag path is rebound
    /// so `/etc/.dmr-BM_disabled` becomes `<root>/.dmr-BM_disabled` for tests.
    pub path_root: Option<PathBuf>,
}

/// Socket-facing entry point.
pub fn handle(id: u64, args: ModeFlagSetArgs) -> Response {
    handle_with_runtime(id, args, &ModeFlagRuntime::default())
}

pub fn handle_with_runtime(id: u64, args: ModeFlagSetArgs, rt: &ModeFlagRuntime) -> Response {
    match process(args, rt) {
        Ok(payload) => Response::ok_with_result(id, payload),
        Err(e) => Response::err(id, e),
    }
}

fn process(args: ModeFlagSetArgs, rt: &ModeFlagRuntime) -> Result<serde_json::Value, String> {
    let canonical = args.flag.filesystem_path();
    let path = resolve(&canonical, rt);

    if args.value {
        touch(&path).map_err(|e| format!("touch {}: {e}", path.display()))?;
    } else {
        remove(&path).map_err(|e| format!("remove {}: {e}", path.display()))?;
    }

    let present = path.exists();
    Ok(json!({
        "path": canonical,
        "present": present,
    }))
}

fn resolve(canonical: &str, rt: &ModeFlagRuntime) -> PathBuf {
    match &rt.path_root {
        Some(root) => {
            // Canonical paths always start with "/etc/"; rebase onto the root.
            let tail = canonical.trim_start_matches("/etc/");
            root.join(tail)
        }
        None => PathBuf::from(canonical),
    }
}

fn touch(path: &Path) -> std::io::Result<()> {
    // Create-if-missing; if it already exists we leave mtime alone (legacy
    // `touch` updates mtime, but no downstream consumer keys off it).
    if path.exists() {
        return Ok(());
    }
    if let Some(parent) = path.parent() {
        if !parent.as_os_str().is_empty() && !parent.exists() {
            // Only create synthetic roots in tests; production `/etc` is
            // always present. Tests exercise this via `path_root`.
            fs::create_dir_all(parent)?;
        }
    }
    fs::OpenOptions::new()
        .create_new(true)
        .write(true)
        .open(path)?;
    Ok(())
}

fn remove(path: &Path) -> std::io::Result<()> {
    match fs::remove_file(path) {
        Ok(()) => Ok(()),
        Err(e) if e.kind() == ErrorKind::NotFound => Ok(()),
        Err(e) => Err(e),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::protocol::{DmrNetworkId, ModeFlag, ModeSlug};
    use tempfile::tempdir;

    fn rt_for(dir: &Path) -> ModeFlagRuntime {
        ModeFlagRuntime { path_root: Some(dir.to_path_buf()) }
    }

    #[test]
    fn touch_creates_dmr_net_flag() {
        let dir = tempdir().unwrap();
        let rt = rt_for(dir.path());
        let args = ModeFlagSetArgs {
            flag: ModeFlag::DmrNetDisabled(DmrNetworkId::new("BM").unwrap()),
            value: true,
        };
        let r = handle_with_runtime(1, args, &rt);
        assert!(r.is_ok(), "{:?}", r);
        assert!(dir.path().join(".dmr-BM_disabled").exists());
    }

    #[test]
    fn remove_is_idempotent() {
        let dir = tempdir().unwrap();
        let rt = rt_for(dir.path());
        // Remove when absent — should succeed.
        let args = ModeFlagSetArgs {
            flag: ModeFlag::DmrNetDisabled(DmrNetworkId::new("TGIF").unwrap()),
            value: false,
        };
        let r = handle_with_runtime(2, args, &rt);
        assert!(r.is_ok());
    }

    #[test]
    fn toggle_cycle_works() {
        let dir = tempdir().unwrap();
        let rt = rt_for(dir.path());
        let flag = ModeFlag::DmrNetDisabled(DmrNetworkId::new("FreeDMR").unwrap());

        // Create.
        assert!(
            handle_with_runtime(
                1,
                ModeFlagSetArgs { flag: flag.clone(), value: true },
                &rt,
            )
            .is_ok()
        );
        assert!(dir.path().join(".dmr-FreeDMR_disabled").exists());

        // Delete.
        assert!(
            handle_with_runtime(
                2,
                ModeFlagSetArgs { flag: flag.clone(), value: false },
                &rt,
            )
            .is_ok()
        );
        assert!(!dir.path().join(".dmr-FreeDMR_disabled").exists());
    }

    #[test]
    fn mode_paused_flag_path() {
        let dir = tempdir().unwrap();
        let rt = rt_for(dir.path());
        let args = ModeFlagSetArgs {
            flag: ModeFlag::ModePaused(ModeSlug::DStar),
            value: true,
        };
        assert!(handle_with_runtime(1, args, &rt).is_ok());
        assert!(dir.path().join("d-star_paused").exists());
    }

    #[test]
    fn dstar_radio_mmdvmhost_flag() {
        let dir = tempdir().unwrap();
        let rt = rt_for(dir.path());
        let args = ModeFlagSetArgs {
            flag: ModeFlag::DstarRadioMmdvmhost,
            value: true,
        };
        assert!(handle_with_runtime(1, args, &rt).is_ok());
        assert!(dir.path().join("dstar-radio.mmdvmhost").exists());
    }
}
