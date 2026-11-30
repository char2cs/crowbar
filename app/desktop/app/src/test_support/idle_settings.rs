use std::rc::Rc;

use crate::panes::content::settings_panes::SettingsPanes;

pub(crate) fn idle_settings() -> SettingsPanes {
    SettingsPanes::new(Rc::new(|_, _| None))
}
