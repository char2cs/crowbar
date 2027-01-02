use std::sync::Arc;

use daemonapi::Call;
use protocol::HostId;
use settings::HOST_RECORDS;
use tokio::runtime::Handle;

use crate::error::{Error, Result};
use crate::journal_sink::emit;
use crate::model::live::fleet::Fleet;
use crate::model::live::fleet::host_desk::roster_event::RosterEvent;
use crate::model::live::fleet::host_desk::{HostDesk, Note};
use crate::model::live::results::asked::Asked;
use crate::model::live::results::outcome::{Outcome, OutcomeSink};
use crate::model::live::state::ChangeSignal;

pub(super) const CLIENTS_PATH: &str = "/v1/clients";
const REFUSED_BY_HOST: u16 = 401;
const NO_CLIENT_ID: &str =
    "This computer has no record of its pairing with the host, so it cannot revoke it there.";
const STILL_LISTED: &str = "It will still list this computer as paired.";

pub(crate) struct Roster {
    pub(super) fleet: Arc<Fleet>,
    desk: HostDesk,
    outcome: OutcomeSink,
    signal: ChangeSignal,
}

impl Roster {
    pub(crate) fn new(
        (fleet, desk): (Arc<Fleet>, HostDesk),
        (outcome, signal): (OutcomeSink, ChangeSignal),
    ) -> Arc<Self> {
        Arc::new(Self {
            fleet,
            desk,
            outcome,
            signal,
        })
    }

    pub(crate) fn revoke(
        self: &Arc<Self>,
        handle: &Handle,
        host: &str,
    ) {
        let roster = Arc::clone(self);
        let host = host.to_owned();
        handle.spawn(async move { roster.revoke_now(&host).await });
    }

    pub(crate) fn remove_anyway(
        self: &Arc<Self>,
        handle: &Handle,
        host: &str,
    ) {
        let roster = Arc::clone(self);
        let host = host.to_owned();
        handle.spawn(async move { roster.forget(&host).await });
    }

    pub(crate) fn rename(
        &self,
        host: &str,
        name: &str,
    ) -> Result<()> {
        let note = self.desk.notes.get(host).unwrap_or_default();
        let name = name.to_owned();
        let named = Note {
            name: name.clone(),
            ..note
        };
        self.desk.notes.put(host, named)?;
        self.fleet.hub().edit(|state| {
            let slot = state.hosts.iter_mut().find(|slot| slot.spec.id == host);
            slot.map(|slot| slot.spec.name = name)
        });
        (self.signal)();
        Ok(())
    }

    pub(crate) fn reconnect(
        &self,
        host: &str,
    ) {
        self.fleet.redial(host);
    }

    fn client_of(
        &self,
        host: &str,
    ) -> Option<daemonapi::Client> {
        self.fleet.hub().read(|state| {
            state
                .hosts
                .iter()
                .find(|slot| slot.spec.id == host && slot.spec.endpoint.is_some())
                .map(|slot| slot.client.clone())
        })
    }

    async fn revoke_now(
        &self,
        host: &str,
    ) {
        let note = self.desk.notes.get(host);
        let note = note.filter(|note| !note.client_id.is_empty());
        let (Some(client), Some(note)) = (self.client_of(host), note) else {
            return self.keep(host, NO_CLIENT_ID);
        };
        let path = format!("{CLIENTS_PATH}/{}", note.client_id);
        match client.send(Call::delete(path)).await {
            Ok(_) => self.forget(host).await,
            Err(error) if holds_nothing(&error) => self.forget(host).await,
            Err(error) if error.answer_lost() => {
                let asked = (&client, note.client_id.as_str());
                self.leave_to_the_host(host, asked).await;
            },
            Err(error) => self.keep(host, &Error::from(error).reason()),
        }
    }

    fn keep(
        &self,
        host: &str,
        why: &str,
    ) {
        let message = format!("Couldn’t revoke it on the host: {why} {STILL_LISTED}");
        self.fleet.hub().edit(|state| {
            state.unrevoked.insert(host.to_owned(), message.clone());
        });
        self.fail(host, message);
        (self.signal)();
    }

    fn fail(
        &self,
        host: &str,
        why: String,
    ) {
        let asked = Asked::record(HOST_RECORDS, host);
        (self.outcome)(Outcome::Failed(why).answering(asked));
    }

    pub(super) async fn forget(
        &self,
        host: &str,
    ) {
        self.fleet.forget(host);
        if let Ok(id) = HostId::new(host) {
            self.desk.extensions.forget(&id);
        }
        if let Err(error) = &self.desk.book.unpair(host).await {
            emit(&RosterEvent::KeyKept { error, host });
            self.fail(host, error.to_string());
        }
        if let Err(error) = &self.desk.notes.remove(host) {
            emit(&RosterEvent::NoteKept { error, host });
        }
        (self.signal)();
    }
}

pub(super) fn holds_nothing(error: &daemonapi::Error) -> bool {
    matches!(error, daemonapi::Error::Refused { status, .. } if *status == REFUSED_BY_HOST)
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;

    use super::*;
    use crate::extensions::HostExtensionSet;
    use crate::model::live::held::{HostSpec, LinkState};
    use crate::model::live::state::Hub;
    use crate::test_support::{CLIENT, FakeBook, FakeDaemon, notes, state};

    struct Rig {
        roster: Arc<Roster>,
        book: Arc<FakeBook>,
        daemon: Arc<FakeDaemon>,
        hub: Arc<Hub>,
        told: Arc<Mutex<Vec<Outcome>>>,
        fleet: Arc<Fleet>,
    }

    fn desk_in(book: &Arc<FakeBook>) -> HostDesk {
        let notes = Arc::new(notes());
        let note = Note {
            name: "Lab".into(),
            client_id: CLIENT.into(),
            fingerprint: "f".into(),
        };
        notes.put("lab", note).unwrap();
        HostDesk {
            book: Arc::<FakeBook>::clone(book),
            notes,
            extensions: Arc::new(HostExtensionSet::new(FakeDaemon::shared())),
        }
    }

    fn rig() -> Rig {
        let book = Arc::new(FakeBook::default());
        let (state, daemon) = state();
        let transport: Arc<dyn protocol::DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let hub = Hub::new(state, Arc::new(|| {}));
        let fleet = Fleet::new(
            &Handle::current(),
            &hub,
            crate::test_support::quiet_wiring(&transport),
        );
        let desk = desk_in(&book);
        let spec = HostSpec {
            id: "lab".into(),
            name: "Lab".into(),
            endpoint: Some("box:3737".into()),
        };
        fleet.follow(spec, &desk.extensions).unwrap();
        let told = Arc::new(Mutex::new(Vec::new()));
        let sink = Arc::clone(&told);
        let outcome: OutcomeSink = Arc::new(move |outcome| sink.lock().unwrap().push(outcome));
        let roster = Roster::new((Arc::clone(&fleet), desk), (outcome, Arc::new(|| {})));
        Rig {
            roster,
            book,
            daemon,
            hub,
            told,
            fleet,
        }
    }

    fn listed(rig: &Rig) -> usize {
        rig.hub.read(|state| state.hosts.len())
    }

    const DELETE: &str = "/v1/clients/client-1";

    async fn a_host_that_revokes_is_forgotten_everywhere() {
        let rig = rig();
        let lab = HostId::new("lab").unwrap();
        let held = rig.roster.desk.extensions.on(&lab);
        rig.daemon.ok("DELETE", DELETE, "null");
        rig.roster.revoke_now("lab").await;
        assert!(!Arc::ptr_eq(&held, &rig.roster.desk.extensions.on(&lab)));
        assert_eq!(listed(&rig), 1);
        assert_eq!(rig.fleet.len(), 0);
        assert_eq!(rig.book.unpaired(), ["lab"]);
        assert_eq!(rig.roster.desk.notes.get("lab"), None);
        assert!(rig.daemon.seen().iter().any(|seen| seen.method == "DELETE"));
    }

    async fn a_host_that_refuses_this_client_holds_nothing_to_revoke() {
        let rig = rig();
        rig.daemon.answer(
            ("DELETE", DELETE),
            401,
            r#"{"success":false,"error":"unknown client"}"#,
        );
        rig.roster.revoke_now("lab").await;
        assert_eq!(listed(&rig), 1);
        assert!(rig.told.lock().unwrap().is_empty());
    }

    fn assert_failed_for_the_lab(
        rig: &Rig,
        why: &str,
    ) {
        let told = rig.told.lock().unwrap();
        let [Outcome::Answered { asked, then }] = &told[..] else {
            panic!("{told:?}");
        };
        assert_eq!(*asked, Asked::record(HOST_RECORDS, "lab"));
        assert!(matches!(&**then, Outcome::Failed(text) if text.contains(why)));
    }

    async fn a_failed_revoke_keeps_the_host_until_it_is_removed_anyway() {
        let rig = rig();
        rig.daemon.answer(
            ("DELETE", DELETE),
            500,
            r#"{"success":false,"error":"disk"}"#,
        );
        rig.roster.revoke_now("lab").await;
        assert_eq!(listed(&rig), 2);
        assert!(rig.hub.read(|state| state.unrevoked.contains_key("lab")));
        assert_failed_for_the_lab(&rig, "still list");
        rig.roster.forget("lab").await;
        assert_eq!(listed(&rig), 1);
        assert!(rig.hub.read(|state| state.unrevoked.is_empty()));
    }

    const LISTED: &str = r#"{"success":true,"data":[{"id":"client-1"}]}"#;
    const REVOKED: &str =
        r#"{"success":true,"data":[{"id":"client-1","revokedAt":"2026-06-01T12:00:00Z"}]}"#;
    const ENDS: [(u16, &str, usize); 3] = [
        (200, LISTED, 2),
        (200, REVOKED, 1),
        (401, r#"{"success":false,"error":"unknown client"}"#, 1),
    ];

    fn link(
        rig: &Rig,
        link: LinkState,
    ) {
        rig.hub.edit(|state| state.link("lab", link));
    }

    async fn a_lost_revoke_is_told_by_the_host() {
        for (status, answer, hosts) in ENDS {
            let rig = rig();
            link(&rig, LinkState::Live);
            rig.daemon
                .proxied(("DELETE", DELETE), 502, protocol::ANSWER_LOST);
            rig.daemon.answer(("GET", CLIENTS_PATH), status, answer);
            rig.roster.revoke_now("lab").await;
            assert_eq!(listed(&rig), hosts, "{answer}");
            assert!(rig.hub.read(|state| state.unrevoked.is_empty()));
            assert!(rig.told.lock().unwrap().is_empty(), "{answer}");
        }
    }

    async fn a_lost_revoke_waits_for_the_host_to_be_back() {
        let rig = rig();
        link(&rig, LinkState::Live);
        link(&rig, LinkState::Down);
        rig.daemon
            .proxied(("DELETE", DELETE), 502, protocol::ANSWER_LOST);
        let mut revoking = std::pin::pin!(rig.roster.revoke_now("lab"));
        let now = std::future::poll_fn(|cx| std::task::Poll::Ready(revoking.as_mut().poll(cx)));
        assert!(now.await.is_pending(), "nobody knows yet");
        assert_eq!(listed(&rig), 2);
        assert!(rig.told.lock().unwrap().is_empty());
        rig.daemon.answer(("GET", CLIENTS_PATH), 401, ENDS[2].1);
        link(&rig, LinkState::Unpaired);
        revoking.await;
        assert_eq!(listed(&rig), 1);
    }

    async fn a_new_name_is_kept_and_shown_and_a_key_stays_revocable() {
        let rig = rig();
        rig.roster.rename("lab", "Garage").unwrap();
        let note = rig.roster.desk.notes.get("lab").unwrap();
        assert_eq!(
            (note.name.as_str(), note.client_id.as_str()),
            ("Garage", CLIENT)
        );
        let shown = rig.hub.read(|state| state.hosts[1].spec.name.clone());
        assert_eq!(shown, "Garage");
        rig.roster.desk.notes.remove("lab").unwrap();
        rig.roster.rename("lab", "Attic").unwrap();
        rig.roster.revoke_now("lab").await;
        assert_failed_for_the_lab(&rig, "no record");
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 6] = [
        || Box::pin(a_lost_revoke_is_told_by_the_host()),
        || Box::pin(a_lost_revoke_waits_for_the_host_to_be_back()),
        || Box::pin(a_host_that_revokes_is_forgotten_everywhere()),
        || Box::pin(a_host_that_refuses_this_client_holds_nothing_to_revoke()),
        || Box::pin(a_new_name_is_kept_and_shown_and_a_key_stays_revocable()),
        || Box::pin(a_failed_revoke_keeps_the_host_until_it_is_removed_anyway()),
    ];

    async fn run_all() {
        for case in CASES {
            case().await;
        }
    }

    #[tokio::test]
    async fn every_case_ends_as_it_says() {
        run_all().await;
    }
}
