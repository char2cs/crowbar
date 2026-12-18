use std::rc::Rc;

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::shell_view::panel::settings::tab::settings_webviews::SettingsWebviews;

pub(crate) struct SettingsParts<'a> {
    pub(crate) requests: &'a async_channel::Sender<ShellRequest>,
    pub(crate) backend: Option<store::SettingsAdapter>,
    pub(crate) webviews: Rc<SettingsWebviews>,
}
