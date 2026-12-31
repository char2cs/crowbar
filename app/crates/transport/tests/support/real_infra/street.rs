use tokio::net::TcpListener;
use transport::PairingLink;

use crate::http_daemon::Handler;
use crate::tls_host::{TlsHost, identity};

type Built<T> = Result<T, Box<dyn std::error::Error>>;

#[derive(Clone, Copy)]
pub(crate) enum Address {
    Right,
    AnotherComputer,
    Nobody,
}

pub(crate) struct Street {
    pub(crate) right: TlsHost,
    pub(crate) another: TlsHost,
    nobody: std::net::SocketAddr,
}

impl Street {
    pub(crate) async fn open(handler: Handler) -> Built<Self> {
        let hanging_up = TcpListener::bind(("127.0.0.1", 0)).await?;
        let nobody = hanging_up.local_addr()?;
        tokio::spawn(hang_up(hanging_up));
        let versions = [&rustls::version::TLS13];
        let another = TlsHost::start(identity()?, &versions, std::sync::Arc::clone(&handler));
        Ok(Self {
            another: another.await?,
            right: TlsHost::start(identity()?, &versions, handler).await?,
            nobody,
        })
    }

    pub(crate) fn endpoint(
        &self,
        address: Address,
    ) -> String {
        match address {
            Address::Right => self.right.endpoint(),
            Address::AnotherComputer => self.another.endpoint(),
            Address::Nobody => self.nobody.to_string(),
        }
    }

    pub(crate) fn link(
        &self,
        addresses: &[Address],
        code: &str,
    ) -> Built<PairingLink> {
        Ok(PairingLink::parse(&self.link_text(addresses, code))?)
    }

    pub(crate) fn link_text(
        &self,
        addresses: &[Address],
        code: &str,
    ) -> String {
        let endpoints: Vec<String> = addresses
            .iter()
            .map(|address| self.endpoint(*address))
            .collect();
        let named = endpoints.join("&a=");
        let fingerprint = digest_hex(&self.right.cert_der);
        format!("crowbar://pair?a={named}&c={code}&f={fingerprint}&n=Studio%20Mac")
    }
}

async fn hang_up(listener: TcpListener) {
    while let Ok((caller, _)) = listener.accept().await {
        drop(caller);
    }
}

fn digest_hex(certificate: &[u8]) -> String {
    use sha2::{Digest, Sha256};
    let digest = Sha256::digest(certificate);
    format!("{digest:x}")
}
