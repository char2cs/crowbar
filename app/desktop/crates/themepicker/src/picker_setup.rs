use gradient::Backing;
use ui::ThemeMode;

use crate::custom_colors::ColorEntry;

/// What the editor needs to know about the window it edits.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct PickerSetup {
    pub(crate) backing: Backing,
    pub(crate) mode: ThemeMode,
    pub(crate) entry: ColorEntry,
}

impl PickerSetup {
    /// A window of this backing whose app-wide scheme is `mode`, taking custom colours by `entry`.
    pub const fn new(
        backing: Backing,
        mode: ThemeMode,
        entry: ColorEntry,
    ) -> Self {
        Self {
            backing,
            mode,
            entry,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_the_backing_the_mode_and_the_entry() {
        let setup = PickerSetup::new(Backing::Opaque, ThemeMode::Dark, ColorEntry::HexField);
        let kept = (setup.backing, setup.mode, setup.entry);
        let given = (Backing::Opaque, ThemeMode::Dark, ColorEntry::HexField);
        assert_eq!(kept, given, "{setup:?}");
    }
}
