use std::rc::Rc;

use ptysession::TerminalSessions;

use crate::panes::surface::editor::document::document_source::SharedSource;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_view::panel::settings::tab::settings_webviews::SettingsWebviews;

pub(crate) struct PaneWiring<'a> {
    pub(crate) state: &'a ShellState,
    pub(crate) data: &'a Rc<store::Store>,
    pub(crate) requests: &'a async_channel::Sender<ShellRequest>,
    pub(crate) drafts: Box<dyn editor::DraftFile>,
    pub(crate) documents: SharedSource,
    pub(crate) terminals: TerminalSessions,
    pub(crate) settings: Option<store::SettingsAdapter>,
    pub(crate) webviews: Rc<SettingsWebviews>,
}
