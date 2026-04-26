//! Integration coverage for the `HostlistsRefresh` handler. We drive it
//! through `commands::hostlists::handle_with_runtime` so we can point the
//! runtime at a tempdir and at a local HTTP fixture instead of the real
//! `hostfiles.w0chp.net`. The socket layer is already exercised by
//! `tests/roundtrip.rs`; this file focuses on the download → verify →
//! extract → atomic-install → merge-overrides pipeline.
//!
//! The fixture HTTP server is a tiny `std::net::TcpListener` loop — no
//! hyper, no tokio — kept deliberately minimal so a test fails for a
//! protocol reason rather than a framework bug. bzip2 encoding is done
//! with the pure-Rust `banzai` crate (dev-only; production never
//! encodes, only decodes via `bzip2-rs`).

#![cfg(unix)]

use std::collections::HashMap;
use std::fs;
use std::io::{BufRead, BufReader, BufWriter, Read, Write};
use std::net::{TcpListener, TcpStream};
use std::sync::Arc;
use std::thread;
use std::time::{Duration, SystemTime};

use sparq_helper::commands::hostlists::{handle_with_runtime, HostlistsRuntime};
use sparq_helper::protocol::{HostFileName, HostlistsRefreshArgs};
use tempfile::tempdir;

/// `Response` is `{ ok: bool, id: u64, error?: String, result?: Value }`
/// in wire form. We only need to probe `ok` + `error`/`result` here.
#[derive(serde::Deserialize, Debug)]
struct WireResp {
    ok: bool,
    #[serde(default)]
    error: Option<String>,
    #[serde(default)]
    result: Option<serde_json::Value>,
}

fn parse(resp: &sparq_helper::protocol::Response) -> WireResp {
    let s = serde_json::to_string(resp).unwrap();
    serde_json::from_str(&s).unwrap()
}

/// One URL path → canned response. The fixture server matches request
/// paths exactly and serves `body` with a fixed Content-Type.
type Routes = HashMap<String, Vec<u8>>;

struct Fixture {
    url: String,
    _handle: thread::JoinHandle<()>,
}

/// Spins up a blocking HTTP/1.1 server on 127.0.0.1:auto-port and returns
/// the base URL. The server serves each request from `routes` and drops
/// the connection after one response — adequate for the three GETs the
/// helper performs. The thread exits when the listener is dropped, which
/// happens when this function's `listener` is moved into the closure.
fn spawn_fixture(routes: Routes) -> Fixture {
    let listener = TcpListener::bind("127.0.0.1:0").expect("bind");
    listener
        .set_nonblocking(false)
        .expect("set_nonblocking(false)");
    let addr = listener.local_addr().expect("local_addr");
    let routes = Arc::new(routes);

    let handle = thread::spawn(move || {
        // Accept for a bounded duration so a runaway test doesn't leak a
        // server thread if something panics before the final request.
        let deadline = std::time::Instant::now() + Duration::from_secs(15);
        listener
            .set_nonblocking(true)
            .expect("set_nonblocking(true)");
        while std::time::Instant::now() < deadline {
            match listener.accept() {
                Ok((stream, _)) => {
                    let r = Arc::clone(&routes);
                    thread::spawn(move || serve_one(stream, r));
                }
                Err(ref e) if e.kind() == std::io::ErrorKind::WouldBlock => {
                    thread::sleep(Duration::from_millis(10));
                }
                Err(_) => break,
            }
        }
    });

    Fixture {
        url: format!("http://{}", addr),
        _handle: handle,
    }
}

fn serve_one(mut stream: TcpStream, routes: Arc<Routes>) {
    stream.set_read_timeout(Some(Duration::from_secs(2))).ok();
    stream.set_write_timeout(Some(Duration::from_secs(2))).ok();

    // Parse a single HTTP/1.1 request line, e.g. `GET /hostfile-checksums HTTP/1.1`.
    let mut reader = BufReader::new(stream.try_clone().unwrap());
    let mut request_line = String::new();
    if reader.read_line(&mut request_line).is_err() {
        return;
    }
    let path = match request_line.split_whitespace().nth(1) {
        Some(p) => p.to_string(),
        None => return,
    };
    // Drain headers.
    let mut line = String::new();
    loop {
        line.clear();
        if reader.read_line(&mut line).is_err() || line == "\r\n" || line == "\n" {
            break;
        }
    }

    let (status, body) = match routes.get(&path) {
        Some(b) => ("200 OK", b.clone()),
        None => ("404 Not Found", Vec::new()),
    };
    let header = format!(
        "HTTP/1.1 {status}\r\nContent-Length: {}\r\nContent-Type: application/octet-stream\r\nConnection: close\r\n\r\n",
        body.len()
    );
    let _ = stream.write_all(header.as_bytes());
    let _ = stream.write_all(&body);
    let _ = stream.flush();
}

/// Build a tar archive in memory with the given basename → bytes map.
/// Entries are written with mode 0644 and no path prefix, matching the
/// real bundle's layout.
fn make_tar(entries: &[(&str, &[u8])]) -> Vec<u8> {
    let mut builder = tar::Builder::new(Vec::new());
    for (name, data) in entries {
        let mut hdr = tar::Header::new_gnu();
        hdr.set_size(data.len() as u64);
        hdr.set_mode(0o644);
        hdr.set_mtime(
            SystemTime::now()
                .duration_since(SystemTime::UNIX_EPOCH)
                .map(|d| d.as_secs())
                .unwrap_or(0),
        );
        hdr.set_cksum();
        builder.append_data(&mut hdr, name, *data).unwrap();
    }
    builder.into_inner().unwrap()
}

/// Compress the tar bytes with pure-Rust banzai. Returns a `.tar.bz2`
/// stream the helper can decode with `bzip2-rs`.
///
/// `banzai::encode` takes a `BufWriter<W>` by value (moved in) and does
/// not return it, so to recover the encoded bytes we share the inner
/// buffer through an `Rc<RefCell<Vec<u8>>>` and `Write` through a thin
/// shim. The reader side uses a `Cursor` because `encode` requires
/// `R: io::BufRead`.
fn bzip2_encode(data: &[u8]) -> Vec<u8> {
    use std::cell::RefCell;
    use std::io;
    use std::rc::Rc;

    struct Shared(Rc<RefCell<Vec<u8>>>);
    impl io::Write for Shared {
        fn write(&mut self, buf: &[u8]) -> io::Result<usize> {
            self.0.borrow_mut().extend_from_slice(buf);
            Ok(buf.len())
        }
        fn flush(&mut self) -> io::Result<()> {
            Ok(())
        }
    }

    let sink: Rc<RefCell<Vec<u8>>> = Rc::new(RefCell::new(Vec::new()));
    let writer = BufWriter::new(Shared(Rc::clone(&sink)));
    banzai::encode(io::Cursor::new(data), writer, 9).expect("banzai encode");
    // After encode drops the BufWriter, any buffered bytes are flushed
    // into `sink`. We still own the only remaining strong reference.
    Rc::try_unwrap(sink).expect("sink still shared").into_inner()
}

fn hex_sha256(bytes: &[u8]) -> String {
    // Re-implement locally so the integration test is self-contained.
    // Matches what the helper computes internally.
    use sha256_inline::hex;
    hex(bytes)
}

// Minimal SHA-256 for the test — same algorithm as helper's.
mod sha256_inline {
    const K: [u32; 64] = [
        0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4,
        0xab1c5ed5, 0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe,
        0x9bdc06a7, 0xc19bf174, 0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f,
        0x4a7484aa, 0x5cb0a9dc, 0x76f988da, 0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7,
        0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967, 0x27b70a85, 0x2e1b2138, 0x4d2c6dfc,
        0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85, 0xa2bfe8a1, 0xa81a664b,
        0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070, 0x19a4c116,
        0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
        0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7,
        0xc67178f2,
    ];

    pub fn hex(msg: &[u8]) -> String {
        let mut h: [u32; 8] = [
            0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab,
            0x5be0cd19,
        ];
        let bit_len = (msg.len() as u64).wrapping_mul(8);
        let mut padded = Vec::with_capacity(msg.len() + 72);
        padded.extend_from_slice(msg);
        padded.push(0x80);
        while padded.len() % 64 != 56 {
            padded.push(0);
        }
        padded.extend_from_slice(&bit_len.to_be_bytes());

        for chunk in padded.chunks_exact(64) {
            let mut w = [0u32; 64];
            for i in 0..16 {
                w[i] = u32::from_be_bytes([
                    chunk[i * 4],
                    chunk[i * 4 + 1],
                    chunk[i * 4 + 2],
                    chunk[i * 4 + 3],
                ]);
            }
            for i in 16..64 {
                let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
                let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
                w[i] = w[i - 16]
                    .wrapping_add(s0)
                    .wrapping_add(w[i - 7])
                    .wrapping_add(s1);
            }
            let (mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut hh) =
                (h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]);
            for i in 0..64 {
                let s1 = e.rotate_right(6) ^ e.rotate_right(11) ^ e.rotate_right(25);
                let ch = (e & f) ^ (!e & g);
                let t1 = hh
                    .wrapping_add(s1)
                    .wrapping_add(ch)
                    .wrapping_add(K[i])
                    .wrapping_add(w[i]);
                let s0 = a.rotate_right(2) ^ a.rotate_right(13) ^ a.rotate_right(22);
                let mj = (a & b) ^ (a & c) ^ (b & c);
                let t2 = s0.wrapping_add(mj);
                hh = g;
                g = f;
                f = e;
                e = d.wrapping_add(t1);
                d = c;
                c = b;
                b = a;
                a = t1.wrapping_add(t2);
            }
            h[0] = h[0].wrapping_add(a);
            h[1] = h[1].wrapping_add(b);
            h[2] = h[2].wrapping_add(c);
            h[3] = h[3].wrapping_add(d);
            h[4] = h[4].wrapping_add(e);
            h[5] = h[5].wrapping_add(f);
            h[6] = h[6].wrapping_add(g);
            h[7] = h[7].wrapping_add(hh);
        }
        let mut s = String::with_capacity(64);
        for v in &h {
            for b in v.to_be_bytes() {
                s.push_str(&format!("{:02x}", b));
            }
        }
        s
    }
}

/// Synthesise a bundle that contains `(name, bytes)` pairs plus a
/// matching manifest. Returns `(manifest_text, bundle_bz2_bytes)`.
fn make_bundle(entries: &[(&str, &[u8])]) -> (String, Vec<u8>) {
    let mut manifest = String::new();
    for (name, data) in entries {
        manifest.push_str(&format!("{}  {}\n", hex_sha256(data), name));
    }
    let tar_bytes = make_tar(entries);
    let bz2 = bzip2_encode(&tar_bytes);
    (manifest, bz2)
}

fn base_runtime(dir: &std::path::Path, url: String) -> HostlistsRuntime {
    HostlistsRuntime {
        upstream_url: Some(url),
        install_dir: Some(dir.join("install")),
        overrides_dir: Some(dir.join("overrides")),
        run_marker: Some(dir.join("marker")),
        audit_log: Some(dir.join("audit.log")),
    }
}

#[test]
fn happy_path_fetches_verifies_and_installs() {
    let dir = tempdir().expect("tempdir");
    // Construct a minimal bundle with just YSFHosts.txt + DMR_Hosts.txt.
    let ysf = b"# YSF\n00001;TEST;1.2.3.4;42000\n".to_vec();
    let dmr = b"# DMR\nBM_1234 bm 1.2.3.4 62031 password\n".to_vec();
    let (manifest, bundle) = make_bundle(&[("YSFHosts.txt", &ysf), ("DMR_Hosts.txt", &dmr)]);

    let mut routes: Routes = HashMap::new();
    routes.insert("/hostfile-checksums".into(), manifest.into_bytes());
    routes.insert("/wpsd-hostfiles.tar.bz2".into(), bundle);
    let fix = spawn_fixture(routes);

    let rt = base_runtime(dir.path(), fix.url.clone());
    let args = HostlistsRefreshArgs {
        force: true,
        files: Some(vec![HostFileName::YsfHosts, HostFileName::DmrHosts]),
    };
    let resp = handle_with_runtime(1, args, &rt);
    let parsed = parse(&resp);
    assert!(parsed.ok, "expected ok, got error={:?}", parsed.error);

    let ysf_installed =
        fs::read_to_string(dir.path().join("install").join("YSFHosts.txt")).unwrap();
    assert!(ysf_installed.contains("00001;TEST"));
    let dmr_installed =
        fs::read_to_string(dir.path().join("install").join("DMR_Hosts.txt")).unwrap();
    assert!(dmr_installed.contains("BM_1234"));

    // Marker should now exist (4 h floor).
    assert!(dir.path().join("marker").exists(), "marker not written");

    // Audit log must have one ok=true line for HostlistsRefresh.
    let audit = fs::read_to_string(dir.path().join("audit.log")).unwrap();
    assert!(audit.contains("\"cmd\":\"HostlistsRefresh\""));
    assert!(audit.contains("\"ok\":true"));

    let result = parsed.result.expect("result present");
    let files_updated = result["files_updated"]
        .as_array()
        .expect("files_updated array");
    assert_eq!(files_updated.len(), 2);
    assert_eq!(result["sha256_verified"], serde_json::Value::Bool(true));
}

#[test]
fn sha_mismatch_aborts_and_installs_nothing() {
    let dir = tempdir().expect("tempdir");
    let ysf = b"# YSF genuine\n00001;TEST;1.2.3.4;42000\n".to_vec();
    // Build manifest claiming the genuine hash, but serve tampered bytes.
    let tampered = b"# YSF tampered\n99999;EVIL;9.9.9.9;99999\n".to_vec();
    let mut manifest = String::new();
    manifest.push_str(&format!("{}  YSFHosts.txt\n", hex_sha256(&ysf)));
    let tar_bytes = make_tar(&[("YSFHosts.txt", &tampered)]);
    let bundle = bzip2_encode(&tar_bytes);

    let mut routes: Routes = HashMap::new();
    routes.insert("/hostfile-checksums".into(), manifest.into_bytes());
    routes.insert("/wpsd-hostfiles.tar.bz2".into(), bundle);
    let fix = spawn_fixture(routes);

    let rt = base_runtime(dir.path(), fix.url.clone());
    let args = HostlistsRefreshArgs {
        force: true,
        files: Some(vec![HostFileName::YsfHosts]),
    };
    let resp = handle_with_runtime(2, args, &rt);
    let parsed = parse(&resp);
    assert!(!parsed.ok, "expected error, got result={:?}", parsed.result);
    let err = parsed.error.unwrap_or_default();
    assert!(err.contains("sha256 mismatch"), "unexpected error: {err:?}");
    // Nothing should have been installed.
    assert!(
        !dir.path().join("install").join("YSFHosts.txt").exists(),
        "file installed despite hash failure",
    );
    // Marker should NOT have been touched (the pipeline aborted).
    assert!(
        !dir.path().join("marker").exists(),
        "marker touched despite hash failure",
    );
}

#[test]
fn cadence_floor_blocks_non_forced_refresh() {
    let dir = tempdir().expect("tempdir");
    // Pre-populate a recent marker so the 4h floor kicks in.
    fs::write(dir.path().join("marker"), b"").unwrap();

    // Point at an intentionally-unreachable upstream — we must be
    // blocked before any fetch happens.
    let rt = base_runtime(dir.path(), "http://127.0.0.1:1/unused".to_string());
    let args = HostlistsRefreshArgs {
        force: false,
        files: None,
    };
    let resp = handle_with_runtime(3, args, &rt);
    let parsed = parse(&resp);
    assert!(!parsed.ok);
    let err = parsed.error.unwrap_or_default();
    assert!(err.contains("cadence floor"), "unexpected error: {err:?}");
}

#[test]
fn override_file_is_merged_after_install() {
    let dir = tempdir().expect("tempdir");
    let ysf = b"# YSF\n00001;CANON;1.2.3.4;42000\n".to_vec();
    let (manifest, bundle) = make_bundle(&[("YSFHosts.txt", &ysf)]);

    let mut routes: Routes = HashMap::new();
    routes.insert("/hostfile-checksums".into(), manifest.into_bytes());
    routes.insert("/wpsd-hostfiles.tar.bz2".into(), bundle);
    let fix = spawn_fixture(routes);

    // Seed an override: one line that already exists verbatim + one new.
    let ov_dir = dir.path().join("overrides");
    fs::create_dir_all(&ov_dir).unwrap();
    fs::write(
        ov_dir.join("YSFHosts.txt"),
        "# operator additions\n00001;CANON;1.2.3.4;42000\n99999;LOCAL;10.0.0.5;42000\n",
    )
    .unwrap();

    let rt = base_runtime(dir.path(), fix.url.clone());
    let args = HostlistsRefreshArgs {
        force: true,
        files: Some(vec![HostFileName::YsfHosts]),
    };
    let resp = handle_with_runtime(4, args, &rt);
    let parsed = parse(&resp);
    assert!(parsed.ok, "got error={:?}", parsed.error);

    let installed = fs::read_to_string(dir.path().join("install").join("YSFHosts.txt")).unwrap();
    // Canonical line present exactly once; override line appended.
    assert_eq!(installed.matches("00001;CANON").count(), 1);
    assert!(installed.contains("99999;LOCAL"));
}

// Keep the reader+read imports live even on toolchains that strip
// unused `use` warnings — we reach them inside `serve_one`.
#[allow(dead_code)]
fn _touch_reader(mut r: impl Read) -> std::io::Result<()> {
    let mut buf = Vec::new();
    r.read_to_end(&mut buf).map(|_| ())
}
