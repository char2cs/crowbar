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

pub(crate) mod compose;
mod drive;
pub(crate) mod panel;
pub(crate) mod pips;
#[cfg(test)]
pub(crate) mod test_support;

use crate::daemon::daemon_link::DaemonLink;
use crate::panes::surface::content::source::shell_pane_source::ShellPaneSource;
use crate::shell::dialogs::creation::new_thread_modal::NewThreadModal;
use crate::shell::dialogs::modal::modal_runner::ModalRunner;
use crate::shell::dialogs::modal::pane_modal::PaneModal;
use crate::shell::dialogs::prompt::prompts::file::file_prompt;
use crate::shell::dialogs::prompt::prompts::name::name_prompt;
use crate::shell::dialogs::prompt::unsaved::queue::close_queue::CloseQueue;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::ports::Ports;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::compose::assembly::part::watches::Watches;
use crate::shell::shell_view::compose::assembly::wiring::pane_area::PaneArea;
use crate::shell::shell_view::compose::assembly::wiring::tabs::tab_inputs::TabInputs;
use crate::shell::shell_view::drive::events::notice::first_run::first_run_state::FirstRunState;
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_memory::ThemeMemory;
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_popover::ThemePopover;
use crate::shell::window::frame::backdrop::Backdrop;
use crate::shell::window::notice::readout::view::readout_state;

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
    file_prompt: Option<(Seat, Entity<file_prompt::FilePrompt>)>,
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
