use std::rc::Rc;

use crate::panes::surface::content::setting::settings_panes::SettingsPanes;
use crate::shell::shell_view::panel::settings::tab::settings_webviews::SettingsWebviews;

pub(crate) fn idle_settings() -> SettingsPanes {
    let (requests, _queue) = async_channel::unbounded();
    SettingsPanes::new(
        Rc::new(|_, _| None),
        Rc::new(SettingsWebviews::new(requests)),
    )
}
