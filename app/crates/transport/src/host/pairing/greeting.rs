use std::fmt::Display;
use std::future::Future;
use std::time::Duration;

use http::{Method, Request, Response};
use protocol::{Handshake, hello_target};
use tokio::net::TcpStream;
use tokio_rustls::client::TlsStream;

use crate::error::Error;
use crate::host::hosts::Endpoint;
use crate::host::pairing::greeted::Greeted;
use crate::transport::{
    CertificateDigest, Channel, Host, REMOTE_BODY_LIMIT, certificate_digest, dial_any,
    open_channel, send,
};

const PAIR_TIMEOUT: Duration = Duration::from_secs(30);

async fn greet(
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

pub(crate) async fn greeted(hosts: Vec<Host>) -> Result<Greeted, Error> {
    let dialled = dial_any(hosts).await?;
    let endpoint = dialled.endpoint;
    let pin =
        peer_digest(&dialled.tls).ok_or_else(|| Error::NoCertificate(endpoint.to_string()))?;
    let mut channel = open_channel(Box::new(dialled.tls))
        .await
        .map_err(|source| Error::PairExchange {
            endpoint: endpoint.to_string(),
            source: Box::new(source),
        })?;
    greet(&mut channel, &endpoint).await?;
    Ok(Greeted {
        endpoint,
        channel,
        pin,
    })
}

fn peer_digest(tls: &TlsStream<TcpStream>) -> Option<CertificateDigest> {
    let chain = tls.get_ref().1.peer_certificates()?;
    chain.first().map(|cert| certificate_digest(cert))
}

pub(crate) async fn within_deadline<T>(
    called: &impl Display,
    step: impl Future<Output = Result<T, Error>>,
) -> Result<T, Error> {
    let paired = tokio::time::timeout(PAIR_TIMEOUT, step).await;
    paired.map_err(|deadline| Error::PairTimeout {
        endpoint: called.to_string(),
        deadline,
    })?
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
