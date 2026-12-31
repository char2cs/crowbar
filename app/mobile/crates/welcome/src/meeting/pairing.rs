use std::sync::Arc;

use protocol::HostId;
use store::new_host_id;
use transport::{
    Endpoint, Error, Joined, LinkPairRequest, PairRequest, PairingLink, Sighting, Transport,
    pair_by_link, pair_remote_host, recognized_host,
};

use crate::meeting::computer::{host_of, name_in};

pub(crate) type Paired = (HostId, Joined);

#[derive(Debug, Clone)]
pub(crate) struct Pairing {
    pub(crate) transport: Arc<Transport>,
    pub(crate) device: String,
    pub(crate) awaited: Option<HostId>,
}

impl Pairing {
    pub(crate) async fn by_link(
        self,
        link: PairingLink,
    ) -> Result<Paired, Error> {
        let name = name_in(&link);
        let seen = (link.fingerprint(), link.addresses());
        let host = self.place_of(seen, &name).await?;
        let request = LinkPairRequest {
            host_id: host.as_str(),
            link: &link,
            name: &self.device,
        };
        let (registry, tokens) = (self.transport.registry(), self.transport.tokens());
        let joined = pair_by_link(registry, tokens, &request).await?;
        Ok((host, joined))
    }

    pub(crate) async fn by_code(
        self,
        (endpoint, fingerprint): (String, String),
        code: String,
    ) -> Result<Paired, Error> {
        let addresses = [Endpoint::parse(&endpoint)?];
        let seen = (fingerprint.clone(), addresses.as_slice());
        let host = self.place_of(seen, host_of(&endpoint)).await?;
        let request = PairRequest {
            host_id: host.as_str(),
            endpoint: &endpoint,
            fingerprint: &fingerprint,
            code: &code,
            name: &self.device,
        };
        let (registry, tokens) = (self.transport.registry(), self.transport.tokens());
        let joined = pair_remote_host(registry, tokens, &request).await?;
        Ok((host, joined))
    }

    async fn place_of(
        &self,
        (fingerprint, addresses): (String, &[Endpoint]),
        name: &str,
    ) -> Result<HostId, Error> {
        let seen = Sighting {
            fingerprint: &fingerprint,
            addresses,
            awaited: self.awaited.as_ref(),
        };
        match recognized_host(&self.transport, &seen).await? {
            Some(known) => Ok(known),
            None => Ok(HostId::new(new_host_id(name))?),
        }
    }
}

#[cfg(test)]
mod tests {
    use transport::{HostRegistry, MemoryTokenStore};

    use super::*;

    fn pairing() -> Pairing {
        let registry = Arc::new(HostRegistry::in_memory());
        let tokens = Arc::new(MemoryTokenStore::default());
        Pairing {
            transport: Arc::new(Transport::remote_only(registry, tokens)),
            device: "phone".into(),
            awaited: None,
        }
    }

    async fn place_at(pairing: &Pairing) -> HostId {
        let address = [Endpoint::parse("10.0.0.2:3737").unwrap()];
        let seen = ("SHA256:7c1e".to_owned(), address.as_slice());
        pairing.place_of(seen, "Studio Mac").await.unwrap()
    }

    #[tokio::test]
    async fn a_new_computer_gets_a_place_of_its_own_and_a_known_one_keeps_its() {
        let pairing = pairing();
        let new = place_at(&pairing).await;
        assert!(new.as_str().starts_with("studio-mac-"), "{new}");
        let known = HostId::new("host-1").unwrap();
        let address = Endpoint::parse("10.0.0.2:3737").unwrap();
        let registry = pairing.transport.registry();
        registry.insert(known.clone(), address).await.unwrap();
        assert_eq!(place_at(&pairing).await, known);
    }
}
