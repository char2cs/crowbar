use layout::TabId;

use crate::gesture::Stance;
use crate::tab_bar::slots::sidebar_state::SidebarState;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct Standing {
    pub(crate) tab: Option<TabId>,
    pub(crate) index: usize,
    pub(crate) tabs: usize,
    pub(crate) sidebar: SidebarState,
    pub(crate) stance: Stance,
}

impl Standing {
    pub(crate) fn eases_into(
        self,
        next: Self,
    ) -> bool {
        let held = Self {
            stance: Stance::Held,
            ..self
        };
        let taken_up = self.stance == Stance::Seated && next == held;
        self != next && !taken_up
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn standing(stance: Stance) -> Standing {
        Standing {
            tab: Some(TabId(1)),
            index: 0,
            tabs: 2,
            sidebar: SidebarState::Open,
            stance,
        }
    }

    #[test]
    fn only_a_hand_taking_the_tab_up_or_no_change_at_all_needs_no_easing() {
        let (seated, held, away) = (Stance::Seated, Stance::Held, Stance::Away);
        let cases = [
            ((seated, seated), false),
            ((seated, held), false),
            ((held, seated), true),
            ((held, away), true),
            ((away, held), true),
        ];
        for ((from, to), eases) in cases {
            let seen = standing(from).eases_into(standing(to));
            assert_eq!(seen, eases, "{from:?} to {to:?}");
        }
    }
}
