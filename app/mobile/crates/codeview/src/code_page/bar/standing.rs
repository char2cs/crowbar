use std::time::{Duration, Instant};

use ui::{CubicBezier, Glide, Motion, Pose};

use crate::workspace::tab::bar_tab::BarTab;

const GROWING: Duration = Duration::from_millis(300);
const SHRINKING: Duration = Duration::from_millis(240);
const WHOLE: f32 = 1.0;
const GONE: f32 = 0.0;

#[derive(Debug, Clone)]
pub(crate) struct Standing {
    pub(crate) tab: BarTab,
    pub(crate) pose: Pose,
    share: Glide,
}

impl Standing {
    pub(crate) fn whole((tab, pose): (BarTab, Pose)) -> Self {
        let share = Glide::resting(WHOLE, GROWING, CubicBezier::DEFAULT);
        Self { tab, pose, share }
    }

    pub(crate) fn opening(
        tab: (BarTab, Pose),
        now: Instant,
    ) -> Self {
        let mut standing = Self::whole(tab);
        standing.share.snap(GONE);
        standing.turn(WHOLE, GROWING, now);
        standing
    }

    pub(crate) fn staying(
        self,
        (tab, pose): (BarTab, Pose),
        now: Instant,
    ) -> Self {
        let mut standing = Self { tab, pose, ..self };
        standing.turn(WHOLE, GROWING, now);
        standing
    }

    pub(crate) fn leaving(
        mut self,
        now: Instant,
    ) -> Self {
        self.turn(GONE, SHRINKING, now);
        self
    }

    fn turn(
        &mut self,
        share: f32,
        span: Duration,
        now: Instant,
    ) {
        if (self.share.target() - share).abs() < f32::EPSILON {
            return;
        }
        let from = self.share(now);
        self.share = Glide::resting(from, span, CubicBezier::DEFAULT);
        self.share.go_to(share, now, Motion::default());
    }

    pub(crate) fn share(
        &self,
        now: Instant,
    ) -> f32 {
        self.share.value(now, Motion::default())
    }

    pub(crate) fn is_changing(
        &self,
        now: Instant,
    ) -> bool {
        self.share.is_running(now, Motion::default())
    }

    pub(crate) fn is_leaving(&self) -> bool {
        self.share.target() <= GONE
    }
}

#[cfg(test)]
mod tests {
    use ideshell::TabLook;

    use super::*;
    use crate::workspace::tab::shown::Shown;

    #[test]
    fn a_tab_grows_in_and_shrinks_away_from_where_it_is() {
        let look = TabLook::plain("a.rs");
        let what = Shown::NewTab;
        let start = Instant::now();
        let after = |millis| start + Duration::from_millis(millis);
        let tab = Standing::opening((BarTab { what, look }, Pose::On), start);
        let half = tab.share(after(150));
        assert!(tab.share(start) <= GONE && half > GONE && half < WHOLE);
        assert!(tab.share(after(300)) >= WHOLE && !tab.is_changing(after(300)));
        let gone = tab.leaving(after(150));
        assert!((gone.share(after(150)) - half).abs() < f32::EPSILON);
        assert!(gone.is_leaving() && gone.is_changing(after(389)));
        assert!(gone.share(after(390)) <= GONE);
    }
}
