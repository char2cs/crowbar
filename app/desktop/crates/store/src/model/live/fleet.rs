pub(crate) mod catalog;
mod host_desk;
mod host_dialling;
pub(crate) mod host_stream;
pub(crate) mod stream;

pub(crate) use catalog::{Provider, Surface, id_words};
pub(crate) use host_desk::Roster;
pub use host_desk::{BookError, BookFuture, HostBook, HostDesk, HostNotes, Note, PairingRequest};
pub(crate) use host_dialling::{Dialled, relay_for, slot_for};
pub use stream::presence::Presence;
pub(crate) use stream::slot_wiring::SlotWiring;
pub(crate) use stream::stream_control::StreamControl;

use std::collections::BTreeMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use daemonapi::Dial;
use protocol::DaemonTransport;
use tokio::runtime::Handle;
use tokio::sync::{Notify, mpsc};

use crate::error::{Error, Result};
use crate::extensions::HostExtensionSet;
use crate::footer::Footers;
use crate::model::live::OutcomeSink;
use crate::model::live::fleet::host_stream::HostStream;
use crate::model::live::fleet::stream::member::Member;
use crate::model::live::held::HostSpec;
use crate::model::live::state::Hub;

pub(crate) struct Fleet {
    handle: Handle,
    hub: Arc<Hub>,
    transport: Arc<dyn DaemonTransport>,
    members: Mutex<BTreeMap<String, Member>>,
    outcome: OutcomeSink,
    footers: Arc<Footers>,
    presence: Presence,
}

impl std::fmt::Debug for Fleet {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Fleet")
            .field("streams", &self.len())
            .finish_non_exhaustive()
    }
}

impl Fleet {
    pub(crate) fn new(
        handle: &Handle,
        hub: &Arc<Hub>,
        (transport, outcome): (&Arc<dyn DaemonTransport>, OutcomeSink),
    ) -> Arc<Self> {
        Arc::new(Self {
            handle: handle.clone(),
            hub: Arc::clone(hub),
            transport: Arc::clone(transport),
            members: Mutex::default(),
            footers: Arc::new(Footers::new(handle, Arc::clone(&outcome))),
            outcome,
            presence: Presence::default(),
        })
    }

    pub(crate) fn hub(&self) -> &Arc<Hub> {
        &self.hub
    }

    pub(crate) fn presence(&self) -> &Presence {
        &self.presence
    }

    pub(crate) fn footers(&self) -> &Arc<Footers> {
        &self.footers
    }

    pub(crate) fn handle(&self) -> &Handle {
        &self.handle
    }

    fn held(&self) -> MutexGuard<'_, BTreeMap<String, Member>> {
        self.members.lock().unwrap_or_else(PoisonError::into_inner)
    }

    pub(crate) fn follows(
        &self,
        host: &str,
    ) -> bool {
        self.held().contains_key(host)
    }

    pub(crate) fn len(&self) -> usize {
        self.held().len()
    }

    pub(crate) fn run(
        &self,
        (host, client): (String, daemonapi::Client),
        dial: Arc<dyn Dial>,
    ) {
        let (control, inbox) = mpsc::unbounded_channel();
        let redial = Arc::new(Notify::new());
        let stream = HostStream {
            hub: Arc::clone(&self.hub),
            host: host.clone(),
            dial,
            client,
            outcome: Arc::clone(&self.outcome),
            footers: Arc::clone(&self.footers),
            redial: Arc::clone(&redial),
            presence: self.presence.clone(),
        };
        let member = Member {
            control,
            task: self.handle.spawn(stream.run(inbox)),
            redial,
        };
        if let Some(replaced) = self.held().insert(host, member) {
            replaced.task.abort();
        }
    }

    pub(crate) fn follow(
        &self,
        spec: HostSpec,
        extensions: &HostExtensionSet,
    ) -> Result<()> {
        if self.follows(&spec.id) {
            return Err(Error::Stream(format!("{} is already followed", spec.id)));
        }
        let (spec, dial) = relay_for(&self.transport, spec)
            .ok_or_else(|| Error::Stream("the host id cannot be addressed".to_owned()))?;
        let slot = slot_for(
            &SlotWiring {
                transport: &self.transport,
                extensions,
            },
            spec,
        )
        .ok_or_else(|| Error::Stream("the host id cannot be addressed".to_owned()))?;
        let followed = (slot.spec.id.clone(), slot.client.clone());
        self.hub.edit(|state| state.add_host(slot));
        self.run(followed, dial);
        Ok(())
    }

    pub(crate) fn forget(
        &self,
        host: &str,
    ) {
        if let Some(member) = self.held().remove(host) {
            member.task.abort();
        }
        self.hub.edit(|state| state.remove_host(host));
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{FakeDaemon, state};

    pub(super) fn fleet() -> (Arc<Fleet>, Arc<Hub>) {
        let (state, daemon) = state();
        let transport: Arc<dyn DaemonTransport> = daemon;
        let hub = Hub::new(state, Arc::new(|| {}));
        (
            Fleet::new(&Handle::current(), &hub, (&transport, Arc::new(|_| {}))),
            hub,
        )
    }

    fn spec(id: &str) -> HostSpec {
        HostSpec {
            id: id.to_owned(),
            name: id.to_owned(),
            endpoint: Some("box:3737".to_owned()),
        }
    }

    fn hosts_of(hub: &Hub) -> Vec<String> {
        hub.read(|state| {
            state
                .hosts
                .iter()
                .map(|slot| slot.spec.id.clone())
                .collect()
        })
    }

    #[tokio::test]
    async fn a_followed_host_joins_the_hub_once_and_a_forgotten_one_leaves_it() {
        let (fleet, hub) = fleet();
        let extensions = HostExtensionSet::new(FakeDaemon::shared());
        fleet.follow(spec("lab"), &extensions).unwrap();
        assert_eq!(hosts_of(&hub), ["local", "lab"]);
        assert_eq!(fleet.len(), 1);
        assert!(
            fleet.follow(spec("lab"), &extensions).is_err(),
            "twice is refused"
        );
        assert!(
            fleet.follow(spec("Bad Id"), &extensions).is_err(),
            "an unaddressable id"
        );
        fleet.forget("lab");
        assert_eq!(hosts_of(&hub), ["local"]);
        assert_eq!(fleet.len(), 0);
    }
}
