use std::sync::Arc;

use crate::http_daemon::{Handler, NEVER_ANSWERS};

const HELLO: &str = r#"{"success":true,"data":{"min-client-revision":1,"features":[]}}"#;
const PAIRED: &str = r#"{"data":{"token":"tok-1","clientId":"c1","name":"Studio Mac"}}"#;

pub(crate) const RIGHT: &str = "482913";
pub(crate) const USED: &str = "000401";
pub(crate) const CONNECTIONS_OFF: &str = "000409";
pub(crate) const SILENT: &str = "000000";

fn redeemed(body: &[u8]) -> (u16, &'static str) {
    match String::from_utf8_lossy(body) {
        text if text.contains(RIGHT) => (200, PAIRED),
        text if text.contains(USED) => (401, r#"{"error":"pairing code is not valid"}"#),
        text if text.contains(CONNECTIONS_OFF) => {
            (409, r#"{"error":"device connections are off"}"#)
        },
        text if text.contains(SILENT) => (NEVER_ANSWERS, ""),
        _ => (403, r#"{"error":"not now"}"#),
    }
}

pub(crate) fn computer() -> Handler {
    Arc::new(|seen| {
        let (status, body) = match (seen.method.as_str(), seen.target.as_str()) {
            ("GET", target) if target.starts_with("/v1/hello?") => (200, HELLO),
            ("POST", "/v1/pair") => redeemed(&seen.body),
            _ => (401, "{}"),
        };
        (status, vec![], body.to_owned())
    })
}
