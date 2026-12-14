use std::rc::Rc;

use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::shell_view::settings::settings_webviews::SettingsWebviews;

pub(super) struct SettingsParts<'a> {
    pub(super) requests: &'a async_channel::Sender<ShellRequest>,
    pub(super) backend: Option<store::SettingsAdapter>,
    pub(super) webviews: Rc<SettingsWebviews>,
}
