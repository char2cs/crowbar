use std::sync::Arc;

use crate::model::live::fleet::SlotWiring;
use crate::model::live::held::HostSlot;
use crate::model::live::held::HostSpec;
use daemonapi::{CORE_ORIGIN, Dial, HelloDial, RelayDial};
use protocol::{DaemonTransport, HostId};

pub(crate) type Dialled = (HostSpec, Arc<dyn Dial>);

pub(crate) fn addressable(text: &str) -> Option<HostId> {
    HostId::new(text)
        .inspect_err(|error| tracing::warn!(host = text, %error, "a host id the transport cannot address is skipped"))
        .ok()
}

pub(crate) fn relay_for(
    transport: &Arc<dyn DaemonTransport>,
    spec: HostSpec,
) -> Option<Dialled> {
    let id = addressable(&spec.id)?;
    let client = daemonapi::Client::new(Arc::clone(transport), id.clone());
    let relay = Arc::new(RelayDial::new(Arc::clone(transport), id, CORE_ORIGIN));
    let dial: Arc<dyn Dial> = Arc::new(HelloDial::new(client, relay));
    Some((spec, dial))
}

pub(crate) fn slot_for(
    wiring: &SlotWiring<'_>,
    spec: HostSpec,
) -> Option<HostSlot> {
    let id = addressable(&spec.id)?;
    let client = daemonapi::Client::new(Arc::clone(wiring.transport), id.clone());
    Some(HostSlot::new(
        spec,
        client,
        wiring.extensions.follow(&id, wiring.handle),
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::HostExtensionSet;
    use crate::test_support::FakeDaemon;
    use tokio::runtime::Handle;

    fn spec(id: &str) -> HostSpec {
        HostSpec {
            id: id.to_owned(),
            name: id.to_owned(),
            endpoint: Some("box:3737".to_owned()),
        }
    }

    #[tokio::test]
    async fn a_host_the_transport_can_address_gets_a_dial_and_a_slot_and_another_neither() {
        let transport: Arc<dyn DaemonTransport> = FakeDaemon::shared();
        assert!(relay_for(&transport, spec("lab")).is_some());
        let extensions = HostExtensionSet::new(FakeDaemon::shared());
        let handle = Handle::current();
        let wiring = SlotWiring {
            transport: &transport,
            extensions: &extensions,
            handle: &handle,
        };
        assert!(slot_for(&wiring, spec("lab")).is_some());
        assert!(relay_for(&transport, spec("Bad Id")).is_none());
        assert!(slot_for(&wiring, spec("Bad Id")).is_none());
        assert!(addressable("lab").is_some());
    }

    #[tokio::test]
    async fn a_host_that_answers_no_hello_is_not_dialled_and_is_asked_nothing_else() {
        let daemon = FakeDaemon::shared();
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let (_, dial) = relay_for(&transport, spec("lab")).unwrap();
        let refused = dial.open().await.unwrap_err();
        assert_eq!(refused.to_string(), "Update Crowbar on this host");
        let asked: Vec<_> = daemon.seen().into_iter().map(|seen| seen.path).collect();
        assert_eq!(
            asked,
            ["/v1/hello?client-revision=1&features=pane-modal,constraints"]
        );
    }
}
