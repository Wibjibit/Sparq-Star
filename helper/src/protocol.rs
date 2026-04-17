//! Wire protocol: closed `Command` enum and matching `Response` enum.
//!
//! The enum itself is the privilege firewall: every variant must be handled in
//! the dispatcher's exhaustive `match`, so "forgot to authorise a command" is
//! a compile error instead of a shell escape. Only `Ping` is implemented in
//! Phase 1; the rest exist to lock the wire shape.

use serde::{Deserialize, Serialize};
use thiserror::Error;

/// One request frame decoded from the socket.
#[derive(Debug, Clone, Deserialize)]
#[serde(tag = "cmd", rename_all = "snake_case")]
pub enum Command {
    // Phase 1 — only variant with behaviour.
    Ping {
        id: u64,
    },

    // 1. Daemon lifecycle
    DaemonControl {
        id: u64,
    },
    DaemonKill {
        id: u64,
    },
    DaemonStatusAll {
        id: u64,
    },

    // 2. Config
    ConfigRead {
        id: u64,
    },
    ConfigWrite {
        id: u64,
    },

    // 3. System power / time
    SystemInfo {
        id: u64,
    },
    SystemReboot {
        id: u64,
    },
    SystemShutdown {
        id: u64,
    },
    SystemSetTimezone {
        id: u64,
    },

    // 4. Network
    WifiScan {
        id: u64,
    },
    WifiConnect {
        id: u64,
    },
    WifiStatus {
        id: u64,
    },
    NetworkReload {
        id: u64,
    },

    // 5. Updates & hostlists
    UpdateCheck {
        id: u64,
    },
    UpdateApply {
        id: u64,
    },
    HostlistsRefresh {
        id: u64,
    },

    // 7. System-manager flags
    FirewallSet {
        id: u64,
    },
    RfSet {
        id: u64,
    },
    UpdateChannelSet {
        id: u64,
    },

    // 8. Modem
    ModemDetect {
        id: u64,
    },
    ModemFlash {
        id: u64,
    },
    ModemRemoteCommand {
        id: u64,
    },
    ModeSwitch {
        id: u64,
    },

    // 9. Backup / restore / reset
    BackupExport {
        id: u64,
    },
    BackupImport {
        id: u64,
    },
    FactoryReset {
        id: u64,
    },

    // 10 + 11. Flags
    ModeFlagSet {
        id: u64,
    },
    FeatureFlagSet {
        id: u64,
    },

    // 12. Diagnostics
    DiagnosticsRun {
        id: u64,
    },
    CalibrationStart {
        id: u64,
    },
    CalibrationStop {
        id: u64,
    },

    // 13. Auth
    AdminPasswordSet {
        id: u64,
    },
}

impl Command {
    /// Request correlator carried through the response. Set by the web layer.
    pub fn id(&self) -> u64 {
        match *self {
            Command::Ping { id }
            | Command::DaemonControl { id }
            | Command::DaemonKill { id }
            | Command::DaemonStatusAll { id }
            | Command::ConfigRead { id }
            | Command::ConfigWrite { id }
            | Command::SystemInfo { id }
            | Command::SystemReboot { id }
            | Command::SystemShutdown { id }
            | Command::SystemSetTimezone { id }
            | Command::WifiScan { id }
            | Command::WifiConnect { id }
            | Command::WifiStatus { id }
            | Command::NetworkReload { id }
            | Command::UpdateCheck { id }
            | Command::UpdateApply { id }
            | Command::HostlistsRefresh { id }
            | Command::FirewallSet { id }
            | Command::RfSet { id }
            | Command::UpdateChannelSet { id }
            | Command::ModemDetect { id }
            | Command::ModemFlash { id }
            | Command::ModemRemoteCommand { id }
            | Command::ModeSwitch { id }
            | Command::BackupExport { id }
            | Command::BackupImport { id }
            | Command::FactoryReset { id }
            | Command::ModeFlagSet { id }
            | Command::FeatureFlagSet { id }
            | Command::DiagnosticsRun { id }
            | Command::CalibrationStart { id }
            | Command::CalibrationStop { id }
            | Command::AdminPasswordSet { id } => id,
        }
    }

    /// Short stable name for audit logs. Kept here (not on `serde`) because the
    /// on-wire tag is snake_case but audit wants a concise token we control.
    pub fn name(&self) -> &'static str {
        match self {
            Command::Ping { .. } => "ping",
            Command::DaemonControl { .. } => "daemon_control",
            Command::DaemonKill { .. } => "daemon_kill",
            Command::DaemonStatusAll { .. } => "daemon_status_all",
            Command::ConfigRead { .. } => "config_read",
            Command::ConfigWrite { .. } => "config_write",
            Command::SystemInfo { .. } => "system_info",
            Command::SystemReboot { .. } => "system_reboot",
            Command::SystemShutdown { .. } => "system_shutdown",
            Command::SystemSetTimezone { .. } => "system_set_timezone",
            Command::WifiScan { .. } => "wifi_scan",
            Command::WifiConnect { .. } => "wifi_connect",
            Command::WifiStatus { .. } => "wifi_status",
            Command::NetworkReload { .. } => "network_reload",
            Command::UpdateCheck { .. } => "update_check",
            Command::UpdateApply { .. } => "update_apply",
            Command::HostlistsRefresh { .. } => "hostlists_refresh",
            Command::FirewallSet { .. } => "firewall_set",
            Command::RfSet { .. } => "rf_set",
            Command::UpdateChannelSet { .. } => "update_channel_set",
            Command::ModemDetect { .. } => "modem_detect",
            Command::ModemFlash { .. } => "modem_flash",
            Command::ModemRemoteCommand { .. } => "modem_remote_command",
            Command::ModeSwitch { .. } => "mode_switch",
            Command::BackupExport { .. } => "backup_export",
            Command::BackupImport { .. } => "backup_import",
            Command::FactoryReset { .. } => "factory_reset",
            Command::ModeFlagSet { .. } => "mode_flag_set",
            Command::FeatureFlagSet { .. } => "feature_flag_set",
            Command::DiagnosticsRun { .. } => "diagnostics_run",
            Command::CalibrationStart { .. } => "calibration_start",
            Command::CalibrationStop { .. } => "calibration_stop",
            Command::AdminPasswordSet { .. } => "admin_password_set",
        }
    }
}

/// One response frame.
///
/// Shape is untagged rather than internally-tagged because the existing
/// `api-contracts.md` sketch uses the flat `{ok, id, ...}` form and we want
/// byte-exact output.
#[derive(Debug, Clone, Serialize)]
#[serde(untagged)]
pub enum Response {
    Ok { ok: bool, id: u64 },
    Err { ok: bool, id: u64, error: String },
}

impl Response {
    pub fn ok(id: u64) -> Self {
        Response::Ok { ok: true, id }
    }

    pub fn err(id: u64, error: impl Into<String>) -> Self {
        Response::Err { ok: false, id, error: error.into() }
    }

    pub fn is_ok(&self) -> bool {
        matches!(self, Response::Ok { .. })
    }
}

/// Framing / decode failures bubble up as this so the socket loop can decide
/// whether to reply with `ok:false` or to close the connection.
#[derive(Debug, Error)]
pub enum ProtocolError {
    #[error("malformed json: {0}")]
    Json(#[from] serde_json::Error),
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn ping_decodes() {
        let cmd: Command = serde_json::from_str(r#"{"cmd":"ping","id":7}"#).unwrap();
        assert_eq!(cmd.id(), 7);
        assert_eq!(cmd.name(), "ping");
    }

    #[test]
    fn unknown_command_rejected() {
        let err = serde_json::from_str::<Command>(r#"{"cmd":"totally_made_up","id":1}"#);
        assert!(err.is_err());
    }

    #[test]
    fn response_ok_shape() {
        let s = serde_json::to_string(&Response::ok(12)).unwrap();
        assert_eq!(s, r#"{"ok":true,"id":12}"#);
    }

    #[test]
    fn response_err_shape() {
        let s = serde_json::to_string(&Response::err(4, "unimplemented")).unwrap();
        assert_eq!(s, r#"{"ok":false,"id":4,"error":"unimplemented"}"#);
    }

    #[test]
    fn stub_variant_decodes() {
        let cmd: Command =
            serde_json::from_str(r#"{"cmd":"daemon_control","id":99}"#).unwrap();
        assert_eq!(cmd.id(), 99);
        assert_eq!(cmd.name(), "daemon_control");
    }
}
