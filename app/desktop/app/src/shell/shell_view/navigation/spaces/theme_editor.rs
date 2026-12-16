pub(crate) mod hosting;

use gpui::{Entity, Subscription};
use themepicker::ThemePicker;

pub(crate) struct ThemeEditor {
    pub(crate) picker: Entity<ThemePicker>,
    pub(crate) _events: Subscription,
}
