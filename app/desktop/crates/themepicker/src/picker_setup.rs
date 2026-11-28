use gradient::Backing;
use ui::ThemeMode;

/// What the editor needs to know about the window it edits.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct PickerSetup {
    backing: Backing,
    pub(crate) mode: ThemeMode,
}

impl PickerSetup {
    /// A window of this backing whose app-wide scheme is `mode`.
    pub const fn new(
        backing: Backing,
        mode: ThemeMode,
    ) -> Self {
        Self { backing, mode }
    }

    /// Whether the window is see-through.
    pub fn backing(self) -> Backing {
        self.backing
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_the_backing_and_the_mode() {
        let setup = PickerSetup::new(Backing::Opaque, ThemeMode::Dark);
        let kept = (setup.backing(), setup.mode);
        assert_eq!(kept, (Backing::Opaque, ThemeMode::Dark), "{setup:?}");
    }
}
