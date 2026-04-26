//! D-Star `remotecontrold` client — talks to ircddbgateway's TCP remote
//! control port (default **10022**, password-authed) to link/unlink
//! reflectors.
//!
//! ## Deferred: native TCP framing
//!
//! OpenDV's ircddbgateway remote-control protocol is a length-prefixed binary
//! framing over TCP that is not documented outside the C++ source of
//! `remotecontrold.cpp`, `RemoteControl.cpp`, and `RemoteHandler.cpp` in the
//! upstream OpenDV tree. The WPSD-Binaries checkout in this workspace ships
//! only the compiled binary; there is no co-located source. Re-implementing
//! the framing correctly (including MD5-keyed handshake + typed message
//! opcodes) is a multi-hour research task and out of scope for Agent A's
//! shared-infra phase.
//!
//! As a **deferred shim**, this module invokes the existing
//! `/usr/local/bin/remotecontrold` binary via `std::process::Command` with
//! argv that is strictly validated — no shell, no string-interpolation of
//! user input. The binary is part of the WPSD-Binaries package and is
//! installed with the rest of the G4KLX stack.
//!
//! **WARNING**: exec'ing a SUID/root-owned helper binary is a
//! privilege-hygiene regression relative to a native TCP implementation. A
//! hostile /usr/local/bin/remotecontrold replacement would run with helper
//! privileges. Acceptable only because:
//!   1. the helper itself runs as root, so the setuid-escalation classic
//!      isn't present — we're already root;
//!   2. `/usr/local/bin` is only writable by root on a hardened WPSD install;
//!   3. argv is strictly validated and never passed through a shell.
//!
//! Phase 5 handoff must flag: **replace with native TCP + MD5 challenge
//! implementation once the ircddbgateway remote protocol is documented or a
//! reference implementation is added to the vault.**
//!
//! ## Password sourcing
//!
//! remotecontrold reads the password from the ircddbgateway config it is
//! invoked with (defaults to `/etc/ircddbgateway`). We do not lift the
//! password into the helper's memory or argv.
//!
//! ## Callable API
//!
//! Exposed as helper functions rather than a new [`Command`] variant: D-Star
//! link/unlink is invoked by the per-mode D-Star agent (Agent C) through
//! `ModemRemoteCommand`-style indirection. This module intentionally has no
//! `handle(id, args)` entry point; Agent C will either:
//!  - add a dedicated `DStarLink` command variant and route through
//!    [`link`] / [`unlink`] here, or
//!  - defer D-Star link manipulation entirely until the native framing lands.

use std::process::Command;

/// Validate-only wrapper around a gateway callsign + module-letter pair. The
/// legacy wrapper (`wpsd-dstar-link`) formats the argument as
/// `"<callsign>  <module>"` (two spaces separate callsign and module).
#[derive(Debug, Clone)]
pub struct DStarGatewayModule {
    pub callsign: String,
    pub module: char,
}

impl DStarGatewayModule {
    pub fn new(callsign: impl Into<String>, module: char) -> Result<Self, &'static str> {
        let c = callsign.into();
        if c.is_empty() || c.len() > 8 {
            return Err("callsign must be 1..=8 chars");
        }
        if !c
            .bytes()
            .all(|b| b.is_ascii_alphanumeric() || b == b'-' || b == b'/')
        {
            return Err("callsign contains invalid chars");
        }
        if !matches!(module, 'A'..='E') {
            return Err("module must be A..=E");
        }
        Ok(Self { callsign: c, module })
    }

    fn argv_token(&self) -> String {
        format!("{}  {}", self.callsign, self.module)
    }
}

/// Reflector target callsign+module, e.g. `REF030_B`. Validated shape; not
/// looked up against a hosts file here — that's the web layer's concern.
#[derive(Debug, Clone)]
pub struct DStarReflector(pub String);

impl DStarReflector {
    pub fn new(raw: impl Into<String>) -> Result<Self, &'static str> {
        let s: String = raw.into();
        if s.is_empty() || s.len() > 12 {
            return Err("reflector target must be 1..=12 chars");
        }
        if !s
            .bytes()
            .all(|b| b.is_ascii_alphanumeric() || b == b'_' || b == b'-')
        {
            return Err("reflector target may only contain [A-Za-z0-9_-]");
        }
        Ok(Self(s))
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum RelinkBehavior {
    Never,
    Always,
}

impl RelinkBehavior {
    fn as_token(&self) -> &'static str {
        match self {
            RelinkBehavior::Never => "0",
            RelinkBehavior::Always => "1",
        }
    }
}

/// Which `remotecontrold` binary to invoke. Production uses the canonical
/// `/usr/local/bin/remotecontrold`; tests override to a fake shim.
#[derive(Debug, Clone)]
pub struct DStarRuntime {
    pub binary: String,
}

impl Default for DStarRuntime {
    fn default() -> Self {
        Self { binary: "/usr/local/bin/remotecontrold".to_string() }
    }
}

/// Link to a reflector. Mirrors:
///   `/usr/local/bin/remotecontrold "<callsign>  <module>" link <relink> <target>`
pub fn link(
    gw: &DStarGatewayModule,
    reflector: &DStarReflector,
    relink: RelinkBehavior,
    rt: &DStarRuntime,
) -> Result<(), String> {
    let status = Command::new(&rt.binary)
        .arg(gw.argv_token())
        .arg("link")
        .arg(relink.as_token())
        .arg(&reflector.0)
        .status()
        .map_err(|e| format!("spawn {}: {e}", rt.binary))?;
    if !status.success() {
        return Err(format!("{} exited {status}", rt.binary));
    }
    Ok(())
}

/// Unlink from the currently linked reflector.
///   `/usr/local/bin/remotecontrold "<callsign>  <module>" unlink`
pub fn unlink(gw: &DStarGatewayModule, rt: &DStarRuntime) -> Result<(), String> {
    let status = Command::new(&rt.binary)
        .arg(gw.argv_token())
        .arg("unlink")
        .status()
        .map_err(|e| format!("spawn {}: {e}", rt.binary))?;
    if !status.success() {
        return Err(format!("{} exited {status}", rt.binary));
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn gateway_module_validation() {
        assert!(DStarGatewayModule::new("W1AW", 'B').is_ok());
        assert!(DStarGatewayModule::new("W1AW", 'Z').is_err());
        assert!(DStarGatewayModule::new("", 'B').is_err());
        assert!(DStarGatewayModule::new("W1AW-4/Q", 'B').is_ok());
        assert!(DStarGatewayModule::new("bad space", 'B').is_err());
    }

    #[test]
    fn gateway_argv_token_uses_legacy_two_spaces() {
        let gw = DStarGatewayModule::new("W1AW", 'B').unwrap();
        assert_eq!(gw.argv_token(), "W1AW  B");
    }

    #[test]
    fn reflector_validation() {
        assert!(DStarReflector::new("REF030_B").is_ok());
        assert!(DStarReflector::new("").is_err());
        assert!(DStarReflector::new("bad ref").is_err());
    }

    #[test]
    fn relink_token_matches_wpsd_shell_wrapper() {
        assert_eq!(RelinkBehavior::Never.as_token(), "0");
        assert_eq!(RelinkBehavior::Always.as_token(), "1");
    }
}
