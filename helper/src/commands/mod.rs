//! Dispatcher. The exhaustive `match` here is the privilege firewall — adding
//! a variant to [`crate::protocol::Command`] without handling it is a compile
//! error, so there is no code path that reaches a privileged action without
//! an explicit, reviewed arm.

pub mod config;
pub mod config_paths;
pub mod dstar_remote;
pub mod hostlists;
pub mod mode_flag;
pub mod mode_switch;
pub mod ping;
pub mod remote_command;
pub mod system;

use crate::protocol::{Command, Response};

/// Dispatch one decoded command to its handler and produce the response to
/// send back on the wire.
///
/// Most handlers are synchronous; `system_info` is async because it spawns
/// child processes via `tokio::process::Command` with per-probe timeouts.
/// Making the dispatcher itself async keeps the caller shape the same for
/// all variants (no `block_on` gymnastics) and deadlock-free on Tokio's
/// single-threaded runtime.
pub async fn dispatch(cmd: Command) -> Response {
    let id = cmd.id();
    match cmd {
        Command::Ping { id } => ping::handle(id),
        Command::ConfigWrite { id, args } => config::handle(id, args),
        Command::HostlistsRefresh { id, args } => hostlists::handle(id, args),
        Command::ModemRemoteCommand { id, args } => remote_command::handle(id, args),
        Command::ModeSwitch { id, args } => mode_switch::handle(id, args),
        Command::ModeFlagSet { id, args } => mode_flag::handle(id, args),
        Command::SystemInfo { id } => system::handle(id).await,

        Command::DaemonControl { .. }
        | Command::DaemonKill { .. }
        | Command::DaemonStatusAll { .. }
        | Command::ConfigRead { .. }
        | Command::SystemReboot { .. }
        | Command::SystemShutdown { .. }
        | Command::SystemSetTimezone { .. }
        | Command::WifiScan { .. }
        | Command::WifiConnect { .. }
        | Command::WifiStatus { .. }
        | Command::NetworkReload { .. }
        | Command::UpdateCheck { .. }
        | Command::UpdateApply { .. }
        | Command::FirewallSet { .. }
        | Command::RfSet { .. }
        | Command::UpdateChannelSet { .. }
        | Command::ModemDetect { .. }
        | Command::ModemFlash { .. }
        | Command::BackupExport { .. }
        | Command::BackupImport { .. }
        | Command::FactoryReset { .. }
        | Command::FeatureFlagSet { .. }
        | Command::DiagnosticsRun { .. }
        | Command::CalibrationStart { .. }
        | Command::CalibrationStop { .. }
        | Command::AdminPasswordSet { .. } => Response::err(id, "unimplemented"),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn ping_dispatch_ok() {
        let resp = dispatch(Command::Ping { id: 42 }).await;
        assert!(resp.is_ok());
        let s = serde_json::to_string(&resp).unwrap();
        assert_eq!(s, r#"{"ok":true,"id":42}"#);
    }

    #[tokio::test]
    async fn stub_dispatch_unimplemented() {
        let resp = dispatch(Command::WifiScan { id: 5 }).await;
        assert!(!resp.is_ok());
        let s = serde_json::to_string(&resp).unwrap();
        assert_eq!(s, r#"{"ok":false,"id":5,"error":"unimplemented"}"#);
    }
}
