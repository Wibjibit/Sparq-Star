//! `ping` handler — the only implemented command in Phase 1.

use crate::protocol::Response;

pub fn handle(id: u64) -> Response {
    Response::ok(id)
}
