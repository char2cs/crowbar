use std::time::Instant;

use sidebar::{DockSide, OverviewStance};
use ui::Motion;

use crate::column::overview::space::opening::Opener;
use crate::column::overview::space::opening::heading::Heading;
use crate::column::overview::{OPEN, Overview, Shares};

const SEEN_APART: f32 = 1.0;

impl Overview {
    pub(in crate::column::overview) fn stance(
        &self,
        side: DockSide,
    ) -> Option<OverviewStance> {
        let progress = self.progress();
        let apart = Shares(progress).shift() - Shares(self.spring.target()).shift();
        let moving = self.spring.is_running() && apart.abs() >= SEEN_APART;
        match (moving, self.is_open()) {
            (true, true) => Some(OverviewStance::Opening { side, progress }),
            (true, false) => Some(OverviewStance::Closing { side, progress }),
            (false, true) => Some(OverviewStance::Open(side)),
            (false, false) => None,
        }
    }

    pub(in crate::column::overview) fn rests_open(&self) -> bool {
        !self.spring.is_running() && self.progress() >= OPEN
    }

    pub(crate) fn exit_shares(&self) -> Option<Shares> {
        let Heading::Leaving(from) = self.heading else {
            return None;
        };
        let left = self.progress() / from.max(f32::EPSILON);
        Some(Shares(left.min(OPEN)))
    }

    pub(crate) fn find_drop(&self) -> f32 {
        match self.opener {
            Opener::Field => Shares(self.progress()).find_drop(),
            Opener::Rail => 0.0,
        }
    }

    pub(in crate::column::overview) fn hold(
        &mut self,
        (progress, dip): (f32, f32),
        (now, motion): (Instant, Motion),
    ) {
        self.spring.hold(progress);
        let drawn = match self.heading {
            Heading::Pulling => dip,
            Heading::Open | Heading::Leaving(_) => self.dip.value(now, motion),
        };
        self.dip.snap(drawn);
    }

    pub(in crate::column::overview) fn take_by_hand(&mut self) {
        if self.rests_open() {
            self.opener = Opener::Rail;
        }
    }

    pub(in crate::column::overview) fn arrive(&mut self) {
        if self.heading == Heading::Pulling {
            self.heading = Heading::Open;
        }
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{DockSide, OverviewStance};
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn a_resting_view_is_open_and_a_springing_one_on_its_way(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let side = DockSide::Left;
        let stance = move |this: &Sidebar| this.overview.as_ref()?.stance(side);
        sidebar.update_in(cx, Sidebar::open_overview);
        let found = sidebar.read_with(cx, |this, _| stance(this));
        let on_its_way = OverviewStance::Opening {
            side,
            progress: 0.0,
        };
        assert_eq!(found, Some(on_its_way));
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        sidebar.update(cx, Sidebar::close_overview);
        sidebar.update_in(cx, Sidebar::open_overview);
        let found = sidebar.read_with(cx, |this, _| stance(this));
        assert_eq!(found, Some(OverviewStance::Open(side)));
    }
}
