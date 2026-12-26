use protocol::{Handshake, UPDATE_THIS_HOST, hello_target};

use crate::error::{Error, Result};
use crate::request::client::{Call, Client, Envelope, proxy_failure};

const UPGRADE_REQUIRED: u16 = 426;

impl Client {
    pub async fn hello(&self) -> Result<Handshake> {
        let path = hello_target();
        let response = self.answer(Call::get(path.clone())).await?;
        if let Some(refusal) = proxy_failure::refusal(&path, &response) {
            return Err(refusal);
        }
        if let Some(handshake) = Handshake::read(response.status(), response.body()) {
            return Ok(handshake);
        }
        Envelope::unwrap(&path, &response).map(|_| Handshake::UpdateRequired)
    }
}

pub(crate) fn update_required_refusal() -> Error {
    Error::Refused {
        path: hello_target(),
        status: UPGRADE_REQUIRED,
        code: None,
        message: UPDATE_THIS_HOST.to_owned(),
        data: Box::default(),
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::HostId;

    use super::*;
    use crate::fake_daemon::FakeDaemon;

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

    #[test]
    fn the_hello_goes_out_with_the_revision_and_features_the_app_understands() {
        let daemon = FakeDaemon::shared();
        daemon.ok(
            HELLO.0,
            HELLO.1,
            r#"{"min-client-revision":1,"features":[]}"#,
        );
        assert_eq!(handshake(&daemon).unwrap(), Handshake::Welcomed(Vec::new()));
        let seen = daemon.seen();
        assert_eq!(seen.len(), 1);
        assert_eq!(seen[0].path, HELLO.1);
    }

    #[test]
    fn a_host_outside_the_window_or_without_a_hello_asks_for_an_update() {
        let newer = FakeDaemon::shared();
        newer.ok(HELLO.0, HELLO.1, r#"{"min-client-revision":2}"#);
        let cases = [
            ("below the minimum revision", newer),
            (
                "a dev build answering in plain text",
                answering(404, "404 page not found"),
            ),
            (
                "release build fallback page",
                answering(200, "<!doctype html><html></html>"),
            ),
        ];
        for (name, daemon) in cases {
            let outcome = handshake(&daemon).unwrap();
            assert_eq!(outcome, Handshake::UpdateRequired, "{name}");
        }
    }

    #[test]
    fn only_features_both_sides_list_are_enabled() {
        let daemon = FakeDaemon::shared();
        let hello = r#"{"min-client-revision":1,"features":["pane-modal","other"]}"#;
        daemon.ok(HELLO.0, HELLO.1, hello);
        let enabled = Handshake::Welcomed(vec!["pane-modal".to_owned()]);
        assert_eq!(handshake(&daemon).unwrap(), enabled);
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
        assert_eq!(refusal.to_string(), UPDATE_THIS_HOST);
        assert!(matches!(refusal, Error::Refused { status: 426, .. }));
    }
}
