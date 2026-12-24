use http::{Method, Request, Response};
use protocol::{Handshake, hello_target};

use crate::error::Error;
use crate::host::hosts::Endpoint;
use crate::transport::{Channel, REMOTE_BODY_LIMIT, send};

pub(super) async fn greet(
    channel: &mut Channel,
    endpoint: &Endpoint,
) -> Result<(), Error> {
    let exchange_failed = |source| Error::PairExchange {
        endpoint: endpoint.to_string(),
        source: Box::new(source),
    };
    let request = Request::builder()
        .method(Method::GET)
        .uri(hello_target())
        .body(Vec::new())
        .map_err(|e| exchange_failed(Error::bad_request(e)))?;
    let response = send(channel, request, REMOTE_BODY_LIMIT)
        .await
        .map_err(exchange_failed)?;
    admitted(&response)
}

fn admitted(response: &Response<Vec<u8>>) -> Result<(), Error> {
    let status = response.status().as_u16();
    match Handshake::read(status, response.body()) {
        Some(Handshake::Welcomed(_)) => Ok(()),
        Some(Handshake::UpdateRequired) => Err(Error::HostOutdated),
        None => Err(Error::Refused {
            status,
            reason: "the hello was declined".to_owned(),
        }),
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
            Some("the host refused (503): the hello was declined"),
        ),
    ];

    #[test]
    fn only_a_host_with_a_current_hello_is_admitted() {
        for (status, body, refusal) in CASES {
            let mut response = Response::new(body.as_bytes().to_vec());
            *response.status_mut() = http::StatusCode::from_u16(status).unwrap();
            let outcome = admitted(&response).err().map(|error| error.to_string());
            assert_eq!(outcome.as_deref(), refusal, "{status} {body}");
        }
    }
}
