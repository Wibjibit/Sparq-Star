//! Integration coverage for the Phase 5 mode-orchestration handlers:
//!
//!   * `ModemRemoteCommand` — end-to-end UDP send through a local echo/sink
//!   * `ModeSwitch` — delegates to RemoteCommand, produces a distinct result
//!     shape
//!   * `ModeFlagSet` — touch / remove a flag file in a temp root
//!
//! The UDP side stands up a fake G4KLX daemon on `127.0.0.1:<ephemeral>` so
//! the real bind+sendto+recv codepath is exercised without depending on
//! MMDVMHost being installed.

#![cfg(unix)]

use std::net::UdpSocket;
use std::sync::mpsc;
use std::thread;
use std::time::Duration;

use sparq_helper::commands::{mode_flag, mode_switch, remote_command};
use sparq_helper::protocol::{
    DaemonSlug, DmrNetworkId, ModeFlag, ModeFlagSetArgs, ModeSlug, ModeSwitchArgs, RcArgs, RcVerb,
    Response, YsfReflectorId,
};
use tempfile::tempdir;

/// Bind a UDP socket on an ephemeral port and return `(sock, port)`.
fn bind_local_udp() -> (UdpSocket, u16) {
    let sock = UdpSocket::bind("127.0.0.1:0").expect("bind udp");
    let port = sock.local_addr().unwrap().port();
    (sock, port)
}

fn response_is_ok(r: &Response) -> bool {
    matches!(
        r,
        Response::Ok { .. } | Response::OkWithResult { .. }
    )
}

#[test]
fn ysf_link_is_delivered_verbatim() {
    // Fake YSFGateway: just records the datagram we receive.
    let (sock, port) = bind_local_udp();
    sock.set_read_timeout(Some(Duration::from_millis(500))).unwrap();

    let (tx, rx) = mpsc::channel::<Vec<u8>>();
    let t = thread::spawn(move || {
        let mut buf = [0u8; 1024];
        match sock.recv_from(&mut buf) {
            Ok((n, _)) => tx.send(buf[..n].to_vec()).unwrap(),
            Err(e) => panic!("fake ysfgw recv: {e}"),
        }
    });

    let resp = remote_command::handle(
        7,
        RcArgs {
            daemon: DaemonSlug::Ysfgateway,
            port,
            verb: RcVerb::YsfLinkYsf(YsfReflectorId::new(31672).unwrap()),
            address: Some("127.0.0.1".into()),
        },
    );
    assert!(response_is_ok(&resp), "response: {:?}", resp);

    t.join().expect("fake ysfgw thread");
    let bytes = rx.recv_timeout(Duration::from_secs(1)).expect("recv");
    assert_eq!(bytes, b"LinkYSF 31672");
}

#[test]
fn mmdvm_status_reads_reply() {
    // Fake MMDVMHost: echoes back a canned status string.
    let (sock, port) = bind_local_udp();
    sock.set_read_timeout(Some(Duration::from_millis(500))).unwrap();
    thread::spawn(move || {
        let mut buf = [0u8; 1024];
        if let Ok((_, src)) = sock.recv_from(&mut buf) {
            let _ = sock.send_to(b"mode:dmr tx:0 rx:0", src);
        }
    });

    let resp = remote_command::handle(
        8,
        RcArgs {
            daemon: DaemonSlug::Mmdvmhost,
            port,
            verb: RcVerb::MmdvmStatus,
            address: Some("127.0.0.1".into()),
        },
    );
    assert!(response_is_ok(&resp), "response: {:?}", resp);
    let json = serde_json::to_string(&resp).unwrap();
    assert!(
        json.contains("mode:dmr"),
        "status reply should round-trip into result: {json}"
    );
}

#[test]
fn p25_unlink_sends_talkgroup_9999() {
    let (sock, port) = bind_local_udp();
    sock.set_read_timeout(Some(Duration::from_millis(500))).unwrap();

    let (tx, rx) = mpsc::channel::<Vec<u8>>();
    let t = thread::spawn(move || {
        let mut buf = [0u8; 1024];
        if let Ok((n, _)) = sock.recv_from(&mut buf) {
            tx.send(buf[..n].to_vec()).unwrap();
        }
    });

    let resp = remote_command::handle(
        9,
        RcArgs {
            daemon: DaemonSlug::P25gateway,
            port,
            verb: RcVerb::P25Unlink,
            address: Some("127.0.0.1".into()),
        },
    );
    assert!(response_is_ok(&resp), "response: {:?}", resp);

    t.join().expect("fake p25gw thread");
    let bytes = rx.recv_timeout(Duration::from_secs(1)).expect("recv");
    assert_eq!(bytes, b"TalkGroup 9999");
}

#[test]
fn wrong_daemon_verb_rejected_before_udp_send() {
    // No fake daemon — if the pairing check failed to fire we'd hang on
    // recv. Short-timeout request ensures the handler returns fast because
    // the firewall rejected the verb/daemon combination.
    let resp = remote_command::handle(
        10,
        RcArgs {
            daemon: DaemonSlug::Dmrgateway,
            port: 1, // irrelevant, never dialled
            verb: RcVerb::YsfUnlink,
            address: Some("127.0.0.1".into()),
        },
    );
    match resp {
        Response::Err { error, .. } => {
            assert!(
                error.contains("verb not allowed"),
                "error should name the pairing failure: {error}"
            );
        }
        other => panic!("expected Err; got {other:?}"),
    }
}

#[test]
fn mode_switch_delegates_to_remote_command_and_reshapes_result() {
    let (sock, port) = bind_local_udp();
    sock.set_read_timeout(Some(Duration::from_millis(500))).unwrap();

    let (tx, rx) = mpsc::channel::<Vec<u8>>();
    let t = thread::spawn(move || {
        let mut buf = [0u8; 1024];
        if let Ok((n, _)) = sock.recv_from(&mut buf) {
            tx.send(buf[..n].to_vec()).unwrap();
        }
    });

    let resp = mode_switch::handle(
        11,
        ModeSwitchArgs {
            mode: ModeSlug::Dmr,
            mmdvmhost_port: port,
            address: Some("127.0.0.1".into()),
        },
    );
    assert!(response_is_ok(&resp), "response: {:?}", resp);
    let json = serde_json::to_string(&resp).unwrap();
    assert!(
        json.contains("\"switched_to\":\"dmr\""),
        "ModeSwitch result should use wire_token: {json}"
    );

    t.join().expect("fake mmdvm thread");
    let bytes = rx.recv_timeout(Duration::from_secs(1)).expect("recv");
    assert_eq!(bytes, b"mode dmr");
}

#[test]
fn mode_switch_rejects_zero_port_without_any_udp_side_effect() {
    let resp = mode_switch::handle(
        12,
        ModeSwitchArgs {
            mode: ModeSlug::Idle,
            mmdvmhost_port: 0,
            address: None,
        },
    );
    match resp {
        Response::Err { error, .. } => {
            assert!(
                error.contains("port") && error.contains("non-zero"),
                "error should mention port validation: {error}"
            );
        }
        other => panic!("expected Err; got {other:?}"),
    }
}

#[test]
fn mode_flag_set_round_trips_under_custom_root() {
    let dir = tempdir().unwrap();
    let rt = mode_flag::ModeFlagRuntime {
        path_root: Some(dir.path().to_path_buf()),
    };

    // Create.
    let resp = mode_flag::handle_with_runtime(
        13,
        ModeFlagSetArgs {
            flag: ModeFlag::DmrNetDisabled(DmrNetworkId::new("BM").unwrap()),
            value: true,
        },
        &rt,
    );
    assert!(response_is_ok(&resp), "create: {:?}", resp);
    assert!(dir.path().join(".dmr-BM_disabled").exists());

    // Remove.
    let resp = mode_flag::handle_with_runtime(
        14,
        ModeFlagSetArgs {
            flag: ModeFlag::DmrNetDisabled(DmrNetworkId::new("BM").unwrap()),
            value: false,
        },
        &rt,
    );
    assert!(response_is_ok(&resp), "remove: {:?}", resp);
    assert!(!dir.path().join(".dmr-BM_disabled").exists());

    // Idempotent remove.
    let resp = mode_flag::handle_with_runtime(
        15,
        ModeFlagSetArgs {
            flag: ModeFlag::DmrNetDisabled(DmrNetworkId::new("BM").unwrap()),
            value: false,
        },
        &rt,
    );
    assert!(response_is_ok(&resp), "idempotent remove: {:?}", resp);
}
