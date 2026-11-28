use gradient::Backing;

use crate::custom_colors::ColorEntry;

/// What the editor needs to know about the window it edits.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct PickerSetup {
    pub(crate) backing: Backing,
    pub(crate) entry: ColorEntry,
}

impl PickerSetup {
    /// A window of this backing, taking custom colours by `entry`.
    pub const fn new(
        backing: Backing,
        entry: ColorEntry,
    ) -> Self {
        Self { backing, entry }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_the_backing_and_the_entry() {
        let setup = PickerSetup::new(Backing::Opaque, ColorEntry::HexField);
        let kept = (setup.backing, setup.entry);
        let given = (Backing::Opaque, ColorEntry::HexField);
        assert_eq!(kept, given, "{setup:?}");
    }
}
