use protocol::{hello_target, Handshake};
use tauri::http;

use crate::host::error::HostError;
use crate::net::api_proxy::channel::{send, Channel};
use crate::net::api_proxy::remote::REMOTE_BODY_LIMIT;

pub(super) async fn greet(
    channel: &mut Channel,
    endpoint: &str,
) -> Result<(), HostError> {
    let request = http::Request::builder()
        .method(http::Method::GET)
        .uri(hello_target())
        .body(Vec::new())
        .map_err(HostError::BadRequest)?;
    let resp = send(channel, request, REMOTE_BODY_LIMIT)
        .await
        .map_err(|source| HostError::PairingTransport {
            endpoint: endpoint.to_owned(),
            source,
        })?;
    admitted(&resp)
}

fn admitted(resp: &http::Response<Vec<u8>>) -> Result<(), HostError> {
    match Handshake::read(resp.status().as_u16(), resp.body()) {
        Some(Handshake::Welcomed(_)) => Ok(()),
        Some(Handshake::UpdateRequired) => Err(HostError::HostOutdated),
        None => Err(HostError::pairing_refused(
            resp.status(),
            "the hello was declined",
        )),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const HELLO: &str = r#"{"success":true,"data":{"min-client-revision":1}}"#;

    type Case = (u16, &'static str, Option<&'static str>);

    const CASES: [Case; 4] = [
        (200, HELLO, None),
        (200, "<!doctype html>", Some("Update Crowbar on this host")),
        (426, "", Some("Update Crowbar on this host")),
        (
            503,
            "",
            Some("the host refused pairing (503 Service Unavailable): the hello was declined"),
        ),
    ];

    #[test]
    fn only_a_host_with_a_current_hello_is_admitted() {
        for (status, body, refusal) in CASES {
            let resp = http::Response::builder()
                .status(status)
                .body(body.as_bytes().to_vec())
                .unwrap();
            let outcome = admitted(&resp).err().map(|error| error.to_string());
            assert_eq!(outcome.as_deref(), refusal, "{status} {body}");
        }
    }
}
