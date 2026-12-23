use serde_json::Value;

use crate::proxy::hello::answer::Answer;
use crate::proxy::hello::{CLIENT_FEATURES, CLIENT_REVISION};

const FIRST_ERROR_STATUS: u16 = 400;
const NOT_FOUND: u16 = 404;
const UPGRADE_REQUIRED: u16 = 426;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Handshake {
    Welcomed(Vec<String>),
    UpdateRequired,
}

impl Handshake {
    pub fn read(
        status: u16,
        body: &[u8],
    ) -> Option<Self> {
        if status == NOT_FOUND || status == UPGRADE_REQUIRED {
            return Some(Self::UpdateRequired);
        }
        (status < FIRST_ERROR_STATUS).then(|| Self::of(body))
    }

    fn of(body: &[u8]) -> Self {
        let Ok(mut reply) = serde_json::from_slice::<Value>(body) else {
            return Self::UpdateRequired;
        };
        if reply.get("success") != Some(&Value::Bool(true)) {
            return Self::UpdateRequired;
        }
        let data = reply.get_mut("data").map(Value::take).unwrap_or_default();
        let Ok(answer) = serde_json::from_value::<Answer>(data) else {
            return Self::UpdateRequired;
        };
        if CLIENT_REVISION < answer.min_client_revision {
            return Self::UpdateRequired;
        }
        let shared = answer
            .features
            .into_iter()
            .filter(|feature| CLIENT_FEATURES.contains(&feature.as_str()))
            .collect();
        Self::Welcomed(shared)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn hello(data: &str) -> String {
        format!(r#"{{"success":true,"data":{data}}}"#)
    }

    fn welcomed(features: &[&str]) -> Option<Handshake> {
        let features = features.iter().map(|&name| name.to_owned()).collect();
        Some(Handshake::Welcomed(features))
    }

    #[test]
    fn a_hello_inside_the_window_enables_only_the_features_both_sides_list() {
        let cases = [
            (r#"["pane-modal"]"#, vec!["pane-modal"]),
            (
                r#"["constraints","pane-modal","other"]"#,
                vec!["constraints", "pane-modal"],
            ),
            ("[]", vec![]),
        ];
        for (offered, enabled) in cases {
            let body = hello(&format!(
                r#"{{"min-client-revision":1,"features":{offered}}}"#
            ));
            let read = Handshake::read(200, body.as_bytes());
            assert_eq!(read, welcomed(&enabled), "{offered}");
        }
    }

    #[test]
    fn a_host_outside_the_window_or_without_a_hello_is_older() {
        let newer = hello(r#"{"min-client-revision":2}"#);
        let other = hello(r#"{"ok":1}"#);
        let cases = [
            ("below the minimum revision", 200, newer.as_str()),
            ("dev build without the route", 404, "404 page not found"),
            ("an envelope 404", 404, r#"{"success":false,"error":"no"}"#),
            ("release build fallback page", 200, "<!doctype html>"),
            ("release build fallback with no body", 200, ""),
            ("json of another shape", 200, other.as_str()),
            ("an unsuccessful answer", 200, r#"{"success":false}"#),
            ("426", 426, ""),
        ];
        for (name, status, body) in cases {
            let read = Handshake::read(status, body.as_bytes());
            assert_eq!(read, Some(Handshake::UpdateRequired), "{name}");
        }
    }

    #[test]
    fn any_other_refusal_says_nothing_about_the_hosts_age() {
        for status in [401, 429, 500, 503] {
            assert_eq!(Handshake::read(status, b"{}"), None, "{status}");
        }
    }
}
