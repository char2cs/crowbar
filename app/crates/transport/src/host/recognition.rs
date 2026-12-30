mod sighting;

pub use sighting::Sighting;

use protocol::HostId;

use crate::error::Error;
use crate::host::hosts::{Endpoint, KnownHost};
use crate::transport::remote::secrets::credential_io;
use crate::transport::{Transport, display_fingerprint};

pub async fn recognized_host(
    transport: &Transport,
    seen: &Sighting<'_>,
) -> Result<Option<HostId>, Error> {
    let mut likely = None;
    for (id, known) in transport.registry().entries() {
        let key = key_shown(transport, &id).await?;
        if key.as_deref() == Some(seen.fingerprint) {
            return Ok(Some(id));
        }
        if is_likely(seen, (&id, &known), key.as_ref()) {
            likely = Some(id);
        }
    }
    Ok(likely)
}

async fn key_shown(
    transport: &Transport,
    host_id: &HostId,
) -> Result<Option<String>, Error> {
    match credential_io::load(transport.tokens(), host_id).await {
        Ok(credential) => Ok(Some(display_fingerprint(&credential.pin()))),
        Err(Error::NoCredential) => Ok(None),
        Err(error) => Err(error),
    }
}

fn is_likely(
    seen: &Sighting<'_>,
    (id, known): (&HostId, &KnownHost),
    key: Option<&String>,
) -> bool {
    let is_there = is_at(known, seen.addresses);
    let is_awaited = seen.awaited == Some(id);
    let has_no_key = key.is_none();
    (has_no_key && (is_there || is_awaited)) || (is_there && is_awaited)
}

fn is_at(
    known: &KnownHost,
    addresses: &[Endpoint],
) -> bool {
    known
        .addresses()
        .iter()
        .any(|address| addresses.contains(address))
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::host::hosts::HostRegistry;
    use crate::transport::{Credential, MemoryTokenStore, TokenStore};

    const STUDIO_PIN: [u8; 32] = [1; 32];
    const AIR_PIN: [u8; 32] = [2; 32];
    const NEW_PIN: [u8; 32] = [3; 32];

    async fn transport() -> Transport {
        let registry = Arc::new(HostRegistry::in_memory());
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let hosts = [
            ("keyless", "keyless.local:1", None),
            ("studio", "10.0.0.2:1", Some(STUDIO_PIN)),
            ("air", "air.local:1", Some(AIR_PIN)),
        ];
        for (id, address, pin) in hosts {
            let id = HostId::new(id).unwrap();
            let address = Endpoint::parse(address).unwrap();
            registry.insert(id.clone(), address).await.unwrap();
            let Some(pin) = pin else { continue };
            let credential = Credential::new("t".into(), pin);
            let kept = credential_io::persist_credential(&tokens, &id, &credential);
            kept.await.unwrap();
        }
        Transport::remote_only(registry, tokens)
    }

    type Case = (&'static str, [u8; 32], &'static str, Option<&'static str>);

    async fn found(
        transport: &Transport,
        (pin, address): ([u8; 32], &str),
        awaited: Option<&str>,
    ) -> Option<String> {
        let addresses = [Endpoint::parse(address).unwrap()];
        let awaited = awaited.map(|id| HostId::new(id).unwrap());
        let seen = Sighting {
            fingerprint: &display_fingerprint(&pin),
            addresses: &addresses,
            awaited: awaited.as_ref(),
        };
        let found = recognized_host(transport, &seen).await.unwrap();
        found.map(|id| id.to_string())
    }

    const CASES: [Case; 5] = [
        ("its key", STUDIO_PIN, "10.0.0.9:1", Some("studio")),
        (
            "its key and another's address",
            STUDIO_PIN,
            "keyless.local:1",
            Some("studio"),
        ),
        (
            "an address of one without a key",
            NEW_PIN,
            "keyless.local:1",
            Some("keyless"),
        ),
        (
            "an address of one with another key",
            NEW_PIN,
            "10.0.0.2:1",
            None,
        ),
        ("nothing", NEW_PIN, "new.local:1", None),
    ];

    #[tokio::test]
    async fn a_computer_is_known_by_its_key_and_without_one_by_its_address() {
        let transport = transport().await;
        for (what, pin, address, wanted) in CASES {
            let found = found(&transport, (pin, address), None).await;
            assert_eq!(found.as_deref(), wanted, "{what}");
        }
    }

    const AWAITED: [Case; 4] = [
        ("keyless", NEW_PIN, "new.local:1", Some("keyless")),
        ("studio", NEW_PIN, "10.0.0.2:1", Some("studio")),
        ("studio", NEW_PIN, "new.local:1", None),
        ("studio", AIR_PIN, "10.0.0.2:1", Some("air")),
    ];

    #[tokio::test]
    async fn an_awaited_computer_may_come_with_a_new_key_or_a_new_address_but_not_both() {
        let transport = transport().await;
        for (awaited, pin, address, wanted) in AWAITED {
            let found = found(&transport, (pin, address), Some(awaited)).await;
            assert_eq!(found.as_deref(), wanted, "{awaited} at {address}");
        }
    }
}
