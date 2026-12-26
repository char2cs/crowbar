use std::rc::Rc;

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::shell_view::panel::settings::tab::settings_webviews::SettingsWebviews;

pub(super) struct SettingsParts<'a> {
    pub(super) requests: &'a async_channel::Sender<ShellRequest>,
    pub(super) backend: Option<store::SettingsAdapter>,
    pub(super) webviews: Rc<SettingsWebviews>,
}
