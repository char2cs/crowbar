use std::rc::Rc;

use gpui::Entity;

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::ports::file::preferences_store::PreferencesStore;
use crate::shell::shell_view::compose::assembly::space::workspace::Workspace;

pub(crate) struct SidebarWiring<'a> {
    pub(crate) requests: &'a async_channel::Sender<ShellRequest>,
    pub(crate) data: &'a store::Store,
    pub(crate) preferences: &'a dyn PreferencesStore,
    pub(crate) workspace: &'a Entity<Workspace>,
    pub(crate) clock: &'a Rc<dyn layoutview::Clock>,
}
