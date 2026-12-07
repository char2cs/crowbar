use gpui::Entity;
use sidebarview::Sidebar;

use crate::automation::snapshot::cover::Cover;
use crate::shell::shell_state::ShellState;

pub(crate) struct Sources<'a> {
    pub(crate) state: &'a ShellState,
    pub(crate) data: &'a store::Store,
    pub(crate) sidebar: &'a Entity<Sidebar>,
    pub(crate) cover: Option<Cover>,
    pub(crate) modal: Option<&'static str>,
}
