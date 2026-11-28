use ui::Surface;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum ShellLook {
    Idle,
    Active,
    Lifted,
    MergeTarget,
}

impl ShellLook {
    pub(crate) fn surface(self) -> Surface {
        match self {
            Self::Active => Surface::Window,
            Self::Idle | Self::Lifted | Self::MergeTarget => Surface::Chrome,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_active_tab_stands_on_the_pane() {
        let cases = [
            (ShellLook::Idle, Surface::Chrome),
            (ShellLook::Active, Surface::Window),
            (ShellLook::Lifted, Surface::Chrome),
            (ShellLook::MergeTarget, Surface::Chrome),
        ];
        for (look, surface) in cases {
            assert_eq!(look.surface(), surface, "{look:?}");
        }
    }
}
