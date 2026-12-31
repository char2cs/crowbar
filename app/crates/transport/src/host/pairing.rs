mod greeted;
mod greeting;
mod link;
mod pair_request;
mod probe;
pub(crate) mod probe_event;
mod redemption;

pub use link::{LinkError, LinkPairRequest, PairingLink, pair_by_link};
pub use pair_request::PairRequest;
pub use probe::probe_fingerprint;

use std::sync::Arc;

use protocol::HostId;

use crate::error::Error;
use crate::host::hosts::{Endpoint, HostRegistry, KnownHost, check_registrable};
use crate::host::pairing::greeting::{greeted, within_deadline};
use crate::host::pairing::redemption::{Claim, keep, redeem};
use crate::transport::remote::secrets::credential_io;
use crate::transport::{Host, Pin, TokenStore};

pub async fn greet_remote_host(
    endpoint: &str,
    fingerprint: &str,
) -> Result<(), Error> {
    let host = confirmed(endpoint, fingerprint)?;
    let endpoint = host.endpoint.clone();
    within_deadline(&endpoint, async { greeted(vec![host]).await.map(drop) }).await
}

pub async fn pair_remote_host(
    registry: &Arc<HostRegistry>,
    tokens: &Arc<dyn TokenStore>,
    request: &PairRequest<'_>,
) -> Result<String, Error> {
    let host_id = HostId::new(request.host_id)?;
    check_registrable(&host_id)?;
    let host = confirmed(request.endpoint, request.fingerprint)?;
    let endpoint = host.endpoint.clone();
    let claim = Claim {
        code: request.code,
        name: request.name,
        held: credential_io::held(tokens, &host_id).await?,
    };
    let redeemed = within_deadline(&endpoint, async {
        redeem(greeted(vec![host]).await?, claim).await
    })
    .await?;
    let known = match registry.known(&host_id) {
        Some(known) => known.only_at(endpoint),
        None => KnownHost::at(endpoint).named(redeemed.computer.clone()),
    };
    keep(registry, tokens, (host_id, known), redeemed).await
}

fn confirmed(
    endpoint: &str,
    fingerprint: &str,
) -> Result<Host, Error> {
    Ok(Host {
        endpoint: Endpoint::parse(endpoint)?,
        pin: Pin::Confirmed(fingerprint.to_owned()),
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn an_address_that_is_not_host_and_port_is_refused_before_anything_is_dialled() {
        let refused = greet_remote_host("studio-mac.local", "SHA256:").await;
        assert!(matches!(refused, Err(Error::MalformedEndpoint { .. })));
    }
}
