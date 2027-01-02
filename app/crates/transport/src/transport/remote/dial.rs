mod dialled;
mod first_right;
mod host;
mod keep_first;
mod paired_host;
mod reached;
mod slower;

pub(crate) use dialled::Dialled;
pub(crate) use host::Host;
pub(crate) use keep_first::keep_first;
pub(crate) use paired_host::{PairedHost, bearer};
pub(crate) use reached::Reached;
pub(crate) use slower::Slower;

use std::io;
use std::time::Duration;

use rustls::pki_types::ServerName;
use socket2::{SockRef, TcpKeepalive};
use tokio::net::TcpStream;
use tokio_rustls::TlsConnector;
use tokio_rustls::client::TlsStream;

use crate::error::Error;
use crate::transport::remote::dial::first_right::first_right;
use crate::transport::remote::link::{Heard, SILENCE_LIMIT};
use crate::transport::remote::tls::pinned_client_config;

pub(crate) const SERVER_NAME: &str = "crowbar-remote";

const KEEPALIVE_IDLE: Duration = Duration::from_secs(15);

const KEEPALIVE_INTERVAL: Duration = Duration::from_secs(5);

pub(crate) async fn dial_any(hosts: Vec<Host>) -> Result<Dialled, Error> {
    let (dialled, _) = race(hosts, &Heard::default()).await?;
    Ok(dialled)
}

pub(crate) async fn race(
    hosts: Vec<Host>,
    heard: &Heard,
) -> Result<(Dialled, Slower<Dialled>), Error> {
    let calls = hosts.into_iter().map(|host| dial_one(host, heard.clone()));
    first_right(calls).await
}

async fn dial_one(
    host: Host,
    heard: Heard,
) -> Result<Dialled, Error> {
    let tls = dial(&host, &heard).await?;
    Ok(Dialled {
        endpoint: host.endpoint,
        tls,
    })
}

async fn dial(
    host: &Host,
    heard: &Heard,
) -> Result<TlsStream<TcpStream>, Error> {
    let dialled = heard.unless_silent(connect_pinned(host)).await;
    dialled.unwrap_or_else(|| {
        Err(Error::HostUnreachable(format!(
            "{} was silent for {SILENCE_LIMIT:?}",
            host.endpoint
        )))
    })
}

async fn connect_pinned(host: &Host) -> Result<TlsStream<TcpStream>, Error> {
    let unreachable = |why: String| Error::HostUnreachable(why);
    let tcp = host.endpoint.connect().await.map_err(unconnected)?;
    prepare(&SockRef::from(&tcp))
        .map_err(|e| unreachable(format!("cannot reach {}: {e}", host.endpoint)))?;
    let name = ServerName::try_from(SERVER_NAME).map_err(|e| unreachable(e.to_string()))?;
    let config = pinned_client_config(host.pin.clone()).map_err(|e| unreachable(e.to_string()))?;
    TlsConnector::from(config)
        .connect(name, tcp)
        .await
        .map_err(|e| handshake_failure(host, &e))
}

fn unconnected(error: Error) -> Error {
    match error {
        Error::LocalNetworkClosed { .. } => error,
        other => Error::HostUnreachable(other.to_string()),
    }
}

fn prepare(tcp: &SockRef<'_>) -> io::Result<()> {
    let keepalive = TcpKeepalive::new()
        .with_time(KEEPALIVE_IDLE)
        .with_interval(KEEPALIVE_INTERVAL);
    tcp.set_tcp_nodelay(true)?;
    tcp.set_tcp_keepalive(&keepalive)
}

fn handshake_failure(
    host: &Host,
    e: &io::Error,
) -> Error {
    let rejected = e
        .get_ref()
        .and_then(|inner| inner.downcast_ref::<rustls::Error>())
        .is_some_and(|tls| matches!(tls, rustls::Error::InvalidCertificate(_)));
    if rejected {
        return Error::IdentityChanged(format!(
            "{} does not hold the identity pinned as {} \u{2014} this host's identity changed ({e})",
            host.endpoint, host.pin
        ));
    }
    Error::HostUnreachable(format!("TLS handshake with {} failed: {e}", host.endpoint))
}

#[cfg(test)]
mod tests {
    use socket2::{Domain, Socket, Type};

    use super::*;

    type Trait = (&'static str, fn(&Socket) -> io::Result<bool>);

    const CASES: [Trait; 2] = [
        ("a small message waits for no answer", |socket| {
            socket.tcp_nodelay()
        }),
        ("a host that went silent is noticed", |socket| {
            socket.keepalive()
        }),
    ];

    #[test]
    fn a_connection_is_prepared_for_small_messages_and_long_silences() {
        let socket = Socket::new(Domain::IPV4, Type::STREAM, None).unwrap();
        prepare(&SockRef::from(&socket)).unwrap();
        for (name, has) in CASES {
            assert!(has(&socket).unwrap(), "{name}");
        }
    }

    #[test]
    fn a_closed_local_network_is_told_apart_from_an_outage() {
        let endpoint = || "10.0.0.2:1".to_owned();
        let source = || io::Error::from(io::ErrorKind::HostUnreachable);
        let closed = Error::LocalNetworkClosed {
            endpoint: endpoint(),
            source: source(),
        };
        let silent = Error::Unreachable {
            endpoint: endpoint(),
            source: source(),
        };
        assert!(matches!(
            unconnected(closed),
            Error::LocalNetworkClosed { .. }
        ));
        assert!(matches!(unconnected(silent), Error::HostUnreachable(_)));
    }

    #[test]
    fn a_certificate_the_verifier_rejected_is_an_identity_change_not_an_outage() {
        let host = Host {
            endpoint: crate::host::hosts::Endpoint::parse("1.2.3.4:1").unwrap(),
            pin: crate::transport::remote::tls::Pin::Paired([0; 32]),
        };
        let rejected = io::Error::other(rustls::Error::InvalidCertificate(
            rustls::CertificateError::ApplicationVerificationFailure,
        ));
        let broken = io::Error::new(io::ErrorKind::ConnectionReset, "reset");
        assert!(matches!(
            handshake_failure(&host, &rejected),
            Error::IdentityChanged(_)
        ));
        assert!(matches!(
            handshake_failure(&host, &broken),
            Error::HostUnreachable(_)
        ));
    }
}
