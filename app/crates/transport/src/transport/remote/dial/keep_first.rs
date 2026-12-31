use std::future::Future;
use std::sync::Arc;

use protocol::HostId;

use crate::host::hosts::{Endpoint, HostRegistry};
use crate::proxy::journal_sink::emit;
use crate::transport::remote::dial::dialled::Dialled;
use crate::transport::remote::dial::slower::Slower;
use crate::transport::remote::remote_event::RemoteEvent;

pub(crate) fn keep_first(
    registry: &Arc<HostRegistry>,
    host: &HostId,
    answered: &Endpoint,
    slower: Slower<Dialled>,
) {
    let Some(first) = registry.get(host).filter(|first| first != answered) else {
        return;
    };
    let first_answer = slower.find(move |dialled| dialled.endpoint == first);
    let place = (host.clone(), answered.clone());
    tokio::spawn(keep_if_dead(first_answer, Arc::clone(registry), place));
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
    match registry.put_first(host, answered).await {
        Ok(()) => emit(&RemoteEvent::AddressKept),
        Err(error) => emit(&RemoteEvent::AddressNotKept { error: &error }),
    }
}

#[cfg(test)]
mod tests {
    use std::future::ready;

    use super::*;
    use crate::host::hosts::KnownHost;

    const CASES: [(Option<()>, &str); 2] = [(Some(()), "a.local:1"), (None, "10.0.0.2:1")];

    async fn first_after(answer: Option<()>) -> String {
        let at = |text| Endpoint::parse(text).unwrap();
        let host = HostId::new("host-1").unwrap();
        let known = KnownHost::new(at("a.local:1"), vec![at("10.0.0.2:1")], None);
        let registry = Arc::new(HostRegistry::in_memory());
        registry.register(host.clone(), known).await.unwrap();
        let place = (host.clone(), at("10.0.0.2:1"));
        keep_if_dead(ready(answer), Arc::clone(&registry), place).await;
        registry.get(&host).unwrap().to_string()
    }

    async fn every_case() {
        for (answer, first) in CASES {
            assert_eq!(first_after(answer).await, first);
        }
    }

    #[tokio::test]
    async fn another_address_comes_first_only_once_the_first_is_dead() {
        every_case().await;
    }
}
