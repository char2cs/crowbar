use std::sync::Arc;

use crate::extensions::{Change, HostExtensions};
use crate::model::live::state::Hub;

pub(crate) fn read(
    hub: &Hub,
    host: &str,
) {
    if let Some(extensions) = of(hub, host) {
        tokio::spawn(connect(extensions));
    }
}

pub(crate) fn hear(
    hub: &Hub,
    (host, change): (&str, Change),
) {
    if let Some(extensions) = of(hub, host) {
        tokio::spawn(apply(extensions, change));
    }
}

fn of(
    hub: &Hub,
    host: &str,
) -> Option<Arc<HostExtensions>> {
    hub.read(|state| {
        let slot = state.hosts.iter().find(|slot| slot.spec.id == host)?;
        Some(Arc::clone(&slot.extensions))
    })
}

async fn connect(extensions: Arc<HostExtensions>) {
    extensions.connect().await.unwrap_or_else(|error| {
        tracing::debug!(%error, "the extensions of a host could not be read");
    });
}

async fn apply(
    extensions: Arc<HostExtensions>,
    change: Change,
) {
    extensions.hear(change).await.unwrap_or_else(|error| {
        tracing::warn!(%error, "an extension change could not be applied");
    });
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::state::State;
    use crate::test_support::state;

    fn found(
        state: State,
        host: &str,
    ) -> bool {
        of(&Hub::new(state, Arc::new(|| {})), host).is_some()
    }

    #[test]
    fn only_a_followed_host_has_extensions_to_read() {
        for (host, followed) in [("local", true), ("gone", false)] {
            assert_eq!(found(state().0, host), followed, "{host}");
        }
    }
}
