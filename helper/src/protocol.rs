//! Wire protocol: closed `Command` enum and matching `Response` enum.
//!
//! The enum itself is the privilege firewall: every variant must be handled in
//! the dispatcher's exhaustive `match`, so "forgot to authorise a command" is
//! a compile error instead of a shell escape. Phase 5 adds the three
//! mode-orchestration variants (`ModemRemoteCommand`, `ModeSwitch`,
//! `ModeFlagSet`) with typed args alongside the existing Phase 4 `ConfigWrite`
//! and Phase 5 sibling `HostlistsRefresh`.

use serde::{Deserialize, Serialize};
use serde_json::Value;
use thiserror::Error;

/// Payload for a `ConfigWrite` request. Carries one or more pending INI writes
/// plus a web-layer correlation ID. The helper validates, stages (two-phase),
/// commits atomically, then restarts per-write as directed.
#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct ConfigWriteArgs {
    pub writes: Vec<ConfigWriteEntry>,
    #[serde(default)]
    pub request_id: String,
}

#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct ConfigWriteEntry {
    pub target: String,
    pub ini: String,
    #[serde(default = "default_restart")]
    pub restart: String,
}

fn default_restart() -> String {
    "none".to_string()
}

/// `result` payload returned on success of `ConfigWrite`.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ConfigWriteResult {
    pub applied: bool,
    pub restarted: Vec<String>,
    pub audit_ids: Vec<i64>,
}

/// Canonical hostlist file names that the refresh pipeline is allowed to
/// install. The enum is a closed allow-list — anything outside it is rejected
/// at decode time — so the web layer cannot ask the helper to overwrite a
/// random path under `/usr/local/etc/` by forging a filename.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum HostFileName {
    #[serde(rename = "APRSHosts.txt")]
    AprsHosts,
    #[serde(rename = "aprs_servers.json")]
    AprsServers,
    #[serde(rename = "DMR_Hosts.txt")]
    DmrHosts,
    #[serde(rename = "DPlus_Hosts.txt")]
    DPlusHosts,
    #[serde(rename = "XLXHosts.txt")]
    XlxHosts,
    #[serde(rename = "CCS_Hosts.txt")]
    CcsHosts,
    #[serde(rename = "DCS_Hosts.txt")]
    DcsHosts,
    #[serde(rename = "DExtra_Hosts.txt")]
    DExtraHosts,
    #[serde(rename = "YSFHosts.txt")]
    YsfHosts,
    #[serde(rename = "P25Hosts.txt")]
    P25Hosts,
    #[serde(rename = "NXDNHosts.txt")]
    NxdnHosts,
    #[serde(rename = "DMRIds.dat")]
    DmrIds,
    #[serde(rename = "user.csv")]
    UserCsv,
    #[serde(rename = "BM_TGs.json")]
    BmTgs,
    #[serde(rename = "groups.txt")]
    Groups,
}

impl HostFileName {
    /// Every canonical filename the refresher is allowed to install.
    /// Order here is stable and matches the browser-facing "index" view.
    pub const ALL: &'static [HostFileName] = &[
        HostFileName::AprsHosts,
        HostFileName::AprsServers,
        HostFileName::DmrHosts,
        HostFileName::DPlusHosts,
        HostFileName::XlxHosts,
        HostFileName::CcsHosts,
        HostFileName::DcsHosts,
        HostFileName::DExtraHosts,
        HostFileName::YsfHosts,
        HostFileName::P25Hosts,
        HostFileName::NxdnHosts,
        HostFileName::DmrIds,
        HostFileName::UserCsv,
        HostFileName::BmTgs,
        HostFileName::Groups,
    ];

    /// On-wire filename (matches the `.tar.bz2` entry names and the path
    /// components installed under `/usr/local/etc/`).
    pub fn as_filename(&self) -> &'static str {
        match self {
            HostFileName::AprsHosts => "APRSHosts.txt",
            HostFileName::AprsServers => "aprs_servers.json",
            HostFileName::DmrHosts => "DMR_Hosts.txt",
            HostFileName::DPlusHosts => "DPlus_Hosts.txt",
            HostFileName::XlxHosts => "XLXHosts.txt",
            HostFileName::CcsHosts => "CCS_Hosts.txt",
            HostFileName::DcsHosts => "DCS_Hosts.txt",
            HostFileName::DExtraHosts => "DExtra_Hosts.txt",
            HostFileName::YsfHosts => "YSFHosts.txt",
            HostFileName::P25Hosts => "P25Hosts.txt",
            HostFileName::NxdnHosts => "NXDNHosts.txt",
            HostFileName::DmrIds => "DMRIds.dat",
            HostFileName::UserCsv => "user.csv",
            HostFileName::BmTgs => "BM_TGs.json",
            HostFileName::Groups => "groups.txt",
        }
    }

    /// Resolve a name coming off the wire against the closed allow-list.
    pub fn from_filename(name: &str) -> Option<Self> {
        Self::ALL.iter().copied().find(|h| h.as_filename() == name)
    }
}

/// Payload for a `HostlistsRefresh` request. `force=true` skips the 4-hour
/// cadence floor; `files=None` means refresh every canonical file.
#[derive(Debug, Clone, Default, Deserialize, Serialize)]
pub struct HostlistsRefreshArgs {
    #[serde(default)]
    pub force: bool,
    #[serde(default)]
    pub files: Option<Vec<HostFileName>>,
}

/// `result` payload for a successful `HostlistsRefresh`.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct HostlistsRefreshResult {
    pub job_id: String,
    pub files_updated: Vec<String>,
    pub bytes_downloaded: u64,
    pub sha256_verified: bool,
    pub duration_ms: i64,
}

// ---------------------------------------------------------------------------
// Phase 5: mode orchestration — UDP RemoteCommand, ModeSwitch, ModeFlagSet
// ---------------------------------------------------------------------------

/// Which daemon a `ModemRemoteCommand` targets. Also the canonical short-name
/// used in audit logs and in the Go helperclient payload.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum DaemonSlug {
    Mmdvmhost,
    Dmrgateway,
    Ysfgateway,
    P25gateway,
    Nxdngateway,
    M17gateway,
}

impl DaemonSlug {
    pub fn as_name(&self) -> &'static str {
        match self {
            DaemonSlug::Mmdvmhost => "mmdvmhost",
            DaemonSlug::Dmrgateway => "dmrgateway",
            DaemonSlug::Ysfgateway => "ysfgateway",
            DaemonSlug::P25gateway => "p25gateway",
            DaemonSlug::Nxdngateway => "nxdngateway",
            DaemonSlug::M17gateway => "m17gateway",
        }
    }
}

/// Mode targeted by MMDVMHost's `mode <slug>` remote verb and by `ModeSwitch`.
/// The on-wire string MMDVMHost expects is captured by [`ModeSlug::wire_token`].
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum ModeSlug {
    Idle,
    Lockout,
    DStar,
    Dmr,
    Ysf,
    P25,
    Nxdn,
    M17,
}

impl ModeSlug {
    /// Exact token MMDVMHost's RemoteCommand parser accepts. Pi-Star's shell
    /// wrapper (`wpsd-mmdvmremote`) uses these spellings verbatim.
    pub fn wire_token(&self) -> &'static str {
        match self {
            ModeSlug::Idle => "idle",
            ModeSlug::Lockout => "lockout",
            ModeSlug::DStar => "d-star",
            ModeSlug::Dmr => "dmr",
            ModeSlug::Ysf => "ysf",
            ModeSlug::P25 => "p25",
            ModeSlug::Nxdn => "nxdn",
            ModeSlug::M17 => "m17",
        }
    }
}

/// Newtype wrapping a 5-digit YSF reflector id (`LinkYSF <id>`).
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(transparent)]
pub struct YsfReflectorId(pub u32);

impl YsfReflectorId {
    pub fn new(raw: u32) -> Result<Self, &'static str> {
        if raw <= 99_999 {
            Ok(Self(raw))
        } else {
            Err("ysf reflector id must be 5 digits (0..=99999)")
        }
    }
}

/// Newtype wrapping a 5-digit FCS room id (`LinkFCS <id>`).
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(transparent)]
pub struct FcsReflectorId(pub u32);

impl FcsReflectorId {
    pub fn new(raw: u32) -> Result<Self, &'static str> {
        if raw <= 99_999 {
            Ok(Self(raw))
        } else {
            Err("fcs reflector id must be 5 digits (0..=99999)")
        }
    }
}

/// Payload for an M17 `Link`. The M17Gateway RemoteCommand verb string is not
/// yet pinned upstream (see Phase 5 handoff note); kept as a validated token
/// so Agent G can stitch it in without loosening the firewall.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(transparent)]
pub struct M17Target(pub String);

impl M17Target {
    pub fn new(raw: impl Into<String>) -> Result<Self, &'static str> {
        let s: String = raw.into();
        if s.is_empty() || s.len() > 32 {
            return Err("m17 target must be 1..=32 chars");
        }
        if !s
            .bytes()
            .all(|b| b.is_ascii_alphanumeric() || b == b'-' || b == b'_')
        {
            return Err("m17 target may only contain [A-Za-z0-9_-]");
        }
        Ok(Self(s))
    }
    pub fn as_str(&self) -> &str {
        &self.0
    }
}

/// Identifier for a DMR network (e.g. BM, TGIF, FreeDMR, DMR+, XLX). Matches
/// the short label used as `netId` in legacy WPSD's
/// `exec("sudo ... /etc/.dmr-{netId}_disabled ...")` — it must round-trip into
/// both a valid `ModeFlag` filename and the DMRGateway `enable/disable` verb
/// arg.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(transparent)]
pub struct DmrNetworkId(pub String);

impl DmrNetworkId {
    pub fn new(raw: impl Into<String>) -> Result<Self, &'static str> {
        let s: String = raw.into();
        if s.is_empty() || s.len() > 24 {
            return Err("dmr network id must be 1..=24 chars");
        }
        if !s
            .bytes()
            .all(|b| b.is_ascii_alphanumeric() || b == b'_' || b == b'+')
        {
            return Err("dmr network id may only contain [A-Za-z0-9_+]");
        }
        Ok(Self(s))
    }
    pub fn as_str(&self) -> &str {
        &self.0
    }
}

/// The closed set of verbs the helper speaks over RemoteCommand UDP. Adding a
/// new verb is a code change that must be reviewed.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "op", content = "arg", rename_all = "snake_case")]
pub enum RcVerb {
    /// MMDVMHost `mode <slug>`.
    MmdvmMode(ModeSlug),
    /// MMDVMHost `status` — block-reads a reply.
    MmdvmStatus,
    /// MMDVMHost `hosts` — block-reads a reply.
    MmdvmHosts,
    /// DMRGateway `status` — block-reads a reply.
    DmrStatus,
    /// DMRGateway `hosts` — block-reads a reply.
    DmrHosts,
    /// DMRGateway `enable <netId>` — per-network master toggle.
    DmrEnable(DmrNetworkId),
    /// DMRGateway `disable <netId>` — per-network master toggle.
    DmrDisable(DmrNetworkId),
    /// YSFGateway `LinkYSF <id>`.
    YsfLinkYsf(YsfReflectorId),
    /// YSFGateway `LinkFCS <id>`.
    YsfLinkFcs(FcsReflectorId),
    /// YSFGateway `UnLink`.
    YsfUnlink,
    /// P25Gateway `TalkGroup <n>` (1..=16_777_215).
    P25TalkGroup(u32),
    /// P25Gateway unlink: legacy WPSD sends `TalkGroup 9999`.
    P25Unlink,
    /// NXDNGateway `TalkGroup <n>` (1..=65_519).
    NxdnTalkGroup(u32),
    /// NXDNGateway unlink: legacy WPSD sends `TalkGroup 9999`.
    NxdnUnlink,
    /// M17Gateway `Link <target>` — verb TBD; Agent G to confirm spelling.
    M17Link(M17Target),
    /// M17Gateway `UnLink`.
    M17Unlink,
}

/// One RemoteCommand invocation. Web layer supplies daemon + the live-read UDP
/// port; helper limits itself to that port + loopback by default.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct RcArgs {
    pub daemon: DaemonSlug,
    pub port: u16,
    pub verb: RcVerb,
    /// Optional override of 127.0.0.1 (tests only).
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub address: Option<String>,
}

/// `result` payload for `ModemRemoteCommand`. Reply bytes are surfaced
/// verbatim for read verbs; for fire-and-forget verbs `reply_raw` is `None`.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RcResult {
    pub sent: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub reply_raw: Option<String>,
}

/// Payload for `ModeSwitch`. The helper sends MMDVMHost `mode <slug>` over its
/// RemoteCommand UDP port; ModeSwitch does not restart daemons by itself — a
/// subsequent `ConfigWrite` with the relevant `[D-Star]`/`[DMR]`/... `Enable=`
/// edit owns the restart cascade.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct ModeSwitchArgs {
    pub mode: ModeSlug,
    /// MMDVMHost Remote Control UDP port, read by the web layer from
    /// `/etc/mmdvmhost [Remote Control] Port`.
    pub mmdvmhost_port: u16,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub address: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ModeSwitchResult {
    pub switched_to: String,
}

/// Closed allow-list of mode-enablement flag files the helper will touch or
/// remove. Dynamic variants (per-DMR-network, per-mode pause) carry validated
/// inner types so the final filename is still constrained by construction
/// rather than by a caller-supplied path.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "kind", content = "arg", rename_all = "snake_case")]
pub enum ModeFlag {
    /// `/etc/.dmr-<netId>_disabled` — per-network DMRGateway master toggle.
    /// Covers BM, TGIF, FreeDMR, XLX, DMR+, etc.
    DmrNetDisabled(DmrNetworkId),
    /// `/etc/dstar-radio.mmdvmhost` — presence marks D-Star MMDVMHost-mode.
    DstarRadioMmdvmhost,
    /// `/etc/<mode>_paused` — marker written by the mode manager when a mode
    /// is toggled Disabled.
    ModePaused(ModeSlug),
}

impl ModeFlag {
    /// Fully-resolved filesystem path the helper will create or remove. Only
    /// this enum may produce these paths — no caller can supply an arbitrary
    /// path string.
    pub fn filesystem_path(&self) -> String {
        match self {
            ModeFlag::DmrNetDisabled(net) => format!("/etc/.dmr-{}_disabled", net.as_str()),
            ModeFlag::DstarRadioMmdvmhost => "/etc/dstar-radio.mmdvmhost".to_string(),
            ModeFlag::ModePaused(mode) => format!("/etc/{}_paused", mode.wire_token()),
        }
    }
}

/// Payload for `ModeFlagSet`. `value=true` creates/touches the flag file,
/// `value=false` removes it. Mirrors legacy `sudo touch` / `sudo rm -rf`
/// pairs.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct ModeFlagSetArgs {
    pub flag: ModeFlag,
    pub value: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ModeFlagSetResult {
    pub path: String,
    pub present: bool,
}

// ---------------------------------------------------------------------------
// Phase 6a: SystemInfo — daemon version probing.
// ---------------------------------------------------------------------------

/// `result` payload for a successful `SystemInfo` call.
///
/// The map is keyed by the canonical short-name of each G4KLX (and friends)
/// daemon; values are the extracted version string, or the literal
/// `"unknown"` when the binary is missing, exits non-zero, times out, or
/// emits output we cannot parse. Probe failures are **never** lifted to
/// transport-level errors — the whole map is always returned so the web
/// layer can show partial data.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SystemInfoResult {
    pub versions: std::collections::BTreeMap<String, String>,
}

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
        args: ConfigWriteArgs,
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
        #[serde(default)]
        args: HostlistsRefreshArgs,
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
        args: RcArgs,
    },
    ModeSwitch {
        id: u64,
        args: ModeSwitchArgs,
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
        args: ModeFlagSetArgs,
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
            | Command::FirewallSet { id }
            | Command::RfSet { id }
            | Command::UpdateChannelSet { id }
            | Command::ModemDetect { id }
            | Command::ModemFlash { id }
            | Command::BackupExport { id }
            | Command::BackupImport { id }
            | Command::FactoryReset { id }
            | Command::FeatureFlagSet { id }
            | Command::DiagnosticsRun { id }
            | Command::CalibrationStart { id }
            | Command::CalibrationStop { id }
            | Command::AdminPasswordSet { id } => id,
            Command::ConfigWrite { id, .. } => id,
            Command::HostlistsRefresh { id, .. } => id,
            Command::ModemRemoteCommand { id, .. } => id,
            Command::ModeSwitch { id, .. } => id,
            Command::ModeFlagSet { id, .. } => id,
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
    OkWithResult { ok: bool, id: u64, result: Value },
    Err { ok: bool, id: u64, error: String },
}

impl Response {
    pub fn ok(id: u64) -> Self {
        Response::Ok { ok: true, id }
    }

    pub fn ok_with_result(id: u64, result: Value) -> Self {
        Response::OkWithResult { ok: true, id, result }
    }

    pub fn err(id: u64, error: impl Into<String>) -> Self {
        Response::Err { ok: false, id, error: error.into() }
    }

    pub fn is_ok(&self) -> bool {
        matches!(self, Response::Ok { .. } | Response::OkWithResult { .. })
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

    #[test]
    fn modem_remote_command_decodes_with_typed_args() {
        let raw = r#"{
            "cmd": "modem_remote_command",
            "id": 11,
            "args": {
                "daemon": "ysfgateway",
                "port": 6073,
                "verb": {"op":"ysf_link_ysf","arg":31672}
            }
        }"#;
        let cmd: Command = serde_json::from_str(raw).unwrap();
        assert_eq!(cmd.id(), 11);
        assert_eq!(cmd.name(), "modem_remote_command");
        match cmd {
            Command::ModemRemoteCommand { args, .. } => {
                assert_eq!(args.daemon, DaemonSlug::Ysfgateway);
                assert_eq!(args.port, 6073);
                match args.verb {
                    RcVerb::YsfLinkYsf(id) => assert_eq!(id.0, 31672),
                    other => panic!("unexpected verb: {other:?}"),
                }
            }
            _ => unreachable!(),
        }
    }

    #[test]
    fn mode_switch_decodes_with_typed_args() {
        let raw = r#"{"cmd":"mode_switch","id":2,"args":{"mode":"dmr","mmdvmhost_port":7642}}"#;
        let cmd: Command = serde_json::from_str(raw).unwrap();
        match cmd {
            Command::ModeSwitch { args, .. } => {
                assert_eq!(args.mode, ModeSlug::Dmr);
                assert_eq!(args.mmdvmhost_port, 7642);
            }
            _ => unreachable!(),
        }
    }

    #[test]
    fn mode_flag_set_decodes_with_typed_args() {
        let raw = r#"{"cmd":"mode_flag_set","id":3,"args":{"flag":{"kind":"dmr_net_disabled","arg":"BM"},"value":true}}"#;
        let cmd: Command = serde_json::from_str(raw).unwrap();
        match cmd {
            Command::ModeFlagSet { args, .. } => {
                assert!(args.value);
                assert_eq!(args.flag.filesystem_path(), "/etc/.dmr-BM_disabled");
            }
            _ => unreachable!(),
        }
    }

    #[test]
    fn mode_flag_dstar_radio_path() {
        let f = ModeFlag::DstarRadioMmdvmhost;
        assert_eq!(f.filesystem_path(), "/etc/dstar-radio.mmdvmhost");
    }

    #[test]
    fn mode_flag_mode_paused_path() {
        let f = ModeFlag::ModePaused(ModeSlug::DStar);
        assert_eq!(f.filesystem_path(), "/etc/d-star_paused");
        let f = ModeFlag::ModePaused(ModeSlug::Dmr);
        assert_eq!(f.filesystem_path(), "/etc/dmr_paused");
    }

    #[test]
    fn dmr_network_id_validation() {
        assert!(DmrNetworkId::new("BM").is_ok());
        assert!(DmrNetworkId::new("DMR+").is_ok());
        assert!(DmrNetworkId::new("FreeDMR").is_ok());
        assert!(DmrNetworkId::new("").is_err());
        assert!(DmrNetworkId::new("foo; rm -rf /").is_err());
        assert!(DmrNetworkId::new("bad/name").is_err());
    }

    #[test]
    fn ysf_reflector_id_range() {
        assert!(YsfReflectorId::new(31672).is_ok());
        assert!(YsfReflectorId::new(99999).is_ok());
        assert!(YsfReflectorId::new(100_000).is_err());
    }

    #[test]
    fn m17_target_validation() {
        assert!(M17Target::new("M17-USA_C").is_ok());
        assert!(M17Target::new("").is_err());
        assert!(M17Target::new("bad target").is_err());
    }
}
