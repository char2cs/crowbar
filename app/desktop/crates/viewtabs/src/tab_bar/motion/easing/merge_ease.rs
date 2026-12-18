use std::time::Instant;

use ui::{CubicBezier, Glide, Motion, timing};

use crate::tab_bar::slots::standing::Standing;

type Merge = (f32, f32);

#[derive(Debug, Clone, Copy)]
pub(crate) struct MergeEase {
    standing: Standing,
    seen: Merge,
    gap: Merge,
    fade: Glide,
}

impl MergeEase {
    pub(crate) fn resting(
        standing: Standing,
        seen: Merge,
    ) -> Self {
        Self {
            standing,
            seen,
            gap: (0.0, 0.0),
            fade: Glide::resting(0.0, timing::DEFAULT, CubicBezier::EASE_OUT),
        }
    }

    pub(crate) fn follow(
        &mut self,
        (standing, target): (Standing, Merge),
        at: (Instant, Motion),
    ) {
        if self.standing.eases_into(standing) {
            let (left, right) = self.shown(self.seen, at);
            self.ease((left - target.0, right - target.1), at);
        }
        self.standing = standing;
        self.seen = target;
    }

    pub(crate) fn shown(
        &self,
        (left, right): Merge,
        (now, motion): (Instant, Motion),
    ) -> Merge {
        let rest = self.fade.value(now, motion);
        (left + self.gap.0 * rest, right + self.gap.1 * rest)
    }

    pub(crate) fn is_running(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.fade.is_running(now, motion)
    }

    fn ease(
        &mut self,
        gap: Merge,
        (now, motion): (Instant, Motion),
    ) {
        self.gap = gap;
        self.fade.snap(1.0);
        if motion.is_reduced() || gap.0.abs().max(gap.1.abs()) < f32::EPSILON {
            self.fade.snap(0.0);
            return;
        }
        self.fade.go_to(0.0, now, motion);
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use layout::TabId;

    use super::*;
    use crate::gesture::Stance;
    use crate::tab_bar::slots::sidebar_state::SidebarState;

    fn standing(tab: u64) -> Standing {
        Standing {
            tab: Some(TabId(tab)),
            index: 0,
            tabs: 2,
            sidebar: SidebarState::Open,
            stance: Stance::Seated,
        }
    }

    #[test]
    fn a_new_standing_eases_over_and_jumps_there_under_reduced_motion() {
        let start = Instant::now();
        let soon = start + Duration::from_millis(40);
        let cases = [(Motion::default(), false), (Motion::reduced(), true)];
        for (motion, there) in cases {
            let mut ease = MergeEase::resting(standing(1), (0.0, 0.0));
            ease.follow((standing(2), (1.0, 0.0)), (start, motion));
            assert_eq!(ease.is_running((soon, motion)), !there, "{motion:?}");
            let (left, right) = ease.shown((1.0, 0.0), (soon, motion));
            assert_eq!(((left - 1.0).abs() < 0.001, right), (there, 0.0), "{left}");
        }
    }

    #[test]
    fn a_new_standing_that_changes_nothing_asks_for_no_frames() {
        let at = (Instant::now(), Motion::default());
        let mut ease = MergeEase::resting(standing(1), (0.0, 0.0));
        ease.follow((standing(2), (0.0, 0.0)), at);
        assert!(!ease.is_running(at), "nothing moves");
    }
}
