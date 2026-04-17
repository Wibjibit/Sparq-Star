//! `sparq-helper` binary entry point.
//!
//! Tokio single-threaded runtime, Unix-domain socket, closed command enum.
//! Signal handling (SIGINT + SIGTERM on unix, Ctrl-C everywhere) flips a
//! `Notify` the accept loop is watching, so the listener closes cleanly.

use std::path::PathBuf;
use std::process::ExitCode;
use std::sync::Arc;

use anyhow::{Context, Result};
use tokio::sync::Notify;

use sparq_helper::{bootprep, serve, SocketConfig};

const DEFAULT_SOCKET_PATH: &str = "/run/sparq/helper.sock";

/// Parsed top-level invocation mode. `--bootprep` and `--socket` are mutually
/// exclusive because the oneshot bootprep unit and the socket-activated daemon
/// are different systemd units with different lifecycles.
#[derive(Debug)]
enum Mode {
    Serve(SocketConfig),
    Bootprep,
}

/// Hand-rolled argv parser to avoid dragging in `clap` for a couple of flags.
/// Accepts `--socket /path`, `--socket=/path`, or `--bootprep`. Any other arg
/// is rejected. `--bootprep` is mutually exclusive with `--socket`.
fn parse_args<I: IntoIterator<Item = String>>(iter: I) -> Result<Mode> {
    let mut socket: Option<PathBuf> = None;
    let mut bootprep = false;
    let mut args = iter.into_iter().skip(1);

    while let Some(arg) = args.next() {
        match arg.as_str() {
            "--help" | "-h" => {
                print_usage();
                std::process::exit(0);
            }
            "--bootprep" => {
                bootprep = true;
            }
            "--socket" => {
                let v = args.next().context("--socket requires a value")?;
                socket = Some(PathBuf::from(v));
            }
            s if s.starts_with("--socket=") => {
                let v = s.trim_start_matches("--socket=");
                socket = Some(PathBuf::from(v));
            }
            other => anyhow::bail!("unknown argument: {other}"),
        }
    }

    if bootprep && socket.is_some() {
        anyhow::bail!("--bootprep and --socket are mutually exclusive");
    }

    if bootprep {
        return Ok(Mode::Bootprep);
    }

    Ok(Mode::Serve(SocketConfig {
        socket_path: socket.unwrap_or_else(|| PathBuf::from(DEFAULT_SOCKET_PATH)),
    }))
}

fn print_usage() {
    eprintln!("sparq-helper [--socket <path> | --bootprep]");
    eprintln!();
    eprintln!("  --socket <path>   UDS path to listen on (default: {DEFAULT_SOCKET_PATH})");
    eprintln!("  --bootprep        Run firstboot preparation (oneshot) and exit");
}

#[tokio::main(flavor = "current_thread")]
async fn main() -> ExitCode {
    let mode = match parse_args(std::env::args().collect::<Vec<_>>()) {
        Ok(m) => m,
        Err(e) => {
            eprintln!(
                r#"{{"event":"arg_error","error":"{}"}}"#,
                e.to_string().replace('"', "\\\"")
            );
            print_usage();
            return ExitCode::from(2);
        }
    };

    let cfg = match mode {
        Mode::Bootprep => {
            let code = bootprep::run_stub();
            return ExitCode::from(code as u8);
        }
        Mode::Serve(cfg) => cfg,
    };

    let shutdown = Arc::new(Notify::new());
    spawn_signal_handler(Arc::clone(&shutdown));

    eprintln!(
        r#"{{"event":"startup","socket":"{}"}}"#,
        cfg.socket_path.display()
    );

    match serve(cfg, shutdown).await {
        Ok(()) => ExitCode::SUCCESS,
        Err(e) => {
            eprintln!(
                r#"{{"event":"fatal","error":"{}"}}"#,
                e.to_string().replace('"', "\\\"")
            );
            ExitCode::from(1)
        }
    }
}

#[cfg(unix)]
fn spawn_signal_handler(shutdown: Arc<Notify>) {
    tokio::spawn(async move {
        use tokio::signal::unix::{signal, SignalKind};

        // If signal wiring itself fails there's nothing sensible we can do —
        // the process will still exit on Ctrl-C via the default handler.
        let mut term = match signal(SignalKind::terminate()) {
            Ok(s) => s,
            Err(_) => return,
        };
        let mut int = match signal(SignalKind::interrupt()) {
            Ok(s) => s,
            Err(_) => return,
        };

        tokio::select! {
            _ = term.recv() => {}
            _ = int.recv() => {}
        }
        shutdown.notify_waiters();
    });
}

#[cfg(not(unix))]
fn spawn_signal_handler(shutdown: Arc<Notify>) {
    tokio::spawn(async move {
        let _ = tokio::signal::ctrl_c().await;
        shutdown.notify_waiters();
    });
}

#[cfg(test)]
mod tests {
    use super::*;

    fn expect_serve(mode: Mode) -> SocketConfig {
        match mode {
            Mode::Serve(cfg) => cfg,
            Mode::Bootprep => panic!("expected Serve, got Bootprep"),
        }
    }

    #[test]
    fn default_socket_path() {
        let cfg = expect_serve(parse_args(vec!["sparq-helper".to_string()]).unwrap());
        assert_eq!(cfg.socket_path, PathBuf::from(DEFAULT_SOCKET_PATH));
    }

    #[test]
    fn space_separated_socket_arg() {
        let cfg = expect_serve(
            parse_args(vec![
                "sparq-helper".to_string(),
                "--socket".to_string(),
                "/tmp/x.sock".to_string(),
            ])
            .unwrap(),
        );
        assert_eq!(cfg.socket_path, PathBuf::from("/tmp/x.sock"));
    }

    #[test]
    fn equals_socket_arg() {
        let cfg = expect_serve(
            parse_args(vec![
                "sparq-helper".to_string(),
                "--socket=/tmp/y.sock".to_string(),
            ])
            .unwrap(),
        );
        assert_eq!(cfg.socket_path, PathBuf::from("/tmp/y.sock"));
    }

    #[test]
    fn unknown_arg_errors() {
        let err = parse_args(vec![
            "sparq-helper".to_string(),
            "--bogus".to_string(),
        ]);
        assert!(err.is_err());
    }

    #[test]
    fn bootprep_flag_selects_bootprep_mode() {
        let mode = parse_args(vec![
            "sparq-helper".to_string(),
            "--bootprep".to_string(),
        ])
        .unwrap();
        assert!(matches!(mode, Mode::Bootprep), "expected Bootprep, got {mode:?}");
    }

    #[test]
    fn bootprep_and_socket_mutually_exclusive() {
        let err = parse_args(vec![
            "sparq-helper".to_string(),
            "--bootprep".to_string(),
            "--socket=/tmp/z.sock".to_string(),
        ]);
        assert!(err.is_err(), "expected mutual-exclusion error");
    }
}
