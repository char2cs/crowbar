mod answer;
mod handshake;
mod hello_dial;

pub use handshake::Handshake;
pub use hello_dial::HelloDial;

use crate::error::{Error, Result};
use crate::link::host_failure::HostFailure;
use crate::request::client::{Call, Client};

pub(crate) const UPDATE_REQUIRED: &str = "Update Crowbar on this host";

const CLIENT_REVISION: u32 = 1;
const CLIENT_FEATURES: [&str; 2] = ["pane-modal", "constraints"];
const HELLO_PATH: &str = "/v1/hello";
const NOT_FOUND: u16 = 404;
const UPGRADE_REQUIRED: u16 = 426;

impl Client {
    pub async fn hello(&self) -> Result<Handshake> {
        let features = CLIENT_FEATURES.join(",");
        let path = format!("{HELLO_PATH}?client-revision={CLIENT_REVISION}&features={features}");
        match self.send(Call::get(path)).await {
            Ok(data) => Ok(Handshake::of(data)),
            Err(error) if is_not_a_hello(&error) => Ok(Handshake::UpdateRequired),
            Err(error) => Err(error),
        }
    }
}

fn is_not_a_hello(error: &Error) -> bool {
    match error {
        Error::Body { .. } | Error::Json { .. } => true,
        Error::Refused { status, .. } => match HostFailure::of(error) {
            Some(HostFailure::UpdateRequired) => true,
            Some(_) => false,
            None => *status == NOT_FOUND,
        },
        _ => false,
    }
}

pub(crate) fn update_required_refusal() -> Error {
    Error::Refused {
        path: HELLO_PATH.to_owned(),
        status: UPGRADE_REQUIRED,
        code: None,
        message: UPDATE_REQUIRED.to_owned(),
        data: Box::default(),
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::HostId;

    use super::*;
    use crate::test_support::FakeDaemon;

    const HELLO: (&str, &str) = (
        "GET",
        "/v1/hello?client-revision=1&features=pane-modal,constraints",
    );

    fn handshake(daemon: &Arc<FakeDaemon>) -> Result<Handshake> {
        let host = HostId::new("lab").unwrap();
        let client = Client::new(Arc::<FakeDaemon>::clone(daemon), host);
        tokio::runtime::Builder::new_current_thread()
            .build()
            .unwrap()
            .block_on(client.hello())
    }

    fn answering(
        status: u16,
        body: &str,
    ) -> Arc<FakeDaemon> {
        let daemon = FakeDaemon::shared();
        daemon.answer(HELLO, status, body);
        daemon
    }

    fn json_hello(
        minimum: u32,
        features: &str,
    ) -> Arc<FakeDaemon> {
        let data = format!(r#"{{"min-client-revision":{minimum},"features":{features}}}"#);
        let daemon = FakeDaemon::shared();
        daemon.ok(HELLO.0, HELLO.1, &data);
        daemon
    }

    #[test]
    fn only_features_both_sides_list_are_enabled() {
        let cases = [
            (r#"["pane-modal"]"#, vec!["pane-modal"]),
            (
                r#"["constraints","pane-modal","other"]"#,
                vec!["constraints", "pane-modal"],
            ),
            ("[]", vec![]),
        ];
        for (offered, enabled) in cases {
            let shared = handshake(&json_hello(1, offered)).unwrap();
            let enabled = enabled.into_iter().map(str::to_owned).collect();
            assert_eq!(shared, Handshake::Welcomed(enabled), "{offered}");
        }
    }

    #[test]
    fn the_hello_goes_out_with_the_revision_and_features_the_app_understands() {
        let daemon = json_hello(1, "[]");
        handshake(&daemon).unwrap();
        let seen = daemon.seen();
        assert_eq!(seen.len(), 1);
        assert_eq!(seen[0].path, HELLO.1);
    }

    #[test]
    fn a_host_outside_the_window_or_without_a_hello_asks_for_an_update() {
        let upgrade = r#"{"success":false,"error":"Update Crowbar on this host"}"#;
        let cases = [
            ("below the minimum revision", json_hello(2, "[]")),
            ("dev build without the route", FakeDaemon::shared()),
            (
                "release build fallback page",
                answering(200, "<!doctype html><html></html>"),
            ),
            ("release build fallback with no body", answering(200, "")),
            (
                "json of another shape",
                answering(200, r#"{"success":true,"data":{"ok":1}}"#),
            ),
            ("426", answering(426, upgrade)),
        ];
        for (name, daemon) in cases {
            let outcome = handshake(&daemon).unwrap();
            assert_eq!(outcome, Handshake::UpdateRequired, "{name}");
        }
    }

    #[test]
    fn trouble_reaching_the_host_is_a_failure_not_an_update_request() {
        let unreachable = FakeDaemon::shared();
        unreachable.proxied(HELLO, 503, protocol::HOST_UNREACHABLE);
        let cases = [
            ("unreachable", unreachable),
            (
                "unauthorised",
                answering(401, r#"{"success":false,"error":"no"}"#),
            ),
            (
                "server error",
                answering(500, r#"{"success":false,"error":"boom"}"#),
            ),
        ];
        for (name, daemon) in cases {
            assert!(handshake(&daemon).is_err(), "{name}");
        }
    }

    #[test]
    fn the_refusal_for_an_outdated_host_is_a_426_in_the_hosts_words() {
        let refusal = update_required_refusal();
        assert_eq!(refusal.to_string(), UPDATE_REQUIRED);
        assert!(matches!(refusal, Error::Refused { status: 426, .. }));
    }
}
