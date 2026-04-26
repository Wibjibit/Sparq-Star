//! Unix-domain-socket listener + per-connection loop.
//!
//! Framing: line-delimited JSON. One request per line, one response per line.
//! Malformed lines produce a structured error response with id 0 rather than
//! closing the connection — a single bad line should not evict an otherwise
//! healthy client. The connection ends when the peer half-closes.
//!
//! Tokio's single-thread (`current_thread`) runtime is the intended host.
//!
//! The module splits cleanly on `cfg(unix)`: the production listener lives in
//! `unix_impl`, and non-unix targets fall through to a stub that errors at
//! `serve()` time. Dead-code warnings are gated per-target so `clippy -D
//! warnings` passes on both Linux and Windows.

use std::io;
use std::path::PathBuf;
use std::sync::Arc;

use tokio::sync::Notify;

/// Parameters for a single server invocation.
#[derive(Debug, Clone)]
pub struct SocketConfig {
    pub socket_path: PathBuf,
}

impl SocketConfig {
    pub fn new(socket_path: impl Into<PathBuf>) -> Self {
        Self { socket_path: socket_path.into() }
    }
}

/// Run the helper until `shutdown` is notified or the process is signalled.
///
/// The caller is responsible for signal wiring; the function itself only
/// watches the provided `Notify`.
#[cfg(unix)]
pub async fn serve(cfg: SocketConfig, shutdown: Arc<Notify>) -> io::Result<()> {
    unix_impl::serve(cfg, shutdown).await
}

#[cfg(not(unix))]
pub async fn serve(_cfg: SocketConfig, _shutdown: Arc<Notify>) -> io::Result<()> {
    Err(io::Error::new(
        io::ErrorKind::Unsupported,
        "sparq-helper requires a Unix-like platform for UDS",
    ))
}

#[cfg(unix)]
mod unix_impl {
    use std::io;
    use std::path::Path;
    use std::sync::Arc;

    use tokio::io::{AsyncBufReadExt, AsyncWriteExt, BufReader};
    use tokio::net::{UnixListener, UnixStream};
    use tokio::sync::Notify;

    use super::SocketConfig;
    use crate::audit;
    use crate::commands;
    use crate::protocol::{Command, Response};

    pub async fn serve(cfg: SocketConfig, shutdown: Arc<Notify>) -> io::Result<()> {
        prepare_socket_parent(&cfg.socket_path)?;

        // Remove any stale socket file from a previous crash.
        match std::fs::remove_file(&cfg.socket_path) {
            Ok(()) => {}
            Err(e) if e.kind() == io::ErrorKind::NotFound => {}
            Err(e) => return Err(e),
        }

        let listener = UnixListener::bind(&cfg.socket_path)?;
        apply_socket_permissions(&cfg.socket_path);

        loop {
            tokio::select! {
                biased;
                () = shutdown.notified() => {
                    eprintln!(
                        r#"{{"event":"shutdown","socket":"{}"}}"#,
                        cfg.socket_path.display()
                    );
                    break;
                }
                accepted = listener.accept() => {
                    match accepted {
                        Ok((stream, _addr)) => {
                            tokio::spawn(async move {
                                if let Err(e) = handle_connection(stream).await {
                                    eprintln!(
                                        r#"{{"event":"conn_error","error":"{}"}}"#,
                                        escape_json(&e.to_string())
                                    );
                                }
                            });
                        }
                        Err(e) => {
                            eprintln!(
                                r#"{{"event":"accept_error","error":"{}"}}"#,
                                escape_json(&e.to_string())
                            );
                        }
                    }
                }
            }
        }

        // Best-effort cleanup. Ignored errors are fine — systemd will unlink
        // on socket-unit teardown anyway.
        let _ = std::fs::remove_file(&cfg.socket_path);
        Ok(())
    }

    async fn handle_connection(stream: UnixStream) -> io::Result<()> {
        let (read_half, mut write_half) = stream.into_split();
        let mut reader = BufReader::new(read_half);
        let mut line = String::new();

        loop {
            line.clear();
            let n = reader.read_line(&mut line).await?;
            if n == 0 {
                // Peer closed.
                return Ok(());
            }

            let trimmed = line.trim_end_matches(['\r', '\n']);
            if trimmed.is_empty() {
                continue;
            }

            let response = match serde_json::from_str::<Command>(trimmed) {
                Ok(cmd) => {
                    let resp = commands::dispatch(cmd.clone()).await;
                    let err_text = match &resp {
                        Response::Ok { .. } | Response::OkWithResult { .. } => None,
                        Response::Err { error, .. } => Some(error.as_str()),
                    };
                    audit::log(cmd.name(), cmd.id(), resp.is_ok(), err_text);
                    resp
                }
                Err(e) => {
                    let resp = Response::err(0, format!("malformed_request: {e}"));
                    audit::log("unknown", 0, false, Some("malformed_request"));
                    resp
                }
            };

            write_response(&mut write_half, &response).await?;
        }
    }

    async fn write_response<W: AsyncWriteExt + Unpin>(
        writer: &mut W,
        resp: &Response,
    ) -> io::Result<()> {
        let mut bytes = serde_json::to_vec(resp)
            .map_err(|e| io::Error::new(io::ErrorKind::InvalidData, e))?;
        bytes.push(b'\n');
        writer.write_all(&bytes).await?;
        writer.flush().await?;
        Ok(())
    }

    fn prepare_socket_parent(socket_path: &Path) -> io::Result<()> {
        use std::os::unix::fs::PermissionsExt;
        let Some(parent) = socket_path.parent() else {
            return Ok(());
        };
        if parent.as_os_str().is_empty() {
            return Ok(());
        }
        std::fs::create_dir_all(parent)?;
        let mut perms = std::fs::metadata(parent)?.permissions();
        perms.set_mode(0o755);
        // Best effort: the path may be root-owned during dev.
        let _ = std::fs::set_permissions(parent, perms);
        Ok(())
    }

    /// Apply 0660 + `root:sparq` to the socket itself where possible.
    ///
    /// In production, `sparq-helper.socket` (owned by Agent D) is the source
    /// of truth for these bits. We do best-effort here so a non-systemd dev
    /// run still gets a sensibly-permissioned socket; failures are silent
    /// because tempdir tests, unknown groups, etc. all hit this path.
    fn apply_socket_permissions(path: &Path) {
        use std::os::unix::fs::PermissionsExt;
        if let Ok(meta) = std::fs::metadata(path) {
            let mut perms = meta.permissions();
            perms.set_mode(0o660);
            let _ = std::fs::set_permissions(path, perms);
        }
        if let Some(gid) = lookup_sparq_gid() {
            let _ = nix::unistd::chown(path, None, Some(gid));
        }
    }

    fn lookup_sparq_gid() -> Option<nix::unistd::Gid> {
        use nix::unistd::Group;
        match Group::from_name("sparq") {
            Ok(Some(g)) => Some(g.gid),
            _ => None,
        }
    }

    fn escape_json(s: &str) -> String {
        let mut out = String::with_capacity(s.len());
        for c in s.chars() {
            match c {
                '"' => out.push_str("\\\""),
                '\\' => out.push_str("\\\\"),
                '\n' => out.push_str("\\n"),
                '\r' => out.push_str("\\r"),
                '\t' => out.push_str("\\t"),
                c if (c as u32) < 0x20 => {
                    out.push_str(&format!("\\u{:04x}", c as u32));
                }
                c => out.push(c),
            }
        }
        out
    }
}
