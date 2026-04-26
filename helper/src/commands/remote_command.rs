//! `modem_remote_command` handler — speak G4KLX RemoteCommand UDP natively
//! to MMDVMHost / DMRGateway / YSFGateway / P25Gateway / NXDNGateway /
//! M17Gateway.
//!
//! Wire format is plain ASCII text, single UDP datagram, space-separated
//! tokens, no trailing newline. The daemon either does nothing (fire-and-
//! forget verbs like `mode`, `Link*`, `TalkGroup`, `enable/disable`) or
//! replies with a single datagram (for `status` and `hosts`). Legacy WPSD
//! shells out to `/usr/local/bin/RemoteCommand`; we open the socket in-
//! process so there is no shell surface.
//!
//! The verb allow-list is enforced by the closed [`RcVerb`] enum — a caller
//! cannot name an arbitrary command because the deserialiser rejects it
//! before the handler runs. What the handler additionally validates:
//!
//! - Daemon / verb pairing (e.g. `DmrEnable` must target `Dmrgateway`).
//! - TalkGroup numeric ranges (P25: 1..=16_777_215; NXDN: 1..=65_519).
//! - Port is non-zero.
//!
//! Read verbs (`MmdvmStatus`, `MmdvmHosts`, `DmrStatus`, `DmrHosts`) block-
//! read up to 500 ms for a reply datagram; write verbs do a 100 ms speculative
//! recv in case the daemon emits an error, but don't surface a missing reply
//! as a failure.

use std::net::{SocketAddr, UdpSocket};
use std::time::Duration;

use serde_json::json;

use crate::protocol::{DaemonSlug, RcArgs, RcVerb, Response};

const READ_TIMEOUT_MS: u64 = 500;
const POST_WRITE_PEEK_MS: u64 = 100;
const RECV_BUF_BYTES: usize = 4096;

/// Cap per the G4KLX daemons: P25 uses a 24-bit TG space. DMRGateway's
/// `enable/disable` is netId-based so not policed here.
const P25_TG_MAX: u32 = 16_777_215;
/// NXDN uses a 16-bit TG space, minus a handful of reserved control IDs.
/// 65_519 is the documented upper bound per NXDNGateway's source.
const NXDN_TG_MAX: u32 = 65_519;

/// Socket-facing entry point.
pub fn handle(id: u64, args: RcArgs) -> Response {
    match process(args) {
        Ok(result) => Response::ok_with_result(id, result),
        Err(e) => Response::err(id, e),
    }
}

fn process(args: RcArgs) -> Result<serde_json::Value, String> {
    if args.port == 0 {
        return Err("remote-command port must be non-zero".into());
    }
    check_verb_daemon_pairing(args.daemon, &args.verb)?;
    let datagram = render_verb(&args.verb)?;

    let address = args.address.as_deref().unwrap_or("127.0.0.1");
    let addr: SocketAddr = format!("{address}:{port}", address = address, port = args.port)
        .parse()
        .map_err(|e: std::net::AddrParseError| format!("bad address: {e}"))?;

    let reply = send_udp(addr, &datagram, expects_reply(&args.verb))?;

    Ok(json!({
        "sent": true,
        "reply_raw": reply,
    }))
}

fn send_udp(target: SocketAddr, datagram: &[u8], read_reply: bool) -> Result<Option<String>, String> {
    let bind = match target.is_ipv4() {
        true => "0.0.0.0:0",
        false => "[::]:0",
    };
    let sock = UdpSocket::bind(bind).map_err(|e| format!("bind udp: {e}"))?;
    sock.send_to(datagram, target)
        .map_err(|e| format!("send_to {target}: {e}"))?;

    let timeout_ms = if read_reply { READ_TIMEOUT_MS } else { POST_WRITE_PEEK_MS };
    sock.set_read_timeout(Some(Duration::from_millis(timeout_ms)))
        .map_err(|e| format!("set_read_timeout: {e}"))?;

    let mut buf = [0u8; RECV_BUF_BYTES];
    match sock.recv_from(&mut buf) {
        Ok((n, _from)) => {
            let s = String::from_utf8_lossy(&buf[..n]).into_owned();
            if read_reply {
                Ok(Some(s))
            } else {
                // Speculative recv on a write verb — if we got something,
                // surface it as the reply so the caller can log it.
                Ok(Some(s))
            }
        }
        Err(e) if is_timeout(&e) => {
            if read_reply {
                Err(format!("no reply within {READ_TIMEOUT_MS}ms"))
            } else {
                Ok(None)
            }
        }
        Err(e) => Err(format!("recv_from: {e}")),
    }
}

fn is_timeout(e: &std::io::Error) -> bool {
    matches!(
        e.kind(),
        std::io::ErrorKind::WouldBlock | std::io::ErrorKind::TimedOut
    )
}

fn expects_reply(verb: &RcVerb) -> bool {
    matches!(
        verb,
        RcVerb::MmdvmStatus | RcVerb::MmdvmHosts | RcVerb::DmrStatus | RcVerb::DmrHosts
    )
}

/// Format the verb to its ASCII on-wire representation. The exact strings
/// here come from legacy WPSD's shell wrappers
/// (`wpsd-mmdvmremote`, `wpsd-ysflink`, `wpsd-p25link`, `wpsd-nxdnlink`,
/// `functions.php::dmrGwSetNetStatus`) which are the ground-truth reference
/// for what the G4KLX daemons accept.
fn render_verb(verb: &RcVerb) -> Result<Vec<u8>, String> {
    let s = match verb {
        RcVerb::MmdvmMode(slug) => format!("mode {}", slug.wire_token()),
        RcVerb::MmdvmStatus => "status".to_string(),
        RcVerb::MmdvmHosts => "hosts".to_string(),
        RcVerb::DmrStatus => "status".to_string(),
        RcVerb::DmrHosts => "hosts".to_string(),
        RcVerb::DmrEnable(net) => format!("enable {}", net.as_str()),
        RcVerb::DmrDisable(net) => format!("disable {}", net.as_str()),
        RcVerb::YsfLinkYsf(id) => format!("LinkYSF {:05}", id.0),
        RcVerb::YsfLinkFcs(id) => format!("LinkFCS {:05}", id.0),
        RcVerb::YsfUnlink => "UnLink".to_string(),
        RcVerb::P25TalkGroup(tg) => {
            if *tg == 0 || *tg > P25_TG_MAX {
                return Err(format!(
                    "p25 talkgroup must be 1..={P25_TG_MAX}, got {tg}"
                ));
            }
            format!("TalkGroup {tg}")
        }
        RcVerb::P25Unlink => "TalkGroup 9999".to_string(),
        RcVerb::NxdnTalkGroup(tg) => {
            if *tg == 0 || *tg > NXDN_TG_MAX {
                return Err(format!(
                    "nxdn talkgroup must be 1..={NXDN_TG_MAX}, got {tg}"
                ));
            }
            format!("TalkGroup {tg}")
        }
        RcVerb::NxdnUnlink => "TalkGroup 9999".to_string(),
        RcVerb::M17Link(target) => format!("Link {}", target.as_str()),
        RcVerb::M17Unlink => "UnLink".to_string(),
    };
    Ok(s.into_bytes())
}

/// Refuse verb/daemon pairs that would either no-op or confuse the daemon.
/// Better to 400 at the firewall than send junk on the wire.
fn check_verb_daemon_pairing(daemon: DaemonSlug, verb: &RcVerb) -> Result<(), String> {
    let ok = matches!(
        (daemon, verb),
        (DaemonSlug::Mmdvmhost, RcVerb::MmdvmMode(_))
            | (DaemonSlug::Mmdvmhost, RcVerb::MmdvmStatus)
            | (DaemonSlug::Mmdvmhost, RcVerb::MmdvmHosts)
            | (DaemonSlug::Dmrgateway, RcVerb::DmrStatus)
            | (DaemonSlug::Dmrgateway, RcVerb::DmrHosts)
            | (DaemonSlug::Dmrgateway, RcVerb::DmrEnable(_))
            | (DaemonSlug::Dmrgateway, RcVerb::DmrDisable(_))
            | (DaemonSlug::Ysfgateway, RcVerb::YsfLinkYsf(_))
            | (DaemonSlug::Ysfgateway, RcVerb::YsfLinkFcs(_))
            | (DaemonSlug::Ysfgateway, RcVerb::YsfUnlink)
            | (DaemonSlug::P25gateway, RcVerb::P25TalkGroup(_))
            | (DaemonSlug::P25gateway, RcVerb::P25Unlink)
            | (DaemonSlug::Nxdngateway, RcVerb::NxdnTalkGroup(_))
            | (DaemonSlug::Nxdngateway, RcVerb::NxdnUnlink)
            | (DaemonSlug::M17gateway, RcVerb::M17Link(_))
            | (DaemonSlug::M17gateway, RcVerb::M17Unlink)
    );
    if ok {
        Ok(())
    } else {
        Err(format!("verb not allowed for daemon {}", daemon.as_name()))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::protocol::{
        DmrNetworkId, FcsReflectorId, M17Target, ModeSlug, YsfReflectorId,
    };

    #[test]
    fn mmdvm_mode_renders_as_legacy_shell_wrapper() {
        assert_eq!(
            render_verb(&RcVerb::MmdvmMode(ModeSlug::DStar)).unwrap(),
            b"mode d-star"
        );
        assert_eq!(
            render_verb(&RcVerb::MmdvmMode(ModeSlug::Dmr)).unwrap(),
            b"mode dmr"
        );
        assert_eq!(
            render_verb(&RcVerb::MmdvmMode(ModeSlug::Idle)).unwrap(),
            b"mode idle"
        );
    }

    #[test]
    fn ysf_verbs_match_wpsd_ysflink_output() {
        assert_eq!(
            render_verb(&RcVerb::YsfLinkYsf(YsfReflectorId::new(31672).unwrap())).unwrap(),
            b"LinkYSF 31672"
        );
        assert_eq!(
            render_verb(&RcVerb::YsfLinkFcs(FcsReflectorId::new(290).unwrap())).unwrap(),
            b"LinkFCS 00290"
        );
        assert_eq!(render_verb(&RcVerb::YsfUnlink).unwrap(), b"UnLink");
    }

    #[test]
    fn p25_unlink_uses_legacy_talkgroup_9999() {
        assert_eq!(render_verb(&RcVerb::P25Unlink).unwrap(), b"TalkGroup 9999");
    }

    #[test]
    fn p25_tg_range_enforced() {
        assert!(render_verb(&RcVerb::P25TalkGroup(0)).is_err());
        assert!(render_verb(&RcVerb::P25TalkGroup(16_777_216)).is_err());
        assert!(render_verb(&RcVerb::P25TalkGroup(31672)).is_ok());
    }

    #[test]
    fn nxdn_tg_range_enforced() {
        assert!(render_verb(&RcVerb::NxdnTalkGroup(0)).is_err());
        assert!(render_verb(&RcVerb::NxdnTalkGroup(65_520)).is_err());
        assert!(render_verb(&RcVerb::NxdnTalkGroup(420)).is_ok());
    }

    #[test]
    fn dmr_enable_disable_renders() {
        let bm = DmrNetworkId::new("BM").unwrap();
        assert_eq!(
            render_verb(&RcVerb::DmrEnable(bm.clone())).unwrap(),
            b"enable BM"
        );
        assert_eq!(render_verb(&RcVerb::DmrDisable(bm)).unwrap(), b"disable BM");
    }

    #[test]
    fn m17_link_renders() {
        let t = M17Target::new("M17-USA_C").unwrap();
        assert_eq!(render_verb(&RcVerb::M17Link(t)).unwrap(), b"Link M17-USA_C");
        assert_eq!(render_verb(&RcVerb::M17Unlink).unwrap(), b"UnLink");
    }

    #[test]
    fn verb_rejects_wrong_daemon() {
        assert!(check_verb_daemon_pairing(
            DaemonSlug::Dmrgateway,
            &RcVerb::YsfUnlink
        )
        .is_err());
        assert!(check_verb_daemon_pairing(
            DaemonSlug::Mmdvmhost,
            &RcVerb::P25Unlink
        )
        .is_err());
        assert!(check_verb_daemon_pairing(
            DaemonSlug::Ysfgateway,
            &RcVerb::YsfLinkYsf(YsfReflectorId::new(1).unwrap())
        )
        .is_ok());
    }

    #[test]
    fn expects_reply_for_status_hosts_only() {
        assert!(expects_reply(&RcVerb::MmdvmStatus));
        assert!(expects_reply(&RcVerb::MmdvmHosts));
        assert!(expects_reply(&RcVerb::DmrStatus));
        assert!(expects_reply(&RcVerb::DmrHosts));
        assert!(!expects_reply(&RcVerb::YsfUnlink));
        assert!(!expects_reply(&RcVerb::MmdvmMode(ModeSlug::Dmr)));
        assert!(!expects_reply(&RcVerb::P25Unlink));
    }
}
