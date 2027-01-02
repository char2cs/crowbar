use std::future::Future;
use std::sync::Arc;

use protocol::HostId;

use crate::host::hosts::{Endpoint, HostRegistry};
use crate::proxy::journal_sink::emit;
use crate::transport::remote::dial::dialled::Dialled;
use crate::transport::remote::dial::slower::Slower;
use crate::transport::remote::remote_event::RemoteEvent;

pub(crate) async fn keep_first(
    registry: Arc<HostRegistry>,
    place: (HostId, Endpoint),
    slower: Slower<Dialled>,
) {
    let (host, answered) = &place;
    let Some(first) = registry.get(host).filter(|first| first != answered) else {
        return;
    };
    let first_answer = slower.find(move |dialled| dialled.endpoint == first);
    keep_if_dead(first_answer, registry, place).await;
}

async fn keep_if_dead<T>(
    first_answer: impl Future<Output = Option<T>>,
    registry: Arc<HostRegistry>,
    place: (HostId, Endpoint),
) {
    if first_answer.await.is_some() {
        return;
    }
    let (host, answered) = place;
    if let Err(error) = registry.put_first(host, answered).await {
        emit(&RemoteEvent::AddressNotKept { error: &error });
    }
}

#[cfg(test)]
mod tests {
    use std::future::{pending, ready};

    use tokio::task::JoinSet;
    use tokio::time::timeout;

    use super::*;
    use crate::error::Error;
    use crate::host::hosts::KnownHost;
    use crate::host::hosts::test_support::MemoryStorage;
    use crate::transport::remote::link::SILENCE_LIMIT;

    const FIRST: &str = "a.local:1";
    const OTHER: &str = "10.0.0.2:1";

    fn at(text: &str) -> Endpoint {
        Endpoint::parse(text).unwrap()
    }

    fn host() -> HostId {
        HostId::new("host-1").unwrap()
    }

    fn opened(storage: &Arc<MemoryStorage>) -> HostRegistry {
        let storage: Arc<MemoryStorage> = Arc::clone(storage);
        HostRegistry::with_storage(storage).unwrap()
    }

    async fn known_in(storage: &Arc<MemoryStorage>) -> Arc<HostRegistry> {
        let registry = Arc::new(opened(storage));
        let known = KnownHost::new(at(FIRST), vec![at(OTHER)], None);
        registry.register(host(), known).await.unwrap();
        registry
    }

    fn first_in(storage: &Arc<MemoryStorage>) -> String {
        opened(storage).get(&host()).unwrap().to_string()
    }

    async fn silent() -> Result<Dialled, Error> {
        timeout(SILENCE_LIMIT, pending())
            .await
            .map_err(|_| Error::UpgradeTimeout)
    }

    async fn first_after(slower: JoinSet<Result<Dialled, Error>>) -> String {
        let storage = MemoryStorage::shared();
        let registry = known_in(&storage).await;
        keep_first(registry, (host(), at(OTHER)), Slower::new(slower)).await;
        first_in(&storage)
    }

    #[tokio::test(start_paused = true)]
    async fn the_address_that_answered_is_written_first_when_the_first_is_gone() {
        let nobody = JoinSet::new();
        assert_eq!(first_after(nobody).await, OTHER, "it had failed before");
        assert_eq!(
            first_after([ready(Err(Error::TooLarge))].into_iter().collect()).await,
            OTHER
        );
        assert_eq!(first_after([silent()].into_iter().collect()).await, OTHER);
    }

    #[tokio::test]
    async fn a_first_address_that_answers_late_stays_first() {
        let storage = MemoryStorage::shared();
        let registry = known_in(&storage).await;
        keep_if_dead(ready(Some(())), registry, (host(), at(OTHER))).await;
        assert_eq!(first_in(&storage), FIRST);
    }
}
