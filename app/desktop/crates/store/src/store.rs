mod branch_import;
mod chat_reads;
mod dialogs;
mod draft_reads;
mod folder_browse;
mod local_link;
pub(crate) mod pairing;
mod ports;
mod projects;
pub(crate) mod settings_core;
mod space_themes;

pub use branch_import::{Availability, BranchImport, BranchListing, ImportBranch, ImportPlan};
pub use folder_browse::{BrowseEntry, FolderBrowse, FolderChoice, FolderListing, ROOT_PATH};
pub use local_link::LocalLink;
pub use pairing::device_offer::DeviceOffer;
pub use pairing::offer::Offer;
pub use pairing::offer_state::OfferState;
pub use pairing::pairing_session::{PairingPending, PairingSession, PairingStage, PairingState};
pub use ports::Ports;
pub use projects::landing::Landing;
pub use projects::projects_load::ProjectsLoad;
pub use settings_core::{SettingsAdapter, SystemFonts};
pub use space_themes::{StoredTheme, remember_space, save_space_theme, space_theme, stored_theme};

use std::sync::Arc;

use protocol::DaemonTransport;
use sidebar::Command;
use tokio::runtime::Handle;

use crate::live::DiskFiles;
use crate::live::Fleet;
use crate::live::HostDesk;
use crate::live::HostSpec;
use crate::live::Hub;
use crate::live::SettingsSlot;
use crate::live::State;
use crate::live::panel_loader;
use crate::live::{Dialled, SlotWiring, relay_for, slot_for};
use crate::sidebar_commands::SidebarCommands;
use crate::sidebar_view::SidebarView;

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
        } = wiring;
        let (slots, dials) = slots_for(handle, transport, &desk, hosts);
        let followed: Vec<(String, daemonapi::Client)> = slots
            .iter()
            .map(|slot| (slot.spec.id.clone(), slot.client.clone()))
            .collect();
        let mut state = State::new(slots);
        let settings = SettingsSlot::default();
        state.settings = settings.clone();
        state.keep_files_beside(&desk.notes);
        let hub = Hub::new(state, signal);
        let fleet = Fleet::new(handle, &hub, (transport, Arc::clone(&outcome)));
        followed
            .into_iter()
            .zip(dials)
            .for_each(|(followed, dial)| fleet.run(followed, dial));
        let commands = SidebarCommands {
            hub: Arc::clone(&hub),
            handle: handle.clone(),
            outcome,
            fleet: Arc::clone(&fleet),
            files: Arc::new(DiskFiles::default()),
        };
        Self {
            hub,
            commands,
            fleet,
            desk,
            settings,
        }
    }

    pub fn view(&self) -> SidebarView {
        SidebarView::new(Arc::clone(&self.hub), self.settings.clone())
    }

    pub fn workspace_root(&self) -> Option<std::path::PathBuf> {
        self.hub.read(crate::live::workspace_root::of)
    }

    pub fn commands(&self) -> SidebarCommands {
        self.commands.clone()
    }

    pub fn serves(command: &Command) -> bool {
        let asks = matches!(
            command,
            Command::OwnerAction { values, .. } if values.given().is_none()
        );
        !asks
            && !matches!(
                command,
                Command::OpenSettings
                    | Command::EditTheme
                    | Command::ReopenClosedTab
                    | Command::SetSidebarSide(_)
                    | Command::OpenHostSettings(_)
                    | Command::AddHost
                    | Command::OpenRow(_)
                    | Command::ChooseSpaceFolder(_)
                    | Command::ImportBranches(_)
                    | Command::OpenFile(_)
                    | Command::PreviewFile(_)
                    | Command::OpenReview { .. }
                    | Command::RevealFile { .. }
                    | Command::OpenAllFiles { .. }
                    | Command::OpenTerminalAt { .. }
                    | Command::UploadFile { .. }
                    | Command::UploadPaths { .. }
                    | Command::GenerateImage { .. }
                    | Command::CreateEnvTemplate { .. }
                    | Command::SetFileTreeFlag { .. }
            )
    }

    pub fn focus_chat(
        &self,
        chat: Option<&str>,
    ) {
        self.hub
            .edit_view(|state| state.panels.follow(chat.map(str::to_owned)));
        self.fleet
            .steer(None, crate::live::StreamControl::FollowScopes);
        panel_loader::followed_ask::ask(&self.hub, (&self.commands.handle, &self.commands.outcome));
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
            .steer(None, crate::live::StreamControl::FollowScopes);
    }
}

type Held = (Vec<crate::live::HostSlot>, Vec<Arc<dyn daemonapi::Dial>>);

fn slots_for(
    handle: &Handle,
    transport: &Arc<dyn DaemonTransport>,
    desk: &HostDesk,
    hosts: Vec<Dialled>,
) -> Held {
    let wiring = SlotWiring {
        transport,
        extensions: &desk.extensions,
        handle,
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

#[cfg(test)]
mod tests {
    use daemonapi::Dial;
    use std::sync::{Arc, Mutex};

    use protocol::DaemonTransport;
    use sidebar::{
        ActiveSpace as _, Command, HostId, HostSpaces as _, ProjectId, RowId, ScopeSync, Sink as _,
    };
    use tokio::sync::{Notify, mpsc};

    use super::*;
    use daemonapi::{Connection, Opening};

    use crate::live::Outcome;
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
        let (frames_in, incoming) = mpsc::channel(64);
        let (outgoing, requests) = mpsc::unbounded_channel();
        let changed = Arc::new(Notify::new());
        let wake = Arc::clone(&changed);
        let opened = Opened::default();
        let keep = Arc::clone(&opened);
        let spec = HostSpec {
            id: "local".into(),
            name: "This computer".into(),
            endpoint: None,
        };
        let dial: Arc<dyn Dial> =
            Arc::new(Once(Mutex::new(Some(Connection { incoming, outgoing }))));
        let desk = crate::test_support::desk();
        let wiring = Ports {
            desk,
            signal: Arc::new(move || wake.notify_one()),
            outcome: Arc::new(move |outcome| keep.lock().unwrap().push(outcome)),
        };
        let data = Store::start_with(&Handle::current(), &transport, vec![(spec, dial)], wiring);
        Rig {
            data,
            frames_in,
            requests,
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
        let view = data.view();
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
        let view = rig.data.view();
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
        let commands = rig.data.commands();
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
                .dispatch(Command::Lock(RowId::from("ghost")))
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

    fn the_shells_own_commands_are_not_served_here() {
        assert!(!Store::serves(&Command::OpenSettings));
        assert!(!Store::serves(&Command::ReopenClosedTab));
        assert!(!Store::serves(&Command::AddHost));
        assert!(Store::serves(&Command::RetryHost("box".into())));
        assert!(!Store::serves(&Command::SetSidebarSide(
            sidebar::DockSide::Right
        )));
        assert!(!Store::serves(&Command::OpenRow(RowId::from("x"))));
        assert!(!Store::serves(&Command::SetFileTreeFlag {
            flag: sidebar::FileTreeFlag::Hidden,
            on: false,
        }));
        assert!(Store::serves(&Command::NewThread(ProjectId::from("p"))));
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    fn the_shells_own_as_a_case() -> std::pin::Pin<Box<dyn Future<Output = ()>>> {
        the_shells_own_commands_are_not_served_here();
        Box::pin(std::future::ready(()))
    }

    const CASES: [Case; 3] = [
        || Box::pin(entities_from_the_stream_reach_the_sidebar()),
        || Box::pin(commands_reach_the_daemon_and_the_shells_own_are_refused()),
        the_shells_own_as_a_case,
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
        let root = state.panels.listings.get("").into_iter().flatten();
        root.map(|entry| entry.name.clone()).collect()
    }

    const STUCK: std::time::Duration = std::time::Duration::from_secs(5);

    fn b_listed_on_feature(state: &State) -> bool {
        root_names(state) == ["a.txt", "b.txt"] && state.panels.changes.branch == "feature"
    }

    #[tokio::test(start_paused = true)]
    async fn the_focused_and_open_chats_files_scopes_are_held_and_focused_changes_relist_the_tree()
    {
        let mut rig = start();
        rig.hear_the_space().await;
        let tree = Some(r#"{"op":"sub","scope":"space:p"}"#.to_owned());
        assert_eq!(rig.next_request().await, tree);
        rig.daemon.ok("GET", ROOT, ONE_FILE);
        rig.data.focus_chat(Some("t"));
        let held = Some(r#"{"op":"sub","scope":"files:t"}"#.to_owned());
        assert_eq!(rig.next_request().await, held);
        assert!(rig.until(|state| root_names(state) == ["a.txt"]).await);
        rig.daemon.ok("GET", ROOT, TWO_FILES);
        let status = r#"{"branch":"feature","files":[]}"#;
        rig.daemon.ok("GET", "/v0/chats/t/git/status", status);
        rig.send(B_CREATED).await;
        assert!(
            rig.until(b_listed_on_feature).await,
            "a created file re-lists its folder and git"
        );
        rig.daemon.ok("GET", ROOT, ONE_FILE);
        rig.send(FILES_SYNCED).await;
        assert!(
            rig.until(|state| root_names(state) == ["a.txt"]).await,
            "a snapshot re-lists the root"
        );
        rig.data.focus_chat(None);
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

    #[tokio::test]
    async fn every_gateway_call_reaches_its_layer() {
        run_all().await;
    }
}
