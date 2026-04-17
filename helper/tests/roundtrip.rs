//! Integration test: bring up the listener in-process, connect a client,
//! exchange a `ping` round-trip. Gated to Unix — Tokio's `UnixListener` is
//! present on Windows 10+ but the filesystem semantics (tempdir bind) differ
//! enough that we'd rather prove the contract on the real target.

#![cfg(unix)]

use std::sync::Arc;
use std::time::Duration;

use sparq_helper::{serve, SocketConfig};
use tempfile::tempdir;
use tokio::io::{AsyncBufReadExt, AsyncWriteExt, BufReader};
use tokio::net::UnixStream;
use tokio::sync::Notify;
use tokio::time::timeout;

#[tokio::test(flavor = "current_thread")]
async fn ping_roundtrip() {
    let dir = tempdir().expect("tempdir");
    let socket_path = dir.path().join("helper.sock");
    let cfg = SocketConfig::new(socket_path.clone());

    let shutdown = Arc::new(Notify::new());
    let shutdown_clone = Arc::clone(&shutdown);

    let server = tokio::spawn(async move {
        serve(cfg, shutdown_clone).await.expect("serve");
    });

    // Poll briefly until the socket exists before we try to connect.
    let mut stream = None;
    for _ in 0..50 {
        if socket_path.exists() {
            if let Ok(s) = UnixStream::connect(&socket_path).await {
                stream = Some(s);
                break;
            }
        }
        tokio::time::sleep(Duration::from_millis(20)).await;
    }
    let stream = stream.expect("connect to helper");

    let (read_half, mut write_half) = stream.into_split();
    let mut reader = BufReader::new(read_half);

    write_half
        .write_all(b"{\"cmd\":\"ping\",\"id\":1}\n")
        .await
        .expect("write request");

    let mut line = String::new();
    timeout(Duration::from_secs(2), reader.read_line(&mut line))
        .await
        .expect("read timeout")
        .expect("read ok");

    assert_eq!(line.trim_end(), r#"{"ok":true,"id":1}"#);

    // Second request on same connection: stub variant should return
    // unimplemented, not close the socket.
    write_half
        .write_all(b"{\"cmd\":\"wifi_scan\",\"id\":2}\n")
        .await
        .expect("write stub request");
    line.clear();
    timeout(Duration::from_secs(2), reader.read_line(&mut line))
        .await
        .expect("read2 timeout")
        .expect("read2 ok");
    assert_eq!(line.trim_end(), r#"{"ok":false,"id":2,"error":"unimplemented"}"#);

    // Malformed JSON: error response, connection stays up.
    write_half
        .write_all(b"this is not json\n")
        .await
        .expect("write garbage");
    line.clear();
    timeout(Duration::from_secs(2), reader.read_line(&mut line))
        .await
        .expect("read3 timeout")
        .expect("read3 ok");
    assert!(
        line.contains(r#""ok":false"#) && line.contains(r#""id":0"#),
        "unexpected malformed response: {line}"
    );

    // Drop the client then ask the server to shut down.
    drop(write_half);
    drop(reader);
    shutdown.notify_waiters();
    timeout(Duration::from_secs(2), server)
        .await
        .expect("server shutdown timeout")
        .expect("server task");
}
