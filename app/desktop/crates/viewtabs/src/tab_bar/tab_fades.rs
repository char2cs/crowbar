use std::collections::BTreeMap;
use std::time::{Duration, Instant};

use layout::TabId;
use ui::{CubicBezier, Glide, Motion};

pub(crate) fn separator_hidden(
    index: usize,
    (active, hovered): (Option<usize>, Option<usize>),
) -> bool {
    let beside = |tab: Option<usize>| tab.is_some_and(|tab| index == tab || index == tab + 1);
    let touched = beside(active) || beside(hovered);
    index == 0 || touched
}

#[derive(Debug)]
pub(crate) struct TabFades {
    glides: BTreeMap<TabId, Glide>,
    span: Duration,
    curve: CubicBezier,
}

impl TabFades {
    pub(crate) fn new(
        span: Duration,
        curve: CubicBezier,
    ) -> Self {
        Self {
            glides: BTreeMap::new(),
            span,
            curve,
        }
    }

    pub(crate) fn aim(
        &mut self,
        tab: TabId,
        target: f32,
        (now, motion): (Instant, Motion),
    ) {
        let resting = Glide::resting(target, self.span, self.curve);
        let glide = self.glides.entry(tab).or_insert(resting);
        glide.go_to(target, now, motion);
        if motion.is_reduced() {
            glide.snap(target);
        }
    }

    pub(crate) fn enter(
        &mut self,
        tab: TabId,
        at: (Instant, Motion),
    ) {
        let hidden = Glide::resting(0.0, self.span, self.curve);
        self.glides.insert(tab, hidden);
        self.aim(tab, 1.0, at);
    }

    pub(crate) fn value(
        &self,
        tab: TabId,
        rest: f32,
        (now, motion): (Instant, Motion),
    ) -> f32 {
        self.glides
            .get(&tab)
            .map_or(rest, |glide| glide.value(now, motion))
    }

    pub(crate) fn is_running(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.glides
            .values()
            .any(|glide| glide.is_running(now, motion))
    }

    pub(crate) fn retain(
        &mut self,
        tabs: &[TabId],
    ) {
        self.glides.retain(|tab, _| tabs.contains(tab));
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const SPAN: Duration = Duration::from_millis(120);

    fn fades() -> TabFades {
        TabFades::new(SPAN, CubicBezier::LINEAR)
    }

    #[test]
    fn separators_hide_around_the_active_and_hovered_tabs() {
        let at = (Some(2), Some(5));
        let hidden: Vec<usize> = (0..8)
            .filter(|index| separator_hidden(*index, at))
            .collect();
        assert_eq!(hidden, [0, 2, 3, 5, 6]);
    }

    #[test]
    fn an_entering_tab_fades_in_and_does_not_under_reduced_motion() {
        let start = Instant::now();
        let cases = [
            ("full motion", Motion::default(), [0.0, 1.0]),
            ("reduced motion", Motion::reduced(), [1.0, 1.0]),
        ];
        for (name, motion, expected) in cases {
            let mut fades = fades();
            fades.enter(TabId(1), (start, motion));
            let seen = [start, start + SPAN].map(|now| fades.value(TabId(1), 1.0, (now, motion)));
            assert_eq!(seen, expected, "{name}");
        }
    }

    #[test]
    fn a_tab_first_seen_rests_at_its_target_and_a_closed_one_is_forgotten() {
        let at = (Instant::now(), Motion::default());
        let mut fades = fades();
        fades.aim(TabId(1), 1.0, at);
        assert_eq!(fades.value(TabId(1), 0.0, at), 1.0, "at rest");
        assert!(!fades.is_running(at), "nothing moves");
        fades.aim(TabId(1), 0.0, at);
        assert!(fades.is_running(at), "now it fades");
        fades.retain(&[TabId(2)]);
        assert_eq!(fades.value(TabId(1), 0.0, at), 0.0, "forgotten");
    }
}
