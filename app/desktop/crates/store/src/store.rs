mod chat;
mod dialogs;
pub(crate) mod pair;
mod serving;
pub(crate) mod settings_core;
pub(crate) mod spaces;

pub use pair::link_recovery::LinkRecovery;
pub use pair::local_link::LocalLink;
pub use pair::pairing::device_offer::DeviceOffer;
pub use pair::pairing::offer::Offer;
pub use pair::pairing::offer_state::OfferState;
pub use pair::pairing::pairing_session::{
    EndpointError, PairingPending, PairingSession, PairingStage, PairingState, new_host_id,
    normalized_endpoint,
};
pub use pair::ports::Ports;
pub use settings_core::{SettingsAdapter, SystemFonts};
pub use spaces::folder_browse::{
    BrowseEntry, FolderBrowse, FolderChoice, FolderListing, ROOT_PATH,
};
pub use spaces::projects::landing::Landing;
pub use spaces::projects::projects_load::ProjectsLoad;
pub use spaces::space_themes::{
    StoredTheme, remember_space, save_space_theme, space_theme, stored_theme,
};

use std::sync::Arc;

use protocol::DaemonTransport;
use sidebar::Command;
use tokio::runtime::Handle;

use crate::model::live::DiskFiles;
use crate::model::live::Fleet;
use crate::model::live::FleetWiring;
use crate::model::live::Follower;
use crate::model::live::HostDesk;
use crate::model::live::HostSpec;
use crate::model::live::Hub;
use crate::model::live::OutcomeSink;
use crate::model::live::Presence;
use crate::model::live::SettingsSlot;
use crate::model::live::State;
use crate::model::live::{Dialled, SlotWiring, relay_for, slot_for};
use crate::model::sidebar::sidebar_commands::SidebarCommands;
use crate::model::sidebar::sidebar_view::SidebarView;

pub struct Store {
    pub(crate) hub: Arc<Hub>,
    pub(crate) commands: SidebarCommands,
    pub(crate) fleet: Arc<Fleet>,
    pub(crate) desk: HostDesk,
    pub(crate) settings: SettingsSlot,
}

impl std::fmt::Debug for Store {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Store")
            .field("streams", &self.fleet.len())
            .finish_non_exhaustive()
    }
}

impl Store {
    pub fn start(
        handle: &Handle,
        transport: &Arc<dyn DaemonTransport>,
        hosts: Vec<HostSpec>,
        wiring: Ports,
    ) -> Self {
        let dialled = hosts
            .into_iter()
            .filter_map(|spec| relay_for(transport, spec))
            .collect();
        Self::start_with(handle, transport, dialled, wiring)
    }

    pub(crate) fn start_with(
        handle: &Handle,
        transport: &Arc<dyn DaemonTransport>,
        hosts: Vec<Dialled>,
        wiring: Ports,
    ) -> Self {
        let Ports {
            desk,
            signal,
            outcome,
            longest_wait,
        } = wiring;
        let (slots, dials) = slots_for(transport, &desk, hosts);
        let followed: Vec<(String, daemonapi::Client)> = slots
            .iter()
            .map(|slot| (slot.spec.id.clone(), slot.client.clone()))
            .collect();
        let settings = SettingsSlot::default();
        let mut state = State::new(slots);
        state.settings = settings.clone();
        state.keep_files_beside(&desk.notes);
        desk.extensions.wake(Arc::clone(&signal));
        let hub = Hub::new(state, signal);
        let fleet = Fleet::new(
            handle,
            &hub,
            FleetWiring {
                transport,
                outcome: Arc::clone(&outcome),
                longest_wait,
            },
        );
        followed
            .into_iter()
            .zip(dials)
            .for_each(|(followed, dial)| fleet.run(followed, dial));
        let commands = commands_on(&fleet, outcome);
        Self {
            hub,
            commands,
            fleet,
            desk,
            settings,
        }
    }

    pub fn view(
        &self,
        follower: Follower,
    ) -> SidebarView {
        SidebarView::new(Arc::clone(&self.hub), (self.settings.clone(), follower))
    }

    pub fn workspace_root(
        &self,
        follower: Follower,
    ) -> Option<std::path::PathBuf> {
        self.hub
            .read(|state| crate::model::live::workspace_root::of(state, follower))
    }

    pub fn commands(
        &self,
        follower: Follower,
    ) -> SidebarCommands {
        SidebarCommands {
            follower,
            ..self.commands.clone()
        }
    }

    pub fn presence(&self) -> &Presence {
        self.fleet.presence()
    }

    pub fn serves(command: &Command) -> bool {
        serving::serves(command)
    }

    pub fn watch_chats(
        &self,
        chats: std::collections::BTreeSet<String>,
    ) {
        if self.hub.read(|state| state.watched_chats == chats) {
            return;
        }
        self.hub.edit_view(|state| state.watched_chats = chats);
        self.fleet
            .steer(None, crate::model::live::StreamControl::FollowScopes);
    }
}

type Held = (
    Vec<crate::model::live::HostSlot>,
    Vec<Arc<dyn daemonapi::Dial>>,
);

fn slots_for(
    transport: &Arc<dyn DaemonTransport>,
    desk: &HostDesk,
    hosts: Vec<Dialled>,
) -> Held {
    let wiring = SlotWiring {
        transport,
        extensions: &desk.extensions,
    };
    hosts
        .into_iter()
        .filter_map(|(spec, dial)| slot_for(&wiring, spec).map(|slot| (slot, dial)))
        .unzip()
}

impl Drop for Store {
    fn drop(&mut self) {
        self.fleet.stop_all();
    }
}

fn commands_on(
    fleet: &Arc<Fleet>,
    outcome: OutcomeSink,
) -> SidebarCommands {
    SidebarCommands {
        hub: Arc::clone(fleet.hub()),
        handle: fleet.handle().clone(),
        outcome,
        fleet: Arc::clone(fleet),
        files: Arc::new(DiskFiles::default()),
        follower: Follower::MAIN,
    }
}

#[cfg(test)]
mod tests {
    use std::sync::{Arc, Mutex};

    use daemonapi::{Connection, Dial, Opening};
    use protocol::DaemonTransport;
    use tokio::sync::{Notify, mpsc};

    use sidebar::{
        ActiveSpace as _, Command, CurrentChat as _, HostId, HostSpaces as _, ProjectId, RowId,
        ScopeSync, Sink as _,
    };

    use super::*;

    use crate::model::live::Outcome;
    use crate::test_support::rigs::stream_rig::pair;
    use crate::test_support::{FakeDaemon, frames};

    fn refused_when_used(taken: Option<Connection>) -> daemonapi::Result<Connection> {
        taken.ok_or_else(|| daemonapi::Error::Stream("used".into()))
    }

    struct Once(Mutex<Option<Connection>>);

    impl Dial for Once {
        fn open(&self) -> Opening<'_> {
            let taken = self.0.lock().ok().and_then(|mut slot| slot.take());
            Box::pin(std::future::ready(refused_when_used(taken)))
        }
    }

    fn entity_texts() -> Vec<String> {
        frames()
        .into_iter()
        .filter_map(|frame| match frame {
            daemonapi::Frame::Entity { kind, id, data, .. } => Some(
                serde_json::json!({"t": "entity", "scope": "spaces", "kind": kind, "id": id, "v": 1, "data": data})
                    .to_string(),
            ),
            _ => None,
        })
        .collect()
    }

    type Opened = Arc<Mutex<Vec<Outcome>>>;

    struct Rig {
        data: Store,
        frames_in: mpsc::Sender<String>,
        requests: mpsc::UnboundedReceiver<String>,
        changed: Arc<Notify>,
        opened: Opened,
        daemon: Arc<FakeDaemon>,
    }

    fn start() -> Rig {
        let daemon = FakeDaemon::shared();
        daemon.ok(
            "GET",
            "/v1/providers",
            r#"[{"id":"claude","enabled":true,"connected":true}]"#,
        );
        daemon.ok("POST", "/v1/spaces/p/threads", "{}");
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let (connection, peer) = pair();
        let changed = Arc::new(Notify::new());
        let wake = Arc::clone(&changed);
        let opened = Opened::default();
        let keep = Arc::clone(&opened);
        let spec = HostSpec {
            id: "local".into(),
            name: "This computer".into(),
            endpoint: None,
        };
        let dial: Arc<dyn Dial> = Arc::new(Once(Mutex::new(Some(connection))));
        let desk = crate::test_support::desk();
        let wiring = Ports {
            desk,
            signal: Arc::new(move || wake.notify_one()),
            outcome: Arc::new(move |outcome| keep.lock().unwrap().push(outcome)),
            longest_wait: crate::test_support::LONGEST_WAIT,
        };
        let data = Store::start_with(&Handle::current(), &transport, vec![(spec, dial)], wiring);
        Rig {
            data,
            frames_in: peer.frames,
            requests: peer.requests,
            changed,
            opened,
            daemon,
        }
    }

    impl Rig {
        async fn hear_the_space(&mut self) {
            self.frames_in
                .send(r#"{"t":"ready","epoch":"e"}"#.to_owned())
                .await
                .unwrap();
            self.requests.recv().await.unwrap();
            send_entities(&self.frames_in).await;
            self.frames_in
                .send(r#"{"t":"synced","scope":"spaces","unread":[]}"#.into())
                .await
                .unwrap();
            self.send(r#"{"t":"synced","scope":"space:p"}"#).await;
            until_ready(&self.data, &self.changed).await;
        }

        async fn until(
            &self,
            ready: impl Fn(&State) -> bool,
        ) -> bool {
            let reached = reached(&self.data.hub, &self.changed, ready);
            tokio::time::timeout(STUCK, reached).await.is_ok()
        }

        async fn next_request(&mut self) -> Option<String> {
            let asked = tokio::time::timeout(STUCK, self.requests.recv()).await;
            asked.ok().flatten()
        }

        async fn send(
            &self,
            frame: &str,
        ) {
            self.frames_in.send(frame.to_owned()).await.unwrap();
        }
    }

    async fn reached(
        hub: &Hub,
        changed: &Notify,
        ready: impl Fn(&State) -> bool,
    ) {
        while !hub.read(&ready) {
            changed.notified().await;
        }
    }

    async fn send_entities(frames_in: &mpsc::Sender<String>) {
        for text in entity_texts() {
            frames_in.send(text).await.unwrap();
        }
    }

    async fn until_ready(
        data: &Store,
        changed: &Notify,
    ) {
        let view = data.view(Follower::MAIN);
        while view.sync_on(&HostId::from("local")) != ScopeSync::Ready {
            changed.notified().await;
        }
    }

    async fn until_opened(
        opened: &Opened,
        changed: &Notify,
    ) {
        while opened.lock().unwrap().is_empty() {
            changed.notified().await;
        }
    }

    async fn entities_from_the_stream_reach_the_sidebar() {
        let mut rig = start();
        let view = rig.data.view(Follower::MAIN);
        assert_eq!(
            view.sync_on(&HostId::from("local")),
            ScopeSync::Pending,
            "nothing has been heard yet"
        );
        rig.hear_the_space().await;
        let rows = view.tree(&ProjectId::from("p")).rows;
        assert!(
            rows.iter()
                .any(|row| row.id.as_str() == "hc" && row.label == "Hello")
        );
    }

    async fn commands_reach_the_daemon_and_the_shells_own_are_refused() {
        let mut rig = start();
        rig.hear_the_space().await;
        let commands = rig.data.commands(Follower::MAIN);
        commands
            .dispatch(Command::NewChat(ProjectId::from("p")))
            .unwrap();
        until_opened(&rig.opened, &rig.changed).await;
        assert!(matches!(
            rig.opened.lock().unwrap()[0],
            Outcome::OpenChat { .. }
        ));
        assert!(
            commands
                .dispatch(Command::CancelMove(RowId::from("ghost")))
                .is_err()
        );
        let asking = Command::OwnerAction {
            space: ProjectId::from("p"),
            folder: None,
            extension: "git".into(),
            action: "git.add-repo".into(),
            values: Box::new(sidebar::OwnerValues::Directory {
                title: "T".into(),
                submit: "S".into(),
            }),
        };
        assert!(commands.dispatch(asking).is_err());
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 2] = [
        || Box::pin(entities_from_the_stream_reach_the_sidebar()),
        || Box::pin(commands_reach_the_daemon_and_the_shells_own_are_refused()),
    ];

    async fn run_all() {
        for case in CASES {
            case().await;
        }
    }

    const ONE_FILE: &str = r#"[{"name":"a.txt","path":"a.txt","type":"file"}]"#;
    const TWO_FILES: &str = r#"[{"name":"a.txt","path":"a.txt","type":"file"},{"name":"b.txt","path":"b.txt","type":"file"}]"#;
    const B_CREATED: &str = r#"{"t":"signal","scope":"files:t","kind":"file_change","data":{"type":"created","path":"b.txt","wsId":"b"}}"#;
    const FILES_SYNCED: &str = r#"{"t":"synced","scope":"files:t"}"#;
    const ROOT: &str = "/v1/threads/t/files/tree?path=.";

    fn root_names(state: &State) -> Vec<String> {
        let panel = state.panels.panel(Follower::MAIN);
        let root = panel.and_then(|panel| panel.listings.get(""));
        root.into_iter()
            .flatten()
            .map(|entry| entry.name.clone())
            .collect()
    }

    const STUCK: std::time::Duration = std::time::Duration::from_secs(5);

    fn b_listed(state: &State) -> bool {
        root_names(state) == ["a.txt", "b.txt"]
    }

    #[tokio::test(start_paused = true)]
    async fn the_focused_and_open_chats_files_scopes_are_held_and_focused_changes_relist_the_tree()
    {
        let mut rig = start();
        rig.hear_the_space().await;
        let operations = Some(r#"{"op":"sub","scope":"operations"}"#.to_owned());
        assert_eq!(rig.next_request().await, operations);
        let tree = Some(r#"{"op":"sub","scope":"space:p"}"#.to_owned());
        assert_eq!(rig.next_request().await, tree);
        rig.daemon.ok("GET", ROOT, ONE_FILE);
        rig.data.follow(Follower::MAIN, Some("t"));
        let held = Some(r#"{"op":"sub","scope":"files:t"}"#.to_owned());
        assert_eq!(rig.next_request().await, held);
        assert!(rig.until(|state| root_names(state) == ["a.txt"]).await);
        rig.daemon.ok("GET", ROOT, TWO_FILES);
        rig.send(B_CREATED).await;
        assert!(
            rig.until(b_listed).await,
            "a created file re-lists its folder"
        );
        rig.daemon.ok("GET", ROOT, ONE_FILE);
        rig.send(FILES_SYNCED).await;
        assert!(
            rig.until(|state| root_names(state) == ["a.txt"]).await,
            "a snapshot re-lists the root"
        );
        rig.data.follow(Follower::MAIN, None);
        let released = Some(r#"{"op":"unsub","scope":"files:t"}"#.to_owned());
        assert_eq!(rig.next_request().await, released);
        rig.data.watch_chats(["bo".to_owned()].into());
        let watched = Some(r#"{"op":"sub","scope":"files:bo"}"#.to_owned());
        assert_eq!(
            rig.next_request().await,
            watched,
            "an open chat's thread is held unfocused"
        );
    }

    fn sub(
        op: &str,
        scope: &str,
    ) -> String {
        format!(r#"{{"op":"{op}","scope":"{scope}"}}"#)
    }

    async fn until_asked(
        daemon: &FakeDaemon,
        path: &str,
    ) {
        while !daemon.seen().iter().any(|call| call.path == path) {
            tokio::task::yield_now().await;
        }
    }

    async fn each_follower_reads_and_commands_its_own_chat(
        rig: &Rig,
        pip: Follower,
    ) {
        let chats = [Follower::MAIN, pip].map(|follower| rig.data.view(follower).current_chat());
        assert_eq!(chats, [Some(RowId::from("t")), Some(RowId::from("hc"))]);
        let refresh = || Command::RefreshDirectory { path: "src".into() };
        rig.data.commands(pip).dispatch(refresh()).unwrap();
        until_asked(&rig.daemon, "/v1/threads/hc/files/tree?path=src").await;
        rig.data
            .commands(Follower::MAIN)
            .dispatch(refresh())
            .unwrap();
        until_asked(&rig.daemon, "/v1/threads/t/files/tree?path=src").await;
    }

    #[tokio::test(start_paused = true)]
    async fn a_second_follower_holds_its_own_chats_scopes_and_commands_until_released() {
        let mut rig = start();
        rig.hear_the_space().await;
        assert_eq!(rig.next_request().await, Some(sub("sub", "operations")));
        assert_eq!(rig.next_request().await, Some(sub("sub", "space:p")));
        rig.data.follow(Follower::MAIN, Some("t"));
        assert_eq!(rig.next_request().await, Some(sub("sub", "files:t")));
        let pip = rig.data.add_follower();
        rig.data.follow(pip, Some("hc"));
        assert_eq!(rig.next_request().await, Some(sub("sub", "files:hc")));
        each_follower_reads_and_commands_its_own_chat(&rig, pip).await;
        rig.data.release_follower(pip);
        assert_eq!(rig.next_request().await, Some(sub("unsub", "files:hc")));
        rig.data.follow(pip, Some("hc"));
        rig.data.follow(Follower::MAIN, None);
        assert_eq!(
            rig.next_request().await,
            Some(sub("unsub", "files:t")),
            "a released follower follows nothing again"
        );
        assert_eq!(rig.data.view(pip).current_chat(), None);
    }

    #[tokio::test]
    async fn every_gateway_call_reaches_its_layer() {
        run_all().await;
    }
}
