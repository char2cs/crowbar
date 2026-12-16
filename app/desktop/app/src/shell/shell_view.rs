use std::path::PathBuf;
use std::rc::Rc;
use std::sync::Arc;
use std::sync::atomic::AtomicBool;

use gpui::{Entity, FocusHandle, Subscription};
use keymap::Keymap;
use layoutview::LayoutView;
use sidebarview::Sidebar;
use store::SettingsAdapter;
use ui::ToastQueue;
use viewtabs::TabBar;

pub(crate) mod assembly;
#[cfg(feature = "automation")]
mod automation;
mod commands;
mod events;
mod hosts;
mod lifecycle;
mod navigation;
mod overlays;
mod render;
pub(crate) mod settings;
mod sync;
#[cfg(test)]
pub(crate) mod test_support;

use crate::daemon::daemon_link::DaemonLink;
use crate::panes::content::shell_pane_source::ShellPaneSource;
use crate::shell::dialogs::modal_runner::ModalRunner;
use crate::shell::dialogs::new_thread_modal::NewThreadModal;
use crate::shell::dialogs::pane_modal::PaneModal;
use crate::shell::dialogs::prompts::file_prompt;
use crate::shell::dialogs::prompts::name_prompt;
use crate::shell::dialogs::unsaved::close_queue::CloseQueue;
use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::ports::Ports;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_view::assembly::pane_area::PaneArea;
use crate::shell::shell_view::assembly::tabs::tab_inputs::TabInputs;
use crate::shell::shell_view::assembly::watches::Watches;
use crate::shell::shell_view::events::first_run::first_run_state::FirstRunState;
use crate::shell::shell_view::navigation::spaces::theme_memory::ThemeMemory;
use crate::shell::shell_view::navigation::spaces::theme_popover::ThemePopover;
use crate::shell::window::backdrop::Backdrop;
use crate::shell::window::readout::readout_state;

pub(crate) struct ShellView {
    state: ShellState,
    link: Rc<DaemonLink>,
    preferences_path: PathBuf,
    sidebar: Entity<Sidebar>,
    tabs: Entity<TabBar>,
    tab_inputs: Option<TabInputs>,
    layout: Entity<LayoutView>,
    backdrop: Entity<Backdrop>,
    startup: Entity<startup::View>,
    remote_folders: Option<Entity<folderpicker::View>>,
    folder_import: Option<Entity<folderimport::View>>,
    file_prompt: Option<Entity<file_prompt::FilePrompt>>,
    name_prompt: Option<(protocol::PaneId, Entity<name_prompt::NamePrompt>)>,
    new_thread: Option<(Entity<NewThreadModal>, Subscription)>,
    pane_modal: Option<(Entity<PaneModal>, Subscription)>,
    modal_runner: ModalRunner,
    pairing: Option<Entity<pairing::View>>,
    device_offer: Option<Entity<pairing::OfferView>>,
    first_run: FirstRunState,
    closes: CloseQueue,
    theme_popover: Option<ThemePopover>,
    theme_memory: ThemeMemory,
    source: Rc<ShellPaneSource>,
    focus: FocusHandle,
    keymap: Keymap,
    watches: Watches,
    requests: async_channel::Sender<ShellRequest>,
    data: Rc<store::Store>,
    data_queued: Arc<AtomicBool>,
    settings_backend: Option<SettingsAdapter>,
    pane_area: PaneArea,
    ports: Ports,
    readout: readout_state::ReadoutState,
    notices: Entity<ToastQueue>,
    backend: crate::daemon::backend::BackendWatch,
    subscriptions: Vec<Subscription>,
}
