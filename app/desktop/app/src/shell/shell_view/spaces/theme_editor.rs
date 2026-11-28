mod hosting;

use std::rc::Rc;

use gpui::{Entity, Subscription, Task};
use themepicker::{ColorEntry, ThemePicker};

use crate::shell::ports::color_chooser::ColorChooser;

pub(crate) struct ThemeEditor {
    picker: Entity<ThemePicker>,
    colors: Rc<dyn ColorChooser>,
    _events: Subscription,
    _answers: Task<()>,
}

impl ThemeEditor {
    pub(crate) fn picker(&self) -> &Entity<ThemePicker> {
        &self.picker
    }
}

impl Drop for ThemeEditor {
    fn drop(&mut self) {
        self.colors.dismiss();
    }
}

fn color_entry() -> ColorEntry {
    // PLATFORM: macos alone offers a colour chooser the shell can host.
    if cfg!(target_os = "macos") {
        return ColorEntry::Chooser;
    }
    ColorEntry::HexField
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn macos_asks_its_chooser_and_other_platforms_take_a_hex_value() {
        let wanted = match std::env::consts::OS {
            "macos" => ColorEntry::Chooser,
            _ => ColorEntry::HexField,
        };
        assert_eq!(color_entry(), wanted);
    }
}
