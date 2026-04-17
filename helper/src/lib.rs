//! `sparq-helper` library surface.
//!
//! Exists so integration tests under `tests/` can drive the socket loop without
//! re-implementing the framing. The binary entry point lives in `main.rs`.

pub mod audit;
pub mod bootprep;
pub mod commands;
pub mod protocol;
pub mod socket;

pub use protocol::{Command, Response};
pub use socket::{serve, SocketConfig};
