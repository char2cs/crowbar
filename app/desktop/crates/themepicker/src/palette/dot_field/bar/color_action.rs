use gradient::SpaceTheme;
use ui::IconName;

use crate::knob::knob_button::ButtonState;

const FULL: usize = 3;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(in super::super) enum ColorAction {
    Add,
    Remove,
    Harmony,
}

impl ColorAction {
    pub(in super::super) const ALL: [Self; 3] = [Self::Add, Self::Remove, Self::Harmony];

    pub(in super::super) fn face(self) -> (&'static str, IconName) {
        let (selector, icon) = match self {
            Self::Add => ("theme-add", IconName::Plus),
            Self::Remove => ("theme-remove", IconName::Minus),
            Self::Harmony => ("theme-harmony", IconName::ShareNetwork),
        };
        (selector, icon)
    }

    pub(in super::super) fn state(
        self,
        colors: usize,
    ) -> ButtonState {
        match (self, colors) {
            (_, 0) | (Self::Add, FULL..) | (Self::Harmony, 1) => ButtonState::Disabled,
            _ => ButtonState::Ready,
        }
    }

    pub(in super::super) fn apply(
        self,
        theme: &mut SpaceTheme,
    ) {
        match self {
            Self::Add => theme.field_mut().add(),
            Self::Remove => theme.field_mut().remove_last(),
            Self::Harmony => theme.field_mut().cycle_harmony(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_colour_count_enables_the_buttons() {
        use ButtonState::{Disabled, Ready};
        const CASES: &[(usize, [ButtonState; 3])] = &[
            (0, [Disabled, Disabled, Disabled]),
            (1, [Ready, Ready, Disabled]),
            (2, [Ready, Ready, Ready]),
            (3, [Disabled, Ready, Ready]),
            (7, [Disabled, Ready, Ready]),
        ];
        for &(colors, states) in CASES {
            let found = ColorAction::ALL.map(|action| action.state(colors));
            assert_eq!(found, states, "{colors} colours");
        }
    }
}
