use gpui::Entity;
use sidebarview::Sidebar;
use ui::ToastQueue;

use crate::automation::snapshot::overlay::cover::Cover;
use crate::automation::snapshot::overlay::modal::Modal;
use crate::shell::shell_state::ShellState;

pub(crate) struct Sources<'a> {
    pub(crate) state: &'a ShellState,
    pub(crate) data: &'a store::Store,
    pub(crate) sidebar: &'a Entity<Sidebar>,
    pub(crate) cover: Option<Cover>,
    pub(crate) notices: &'a Entity<ToastQueue>,
    pub(crate) modal: Option<Modal>,
    pub(crate) settings: Option<settingsview::Shown>,
}
