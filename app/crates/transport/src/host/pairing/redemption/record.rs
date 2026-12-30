use std::sync::Arc;

use http::{Method, Request, header};
use protocol::HostId;

use crate::error::Error;
use crate::host::hosts::{HostRegistry, KnownHost};
use crate::host::pairing::greeting::within_deadline;
use crate::host::pairing::redemption::redeemed::Redeemed;
use crate::host::pairing::redemption::unrecorded::Unrecorded;
use crate::transport::remote::secrets::credential_io;
use crate::transport::{Credential, REMOTE_BODY_LIMIT, TokenStore, bearer, send};

type Place = (HostId, KnownHost);

pub(crate) async fn keep(
    registry: &Arc<HostRegistry>,
    tokens: &Arc<dyn TokenStore>,
    place: Place,
    mut redeemed: Redeemed,
) -> Result<String, Error> {
    match record(registry, tokens, place, &redeemed.credential).await {
        Ok(()) => Ok(redeemed.client_id),
        Err(unrecorded) => Err(undo(&mut redeemed, unrecorded).await),
    }
}

async fn record(
    registry: &Arc<HostRegistry>,
    tokens: &Arc<dyn TokenStore>,
    place: Place,
    credential: &Credential,
) -> Result<(), Unrecorded> {
    let (host_id, host) = place;
    let host_id = &host_id;
    let previous = registry.known(host_id);
    registry
        .register(host_id.clone(), host)
        .await
        .map_err(|e| Unrecorded {
            stage: "host list",
            cause: e.to_string(),
            rollback: "the host list is unchanged".to_owned(),
        })?;
    let Err(e) = credential_io::persist_credential(tokens, host_id, credential).await else {
        return Ok(());
    };
    Err(Unrecorded {
        stage: "keychain",
        cause: e.to_string(),
        rollback: restore(registry, host_id, previous).await,
    })
}

async fn restore(
    registry: &Arc<HostRegistry>,
    host_id: &HostId,
    previous: Option<KnownHost>,
) -> String {
    let restored = match previous {
        Some(host) => registry.register(host_id.clone(), host).await,
        None => registry.remove(host_id.clone()).await,
    };
    match restored {
        Ok(()) => "the host list is restored".to_owned(),
        Err(e) => format!("restoring the host list failed: {e}"),
    }
}

async fn undo(
    redeemed: &mut Redeemed,
    unrecorded: Unrecorded,
) -> Error {
    let endpoint = redeemed.endpoint.clone();
    let revoked = within_deadline(&endpoint, revoke(redeemed)).await;
    let revoke_note = match revoked {
        Ok(()) => "the host revoked the token".to_owned(),
        Err(why) => format!("revoking the token on the host failed: {why}"),
    };
    Error::NotRecorded {
        endpoint: endpoint.to_string(),
        stage: unrecorded.stage,
        cause: unrecorded.cause,
        cleanup: format!("{}; {revoke_note}", unrecorded.rollback),
    }
}

async fn revoke(redeemed: &mut Redeemed) -> Result<(), Error> {
    let exchange_failed = |source| Error::PairExchange {
        endpoint: redeemed.endpoint.to_string(),
        source: Box::new(source),
    };
    let request = Request::builder()
        .method(Method::DELETE)
        .uri(format!("/v1/clients/{}", redeemed.client_id))
        .header(header::AUTHORIZATION, bearer(redeemed.credential.token())?)
        .body(Vec::new())
        .map_err(|e| exchange_failed(Error::bad_request(e)))?;
    let response = send(&mut redeemed.channel, request, REMOTE_BODY_LIMIT)
        .await
        .map_err(exchange_failed)?;
    if response.status().is_success() {
        return Ok(());
    }
    Err(Error::Refused {
        status: response.status().as_u16(),
        reason: "revoke declined".to_owned(),
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::hosts::Endpoint;
    use crate::transport::MemoryTokenStore;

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
        let registry = Arc::new(HostRegistry::in_memory());
        let host_id = HostId::new("host-1").unwrap();
        registry.register(host_id.clone(), studio()).await.unwrap();
        let previous = registry.known(&host_id);
        registry
            .insert(host_id.clone(), Endpoint::parse("b.local:1").unwrap())
            .await
            .unwrap();
        restore(&registry, &host_id, previous).await;
        assert_eq!(registry.known(&host_id), Some(studio()));
    }

    #[tokio::test]
    async fn a_kept_host_is_registered_with_its_credential() {
        let registry = Arc::new(HostRegistry::in_memory());
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let host_id = HostId::new("host-1").unwrap();
        let credential = Credential::new("t".into(), [1; 32]);
        let place = (host_id.clone(), studio());
        assert!(record(&registry, &tokens, place, &credential).await.is_ok());
        assert_eq!(registry.known(&host_id), Some(studio()));
        let kept = credential_io::load(&tokens, &host_id).await.unwrap();
        assert_eq!(kept, credential);
    }
}
