pub(crate) mod catalog;
mod host_desk;
mod host_dialling;
pub(crate) mod host_stream;
mod member;
mod slot_wiring;
mod stream_control;

pub(crate) use catalog::{Provider, Surface};
pub(crate) use host_desk::Roster;
pub use host_desk::{BookError, BookFuture, HostBook, HostDesk, HostNotes, Note, PairingRequest};
pub(crate) use host_dialling::{Dialled, relay_for, slot_for};
pub(crate) use slot_wiring::SlotWiring;
pub(crate) use stream_control::StreamControl;

use std::collections::BTreeMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use daemonapi::Dial;
use protocol::DaemonTransport;
use tokio::runtime::Handle;
use tokio::sync::{Notify, mpsc};

use crate::error::{Error, Result};
use crate::extensions::HostExtensionSet;
use crate::footer::Footers;
use crate::live::OutcomeSink;
use crate::live::fleet::host_stream::HostStream;
use crate::live::fleet::member::Member;
use crate::live::held::HostSpec;
use crate::live::state::Hub;

pub(crate) struct Fleet {
    handle: Handle,
    hub: Arc<Hub>,
    transport: Arc<dyn DaemonTransport>,
    members: Mutex<BTreeMap<String, Member>>,
    outcome: OutcomeSink,
    footers: Arc<Footers>,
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
        })
    }

    pub(crate) fn hub(&self) -> &Arc<Hub> {
        &self.hub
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
        if self.held().contains_key(&spec.id) {
            return Err(Error::Stream(format!("{} is already followed", spec.id)));
        }
        let (spec, dial) = relay_for(&self.transport, spec)
            .ok_or_else(|| Error::Stream("the host id cannot be addressed".to_owned()))?;
        let slot = slot_for(
            &SlotWiring {
                transport: &self.transport,
                extensions,
                handle: &self.handle,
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

    pub(crate) fn steer(
        &self,
        host: Option<&str>,
        control: StreamControl,
    ) {
        self.held()
            .iter()
            .filter(|(id, _)| host.is_none_or(|wanted| wanted == id.as_str()))
            .for_each(|(id, member)| member.tell(id, control));
    }

    pub(crate) fn redial(
        &self,
        host: &str,
    ) {
        if let Some(member) = self.held().get(host) {
            member.redial.notify_waiters();
        }
    }

    pub(crate) fn stop_all(&self) {
        self.held().values().for_each(|member| member.task.abort());
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{FakeDaemon, state};

    fn fleet() -> (Arc<Fleet>, Arc<Hub>) {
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
