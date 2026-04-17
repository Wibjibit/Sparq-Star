//! Dispatcher. The exhaustive `match` here is the privilege firewall — adding
//! a variant to [`crate::protocol::Command`] without handling it is a compile
//! error, so there is no code path that reaches a privileged action without
//! an explicit, reviewed arm.

pub mod ping;

use crate::protocol::{Command, Response};

/// Dispatch one decoded command to its handler and produce the response to
/// send back on the wire.
///
/// Phase 1 only wires `Ping`; every other variant returns a structured
/// `unimplemented` error so the web layer can exercise the socket surface
/// end-to-end without us having committed to a privileged implementation yet.
pub fn dispatch(cmd: Command) -> Response {
    let id = cmd.id();
    match cmd {
        Command::Ping { id } => ping::handle(id),

        Command::DaemonControl { .. }
        | Command::DaemonKill { .. }
        | Command::DaemonStatusAll { .. }
        | Command::ConfigRead { .. }
        | Command::ConfigWrite { .. }
        | Command::SystemInfo { .. }
        | Command::SystemReboot { .. }
        | Command::SystemShutdown { .. }
        | Command::SystemSetTimezone { .. }
        | Command::WifiScan { .. }
        | Command::WifiConnect { .. }
        | Command::WifiStatus { .. }
        | Command::NetworkReload { .. }
        | Command::UpdateCheck { .. }
        | Command::UpdateApply { .. }
        | Command::HostlistsRefresh { .. }
        | Command::FirewallSet { .. }
        | Command::RfSet { .. }
        | Command::UpdateChannelSet { .. }
        | Command::ModemDetect { .. }
        | Command::ModemFlash { .. }
        | Command::ModemRemoteCommand { .. }
        | Command::ModeSwitch { .. }
        | Command::BackupExport { .. }
        | Command::BackupImport { .. }
        | Command::FactoryReset { .. }
        | Command::ModeFlagSet { .. }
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

    #[test]
    fn ping_dispatch_ok() {
        let resp = dispatch(Command::Ping { id: 42 });
        assert!(resp.is_ok());
        let s = serde_json::to_string(&resp).unwrap();
        assert_eq!(s, r#"{"ok":true,"id":42}"#);
    }

    #[test]
    fn stub_dispatch_unimplemented() {
        let resp = dispatch(Command::WifiScan { id: 5 });
        assert!(!resp.is_ok());
        let s = serde_json::to_string(&resp).unwrap();
        assert_eq!(s, r#"{"ok":false,"id":5,"error":"unimplemented"}"#);
    }
}
