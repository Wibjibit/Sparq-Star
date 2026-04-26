//! `mode_switch` handler — ask MMDVMHost to switch its current mode via
//! RemoteCommand UDP (`mode <slug>`).
//!
//! Scope is narrow by design: the typed request carries a [`ModeSlug`] and
//! MMDVMHost's `[Remote Control] Port`, and we send one datagram. The
//! **Enable=1/0** INI toggles and the matching daemon restarts live in
//! `ConfigWrite` (Phase 4) with `restart=group` for MMDVMHost — so a proper
//! UX-driven mode change is a paired `ConfigWrite` (INI) plus `ModeSwitch`
//! (live UDP), both of which flow through their own audit lines.
//!
//! Reuses [`remote_command::handle`] under the hood so we get the exact same
//! verb rendering, port validation, and allow-list enforcement.

use crate::protocol::{DaemonSlug, ModeSwitchArgs, RcArgs, RcVerb, Response};

use super::remote_command;

/// Socket-facing entry point.
pub fn handle(id: u64, args: ModeSwitchArgs) -> Response {
    let rc = RcArgs {
        daemon: DaemonSlug::Mmdvmhost,
        port: args.mmdvmhost_port,
        verb: RcVerb::MmdvmMode(args.mode),
        address: args.address,
    };
    match remote_command::handle(id, rc) {
        Response::Ok { .. } => {
            // Preserve the id-correlation but re-wrap the payload so the
            // ModeSwitch response shape is distinct from a raw RemoteCommand.
            Response::ok_with_result(
                id,
                serde_json::json!({ "switched_to": args.mode.wire_token() }),
            )
        }
        Response::OkWithResult { id, .. } => Response::ok_with_result(
            id,
            serde_json::json!({ "switched_to": args.mode.wire_token() }),
        ),
        Response::Err { id, error, .. } => Response::err(id, error),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::protocol::ModeSlug;

    #[test]
    fn rejects_zero_port() {
        let r = handle(
            1,
            ModeSwitchArgs {
                mode: ModeSlug::Dmr,
                mmdvmhost_port: 0,
                address: None,
            },
        );
        assert!(!r.is_ok());
    }
}
