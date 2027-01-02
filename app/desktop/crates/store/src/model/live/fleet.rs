pub(crate) mod catalog;
mod host_desk;
mod host_dialling;
pub(crate) mod host_stream;
pub(crate) mod stream;
pub(crate) mod turn;

pub(crate) use catalog::{Provider, Surface, id_words};
pub(crate) use host_desk::Roster;
pub use host_desk::{BookError, BookFuture, HostBook, HostDesk, HostNotes, Note, PairingRequest};
pub(crate) use host_dialling::{Dialled, relay_for, slot_for};
pub(crate) use stream::fleet_wiring::FleetWiring;
pub use stream::presence::Presence;
pub(crate) use stream::slot_wiring::SlotWiring;
pub(crate) use stream::stream_control::StreamControl;

use std::collections::BTreeMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};
use std::time::Duration;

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
    longest_wait: Duration,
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
        wiring: FleetWiring<'_>,
    ) -> Arc<Self> {
        Arc::new(Self {
            handle: handle.clone(),
            hub: Arc::clone(hub),
            transport: Arc::clone(wiring.transport),
            members: Mutex::default(),
            footers: Arc::new(Footers::new(handle, Arc::clone(&wiring.outcome))),
            outcome: wiring.outcome,
            presence: Presence::default(),
            longest_wait: wiring.longest_wait,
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
            longest_wait: self.longest_wait,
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
    use daemonapi::Opening;
    use tokio::sync::Semaphore;

    use super::*;
    use crate::test_support::rigs::stream_rig::refused_when_empty;
    use crate::test_support::{FakeDaemon, LONGEST_WAIT, local, quiet_wiring, state};

    pub(super) fn fleet() -> (Arc<Fleet>, Arc<Hub>) {
        fleet_waiting(LONGEST_WAIT)
    }

    fn fleet_waiting(longest_wait: Duration) -> (Arc<Fleet>, Arc<Hub>) {
        let (state, daemon) = state();
        let transport: Arc<dyn DaemonTransport> = daemon;
        let hub = Hub::new(state, Arc::new(|| {}));
        let wiring = FleetWiring {
            longest_wait,
            ..quiet_wiring(&transport)
        };
        (Fleet::new(&Handle::current(), &hub, wiring), hub)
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

    struct Away(Semaphore);

    impl Dial for Away {
        fn open(&self) -> Opening<'_> {
            self.0.add_permits(1);
            let nobody = refused_when_empty(None);
            Box::pin(std::future::ready(nobody))
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_host_that_is_away_is_asked_no_later_than_the_longest_wait() {
        let (fleet, _hub) = fleet_waiting(Duration::from_secs(5));
        let dial = Arc::new(Away(Semaphore::new(0)));
        let client = daemonapi::Client::new(FakeDaemon::shared(), local());
        fleet.run(("local".into(), client), Arc::clone(&dial) as Arc<dyn Dial>);
        tokio::time::sleep(Duration::from_millis(27_500)).await;
        let asked = dial.0.available_permits();
        assert_eq!(asked, 9, "five in the first 4 s, then one every 5 s");
    }
}
