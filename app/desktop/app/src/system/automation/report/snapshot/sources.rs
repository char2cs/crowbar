use gpui::Entity;
use sidebarview::Sidebar;
use ui::ToastQueue;

use crate::daemon::backend::ConnectionNotice;
use crate::shell::shell_state::ShellState;
use crate::system::automation::report::snapshot::overlay::cover::Cover;
use crate::system::automation::report::snapshot::overlay::modal::Modal;

pub(crate) struct Sources<'a> {
    pub(crate) state: &'a ShellState,
    pub(crate) connection: &'a ConnectionNotice,
    pub(crate) data: &'a store::Store,
    pub(crate) sidebar: &'a Entity<Sidebar>,
    pub(crate) tabs: &'a Entity<viewtabs::TabBar>,
    pub(crate) cover: Option<Cover>,
    pub(crate) notices: &'a Entity<ToastQueue>,
    pub(crate) modal: Option<Modal>,
    pub(crate) settings: Option<settingsview::Shown>,
}
