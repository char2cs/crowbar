use crate::error::Error;
use crate::host::hosts::KnownHost;
use crate::host::pairing::redemption::settling::book::Book;
use crate::host::pairing::redemption::settling::unrecorded::Unrecorded;
use crate::transport::Credential;
use crate::transport::remote::secrets::credential_io;

pub(super) async fn record(
    book: &Book,
    known: KnownHost,
    credential: &Credential,
) -> Result<(), Unrecorded> {
    let Book {
        registry,
        tokens,
        host_id,
        ..
    } = book;
    let previous = registry.known(host_id);
    let registered = registry.register(host_id.clone(), known).await;
    registered.map_err(|e| Unrecorded {
        stage: "host list",
        cause: e.to_string(),
        rollback: "the host list is unchanged".to_owned(),
    })?;
    let Err(e) = credential_io::persist_credential(tokens, host_id, credential).await else {
        return Ok(());
    };
    let restored = restore(book, previous).await;
    let rollback = restored.map_or_else(
        |e| format!("restoring the host list failed: {e}"),
        |()| "the host list is restored".to_owned(),
    );
    Err(Unrecorded {
        stage: "keychain",
        cause: e.to_string(),
        rollback,
    })
}

pub(super) async fn restore(
    Book {
        registry, host_id, ..
    }: &Book,
    previous: Option<KnownHost>,
) -> Result<(), Error> {
    match previous {
        Some(host) => registry.register(host_id.clone(), host).await,
        None => registry.remove(host_id.clone()).await,
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::HostId;

    use super::*;
    use crate::host::hosts::{Endpoint, HostRegistry};
    use crate::transport::MemoryTokenStore;

    fn book() -> Book {
        Book {
            registry: Arc::new(HostRegistry::in_memory()),
            tokens: Arc::new(MemoryTokenStore::default()),
            host_id: HostId::new("host-1").unwrap(),
            held: None,
        }
    }

    fn studio() -> KnownHost {
        let at = |text| Endpoint::parse(text).unwrap();
        KnownHost::new(
            at("studio.local:3737"),
            vec![at("100.64.0.7:3737")],
            Some("Studio Mac".into()),
        )
    }

    #[tokio::test]
    async fn a_host_that_could_not_be_paired_again_is_restored_whole() {
        let book = book();
        let (registry, host_id) = (&book.registry, &book.host_id);
        registry.register(host_id.clone(), studio()).await.unwrap();
        let previous = registry.known(host_id);
        registry
            .insert(host_id.clone(), Endpoint::parse("b.local:1").unwrap())
            .await
            .unwrap();
        restore(&book, previous).await.unwrap();
        assert_eq!(registry.known(host_id), Some(studio()));
    }

    #[tokio::test]
    async fn a_kept_host_is_registered_with_its_credential() {
        let book = book();
        let credential = Credential::new("t".into(), [1; 32]);
        assert!(record(&book, studio(), &credential).await.is_ok());
        assert_eq!(book.registry.known(&book.host_id), Some(studio()));
        let kept = credential_io::load(&book.tokens, &book.host_id).await;
        assert_eq!(kept.unwrap(), credential);
    }
}
