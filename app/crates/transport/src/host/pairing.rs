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
pub use redemption::Joined;

use std::sync::Arc;

use protocol::HostId;

use crate::error::Error;
use crate::host::hosts::{Endpoint, HostRegistry, KnownHost, check_registrable};
use crate::host::pairing::greeted::Greeted;
use crate::host::pairing::greeting::{greeted, within_deadline};
use crate::host::pairing::redemption::{Book, Claim, Redeemed, redeem};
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
) -> Result<Joined, Error> {
    let host_id = HostId::new(request.host_id)?;
    check_registrable(&host_id)?;
    let host = confirmed(request.endpoint, request.fingerprint)?;
    let endpoint = host.endpoint.clone();
    let held = credential_io::held(tokens, &host_id).await?;
    let claim = Claim {
        code: request.code.to_owned(),
        name: request.name.to_owned(),
        held: held.clone(),
    };
    let greeted = within_deadline(&endpoint, greeted(vec![host])).await?;
    let known = registry
        .known(&host_id)
        .map(|known| known.only_at(endpoint.clone()));
    let new = KnownHost::at(endpoint);
    let book = Book {
        registry: Arc::clone(registry),
        tokens: Arc::clone(tokens),
        host_id,
        held,
    };
    let place = |redeemed: &Redeemed| known.unwrap_or_else(|| new.named(redeemed.computer.clone()));
    book.settle(redeemed(greeted, claim), place).await
}

async fn redeemed(
    greeted: Greeted,
    claim: Claim,
) -> Result<Redeemed, Error> {
    let endpoint = greeted.endpoint.clone();
    within_deadline(&endpoint, redeem(greeted, claim)).await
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
