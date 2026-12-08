mod branch_import;
mod chat_reads;
mod dialogs;
mod draft_reads;
mod folder_browse;
mod local_link;
mod pairing;
mod ports;
mod projects;
pub(crate) mod settings_core;
mod space_themes;
mod system_check;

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
pub use system_check::{SystemCheck, Tool, ToolReport};

use std::sync::Arc;

use protocol::DaemonTransport;
use sidebar::Command;
use tokio::runtime::Handle;

use crate::live::DiskFiles;
use crate::live::Fleet;
use crate::live::Follower;
use crate::live::HostDesk;
use crate::live::HostSpec;
use crate::live::Hub;
use crate::live::SettingsSlot;
use crate::live::State;
use crate::live::panel_loader;
use crate::live::{Dialled, relay_for, slot_for};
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
        let (slots, dials): (Vec<_>, Vec<_>) = hosts
            .into_iter()
            .filter_map(|(spec, dial)| slot_for(transport, spec).map(|slot| (slot, dial)))
            .unzip();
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
            follower: Follower::MAIN,
        };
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
            .read(|state| crate::live::workspace_root::of(state, follower))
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

    pub fn add_follower(&self) -> Follower {
        self.hub.edit_view(|state| state.panels.add())
    }

    pub fn release_follower(
        &self,
        follower: Follower,
    ) {
        self.hub.edit_view(|state| state.panels.release(follower));
        self.fleet
            .steer(None, crate::live::StreamControl::FollowScopes);
    }

    pub fn serves(command: &Command) -> bool {
        !matches!(
            command,
            Command::OpenSettings
                | Command::EditTheme
                | Command::ReopenClosedTab
                | Command::SetSidebarSide(_)
                | Command::OpenHostSettings(_)
                | Command::AddHost
                | Command::OpenRow(_)
                | Command::ImportRepo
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

    pub fn follow(
        &self,
        follower: Follower,
        chat: Option<&str>,
    ) {
        let chat = chat.map(str::to_owned);
        if !self
            .hub
            .edit_view(|state| state.panels.follow(follower, chat))
        {
            return;
        }
        self.fleet
            .steer(None, crate::live::StreamControl::FollowScopes);
        let wiring = (&self.commands.handle, &self.commands.outcome);
        panel_loader::followed_ask::ask_for(&self.hub, follower, wiring);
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

impl Drop for Store {
    fn drop(&mut self) {
        self.fleet.stop_all();
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{
        ActiveSpace as _, Command, CurrentChat as _, HostId, HostSpaces as _, ProjectId, RowId,
        ScopeSync, Sink as _,
    };

    use super::*;

    use crate::live::Outcome;
    use crate::test_support::{FakeDaemon, StoreRig};

    async fn entities_from_the_stream_reach_the_sidebar() {
        let mut rig = StoreRig::start();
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
        let mut rig = StoreRig::start();
        rig.hear_the_space().await;
        let commands = rig.data.commands(Follower::MAIN);
        commands
            .dispatch(Command::NewChat(ProjectId::from("p")))
            .unwrap();
        assert!(matches!(rig.first_opened().await, Outcome::OpenChat { .. }));
        assert!(
            commands
                .dispatch(Command::Lock(RowId::from("ghost")))
                .is_err()
        );
        assert!(commands.dispatch(Command::ImportRepo).is_err());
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
    const B_CREATED: &str = r#"{"t":"signal","scope":"files:b","kind":"file_change","data":{"type":"created","path":"b.txt","wsId":"b"}}"#;
    const FILES_SYNCED: &str = r#"{"t":"synced","scope":"files:b"}"#;
    const ROOT: &str = "/v0/chats/t/files/tree?path=.";

    fn root_names(state: &State) -> Vec<String> {
        let panel = state.panels.panel(Follower::MAIN);
        let root = panel.and_then(|panel| panel.listings.get(""));
        root.into_iter()
            .flatten()
            .map(|entry| entry.name.clone())
            .collect()
    }

    fn b_listed_on_feature(state: &State) -> bool {
        let branch = state
            .panels
            .panel(Follower::MAIN)
            .map(|panel| panel.changes.branch.as_str());
        root_names(state) == ["a.txt", "b.txt"] && branch == Some("feature")
    }

    #[tokio::test(start_paused = true)]
    async fn the_focused_and_open_chats_files_scopes_are_held_and_focused_changes_relist_the_tree()
    {
        let mut rig = StoreRig::start();
        rig.hear_the_space().await;
        rig.daemon.ok("GET", ROOT, ONE_FILE);
        rig.data.follow(Follower::MAIN, Some("t"));
        let held = Some(r#"{"op":"sub","scope":"files:b"}"#.to_owned());
        assert_eq!(rig.next_request().await, held);
        let forge = Some(r#"{"op":"sub","scope":"forge:b"}"#.to_owned());
        assert_eq!(rig.next_request().await, forge, "and its pull request");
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
        rig.data.follow(Follower::MAIN, None);
        let released = Some(r#"{"op":"unsub","scope":"files:b"}"#.to_owned());
        assert_eq!(rig.next_request().await, released);
        let unforged = Some(r#"{"op":"unsub","scope":"forge:b"}"#.to_owned());
        assert_eq!(rig.next_request().await, unforged);
        rig.data.watch_chats(["bo".to_owned()].into());
        let watched = Some(r#"{"op":"sub","scope":"files:b"}"#.to_owned());
        assert_eq!(
            rig.next_request().await,
            watched,
            "an open chat's workspace is held unfocused"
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
        rig: &StoreRig,
        pip: Follower,
    ) {
        let chats = [Follower::MAIN, pip].map(|follower| rig.data.view(follower).current_chat());
        assert_eq!(chats, [Some(RowId::from("t")), Some(RowId::from("hc"))]);
        let refresh = || Command::RefreshDirectory { path: "src".into() };
        rig.data.commands(pip).dispatch(refresh()).unwrap();
        until_asked(&rig.daemon, "/v0/chats/hc/files/tree?path=src").await;
        rig.data
            .commands(Follower::MAIN)
            .dispatch(refresh())
            .unwrap();
        until_asked(&rig.daemon, "/v0/chats/t/files/tree?path=src").await;
    }

    #[tokio::test(start_paused = true)]
    async fn a_second_follower_holds_its_own_chats_scopes_and_commands_until_released() {
        let mut rig = StoreRig::start();
        rig.hear_the_space().await;
        rig.data.follow(Follower::MAIN, Some("t"));
        assert_eq!(rig.next_request().await, Some(sub("sub", "files:b")));
        assert_eq!(rig.next_request().await, Some(sub("sub", "forge:b")));
        let pip = rig.data.add_follower();
        rig.data.follow(pip, Some("bo"));
        rig.data.follow(pip, Some("hc"));
        let held = (rig.next_request().await, rig.next_request().await);
        assert_eq!(
            held,
            (Some(sub("sub", "files:hw")), Some(sub("sub", "forge:hw"))),
            "a chat of an already held workspace asks nothing more"
        );
        each_follower_reads_and_commands_its_own_chat(&rig, pip).await;
        rig.data.release_follower(pip);
        let released = (rig.next_request().await, rig.next_request().await);
        assert_eq!(
            released,
            (
                Some(sub("unsub", "files:hw")),
                Some(sub("unsub", "forge:hw"))
            )
        );
        rig.data.follow(pip, Some("hc"));
        rig.data.follow(Follower::MAIN, None);
        let main_released = (rig.next_request().await, rig.next_request().await);
        assert_eq!(
            main_released,
            (Some(sub("unsub", "files:b")), Some(sub("unsub", "forge:b"))),
            "a released follower follows nothing again"
        );
        assert_eq!(rig.data.view(pip).current_chat(), None);
    }

    #[tokio::test]
    async fn every_gateway_call_reaches_its_layer() {
        run_all().await;
    }
}
