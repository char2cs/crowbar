use tokio::net::{TcpListener, TcpSocket};
use transport::PairingLink;

use crate::http_daemon::Handler;
use crate::tls_host::{TlsHost, identity};

type Built<T> = Result<T, Box<dyn std::error::Error>>;

#[derive(Clone, Copy)]
pub(crate) enum Address {
    Right,
    AnotherComputer,
    Nobody,
    Slow,
}

pub(crate) struct Street {
    pub(crate) right: TlsHost,
    pub(crate) another: TlsHost,
    nobody: TcpSocket,
    slow: TcpListener,
}

impl Street {
    pub(crate) async fn open(handler: Handler) -> Built<Self> {
        let nobody = TcpSocket::new_v4()?;
        nobody.bind(([127, 0, 0, 1], 0).into())?;
        let versions = [&rustls::version::TLS13];
        let another = TlsHost::start(identity()?, &versions, std::sync::Arc::clone(&handler));
        Ok(Self {
            another: another.await?,
            right: TlsHost::start(identity()?, &versions, handler).await?,
            nobody,
            slow: TcpListener::bind(("127.0.0.1", 0)).await?,
        })
    }

    pub(crate) fn endpoint(
        &self,
        address: Address,
    ) -> std::io::Result<String> {
        match address {
            Address::Right => Ok(self.right.endpoint()),
            Address::AnotherComputer => Ok(self.another.endpoint()),
            Address::Slow => Ok(self.slow.local_addr()?.to_string()),
            Address::Nobody => Ok(self.nobody.local_addr()?.to_string()),
        }
    }

    pub(crate) fn link(
        &self,
        addresses: &[Address],
        code: &str,
    ) -> Built<PairingLink> {
        Ok(PairingLink::parse(&self.link_text(addresses, code)?)?)
    }

    pub(crate) fn link_text(
        &self,
        addresses: &[Address],
        code: &str,
    ) -> std::io::Result<String> {
        let endpoints: std::io::Result<Vec<String>> = addresses
            .iter()
            .map(|address| self.endpoint(*address))
            .collect();
        let named = endpoints?.join("&a=");
        let fingerprint = digest_hex(&self.right.cert_der);
        Ok(format!(
            "crowbar://pair?a={named}&c={code}&f={fingerprint}&n=Studio%20Mac"
        ))
    }
}

fn digest_hex(certificate: &[u8]) -> String {
    use sha2::{Digest, Sha256};
    let digest = Sha256::digest(certificate);
    format!("{digest:x}")
}
