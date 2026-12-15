mod chat_reads;
mod dialogs;
mod draft_reads;
mod folder_browse;
mod footer_follow;
mod local_link;
pub(crate) mod pairing;
mod ports;
mod projects;
pub(crate) mod settings_core;
mod space_themes;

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
        desk.extensions.wake(Arc::clone(&signal));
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
            Command::OwnerAction { values, .. } if values.asks()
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
                    | Command::OpenFile(_)
                    | Command::PreviewFile(_)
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
mod tests;
