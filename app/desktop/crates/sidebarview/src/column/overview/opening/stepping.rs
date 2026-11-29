use std::time::Instant;

use gpui::{App, Context, Focusable as _, Window};
use ui::Motion;

use crate::column::overview::opening::heading::Heading;
use crate::column::overview::scroll_settle::ScrollSettle;
use crate::column::overview::{Overview, Shares};
use crate::sidebar::Sidebar;

impl Overview {
    pub(in crate::column::overview) fn fade_in(
        &mut self,
        (now, motion): (Instant, Motion),
    ) {
        if motion.is_reduced() {
            return self.fade.snap(1.0);
        }
        self.fade.snap(0.0);
        self.fade.go_to(1.0, now, motion);
    }

    fn release(
        &mut self,
        to: (f32, f32),
        (now, motion): (Instant, Motion),
    ) {
        self.spring.release(to, now, motion);
        if motion.is_reduced() {
            return self.dip.snap(0.0);
        }
        self.dip.go_to(0.0, now, motion);
    }

    fn step(
        &mut self,
        (now, _): (Instant, Motion),
    ) {
        self.spring.step(now);
        if let Some(settle) = self.settle.as_ref() {
            settle.apply(self.spring.value());
        }
    }

    fn is_moving(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        let gliding = self.dip.is_running(now, motion) || self.fade.is_running(now, motion);
        self.spring.is_running() || gliding
    }

    fn give_keyboard_back(
        &mut self,
        window: &mut Window,
        cx: &mut App,
    ) {
        if self.is_open() {
            return;
        }
        let Some(borrowed) = self.borrowed.take() else {
            return;
        };
        let query = self.search.query();
        let typing = query.is_some_and(|query| query.focus_handle(cx).is_focused(window));
        if typing || self.focus.contains_focused(window, cx) {
            window.defer(cx, |window, cx| borrowed.give_back(window, cx));
        }
    }

    fn come_to_rest(&mut self) {
        if self.rests_open() {
            (self.heading, self.settle) = (Heading::Open, None);
        }
    }
}

impl Sidebar {
    pub(crate) fn overview_shares(&self) -> Option<Shares> {
        let overview = self.overview.as_ref()?;
        Some(Shares(overview.spring.value()))
    }

    pub(crate) fn overview_dip(
        &self,
        cx: &App,
    ) -> f32 {
        let at = (self.clock.now(), Motion::of(cx));
        let view = self.overview.as_ref();
        view.map_or(0.0, |view| view.dip.value(at.0, at.1))
    }

    pub(in crate::column::overview) fn overview_fade(
        &self,
        cx: &App,
    ) -> f32 {
        let at = (self.clock.now(), Motion::of(cx));
        let view = self.overview.as_ref();
        view.map_or(1.0, |view| view.fade.value(at.0, at.1))
    }

    pub(crate) fn step_overview(
        &mut self,
        window: &mut Window,
        cx: &mut App,
    ) {
        let at = (self.clock.now(), Motion::of(cx));
        let held = self.pull.is_tracking();
        let Some(overview) = self.overview.as_mut() else {
            return;
        };
        overview.step(at);
        if overview.is_moving(at) {
            window.request_animation_frame();
        }
        if held {
            return;
        }
        overview.come_to_rest();
        overview.give_keyboard_back(window, cx);
        if overview.has_left() && !overview.dip.is_running(at.0, at.1) {
            self.overview = None;
        }
    }

    pub(in crate::column::overview) fn release_overview(
        &mut self,
        to: (f32, f32),
        cx: &mut Context<'_, Self>,
    ) {
        let at = (self.clock.now(), Motion::of(cx));
        if let Some(overview) = self.overview.as_mut() {
            overview.release(to, at);
        }
        cx.notify();
    }

    pub(in crate::column::overview) fn scroll_settle(&mut self) -> Option<ScrollSettle> {
        let project = self.data.active_project()?;
        let handle = self.scrolls.of_space(&project);
        let leaving = self.tail().height();
        let share = self.overview.as_ref().map(Overview::progress)?;
        ScrollSettle::of(handle, leaving, share)
    }
}

#[cfg(test)]
mod tests {
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn a_view_at_rest_neither_dips_nor_fades(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let drawn = |this: &mut Sidebar, cx: &mut gpui::Context<'_, Sidebar>| {
            (this.overview_dip(cx), this.overview_fade(cx))
        };
        assert_eq!(sidebar.update(cx, drawn), (0.0, 1.0), "no view");
        sidebar.update_in(cx, Sidebar::open_overview);
        cx.run_until_parked();
        assert_eq!(sidebar.update(cx, drawn), (0.0, 1.0), "open");
    }
}
