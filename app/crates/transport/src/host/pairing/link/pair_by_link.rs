use std::sync::Arc;

use protocol::HostId;

use crate::error::Error;
use crate::host::hosts::{HostRegistry, check_registrable};
use crate::host::pairing::greeting::{greeted, within_deadline};
use crate::host::pairing::link::link_pair_request::LinkPairRequest;
use crate::host::pairing::redeemed;
use crate::host::pairing::redemption::{Book, Claim, Joined, Redeemed};
use crate::transport::TokenStore;
use crate::transport::remote::secrets::credential_io;

pub async fn pair_by_link(
    registry: &Arc<HostRegistry>,
    tokens: &Arc<dyn TokenStore>,
    request: &LinkPairRequest<'_>,
) -> Result<Joined, Error> {
    let host_id = HostId::new(request.host_id)?;
    check_registrable(&host_id)?;
    let link = request.link;
    let held = credential_io::held(tokens, &host_id).await?;
    let claim = Claim {
        code: link.code().to_owned(),
        name: request.name.to_owned(),
        held: held.clone(),
    };
    let named: Vec<String> = link.addresses().iter().map(ToString::to_string).collect();
    let greeted = within_deadline(&named.join(", "), greeted(link.hosts())).await?;
    let known = link.known_at(greeted.endpoint.clone(), registry.known(&host_id));
    let book = Book {
        registry: Arc::clone(registry),
        tokens: Arc::clone(tokens),
        host_id,
        held,
    };
    let known = |_: &Redeemed| known;
    book.settle(redeemed(greeted, claim), known).await
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::pairing::link::pairing_link::PairingLink;
    use crate::transport::MemoryTokenStore;

    const LINK: &str = "crowbar://pair?a=a.local:1&c=482913&f=7c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab";

    #[tokio::test]
    async fn a_link_cannot_pair_as_this_computer() {
        let registry = Arc::new(HostRegistry::in_memory());
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let link = PairingLink::parse(LINK).unwrap();
        let request = LinkPairRequest {
            host_id: "local",
            link: &link,
            name: "phone",
        };
        let refused = pair_by_link(&registry, &tokens, &request).await;
        assert!(matches!(refused, Err(Error::BadHostId { .. })));
    }
}
