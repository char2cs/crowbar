use gpui::{Context, Subscription, Window};
use sidebar::{Command, OverviewStep, ProjectId, SlideDirection, SwipeSample, SwipeStep};

use crate::sidebar::Sidebar;

impl Sidebar {
    pub(super) fn take_sample(
        &mut self,
        sample: SwipeSample,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let starts = matches!(sample, SwipeSample::Began { .. });
        if starts && !self.pull.is_tracking() {
            self.drop_unseen_overview();
        }
        let taken = self.takes_swipes();
        let swiped = taken.then(|| self.feed_swipe(sample, window, cx));
        let pulled = self.feed_overview(sample, window, cx);
        self.watch_fingers(window, cx);
        swiped.is_some_and(|step| step != SwipeStep::Pass) || pulled != OverviewStep::Pass
    }

    pub(super) fn cancel_fingers(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.feed_swipe(SwipeSample::Cancelled, window, cx);
        self.feed_overview(SwipeSample::Cancelled, window, cx);
        self.watch_fingers(window, cx);
    }

    pub(super) fn is_tracking_fingers(&self) -> bool {
        self.swipe.is_tracking() || self.pull.is_tracking()
    }

    fn takes_swipes(&mut self) -> bool {
        let covered = self.overview.is_some() || self.space.is_some();
        let busy = covered || self.drag.lifted.is_some();
        !busy && self.listed().len() > 1
    }

    pub(super) fn feed_swipe(
        &mut self,
        sample: SwipeSample,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> SwipeStep {
        let step = self.swipe.feed(sample);
        match step {
            SwipeStep::Pass | SwipeStep::Swallow => return step,
            SwipeStep::Track {
                direction,
                progress,
            } => {
                self.leave_field(window, cx);
                self.hold_slide((direction, progress));
            },
            SwipeStep::Commit {
                direction,
                progress,
            } => self.commit_swipe((direction, progress), cx),
            SwipeStep::Revert { .. } => self.slide.release(0.0, self.frame_time(cx)),
        }
        cx.notify();
        step
    }

    fn leave_field(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.inline.is_some() {
            window.blur(cx);
        }
    }

    fn neighbour(
        &mut self,
        direction: SlideDirection,
    ) -> Option<(ProjectId, ProjectId)> {
        let from = self.data.active_project()?;
        let spaces = self.listed();
        let at = spaces.iter().position(|(space, _)| space.id == from)?;
        let step = match direction {
            SlideDirection::Forward => 1,
            SlideDirection::Backward => spaces.len() - 1,
        };
        let (to, _) = spaces.get((at + step) % spaces.len())?;
        Some((from, to.id.clone()))
    }

    fn hold_slide(
        &mut self,
        (direction, progress): (SlideDirection, f32),
    ) {
        if let Some(ends) = self.neighbour(direction) {
            self.slide.hold(ends, direction, progress);
        }
    }

    fn commit_swipe(
        &mut self,
        (direction, progress): (SlideDirection, f32),
        cx: &mut Context<'_, Self>,
    ) {
        let Some((from, to)) = self.neighbour(direction) else {
            return;
        };
        let at = self.frame_time(cx);
        self.slide.hold((from, to.clone()), direction, progress);
        self.slide.release(1.0, at);
        self.slide.announce(Some(to.clone()));
        if !self.send_checked(Command::SelectProject(to), cx) {
            self.slide.announce(None);
            self.slide.release(0.0, at);
        }
    }

    // PLATFORM: GPUI reports a gesture macOS cancels as nothing, so the next real input ends it.
    fn watch_fingers(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.is_tracking_fingers() {
            self.swipe_watch = None;
            return;
        }
        if self.swipe_watch.is_none() {
            self.swipe_watch = Some(Self::stranded_watch(window, cx));
        }
    }

    fn stranded_watch(
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> [Subscription; 2] {
        let sidebar = cx.entity();
        let keys = cx.intercept_keystrokes(move |_, window, cx| {
            super::cancel_gestures(&sidebar, window, cx);
        });
        let focus = cx.observe_window_activation(window, Self::settle_if_left);
        [keys, focus]
    }

    fn settle_if_left(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !window.is_window_active() {
            self.cancel_fingers(window, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::time::Instant;

    use sidebar::SlideDirection::Forward;
    use sidebar::SwipeSample;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;

    const SWIPE: SwipeSample = SwipeSample::Moved { dx: -60.0, dy: 0.0 };

    #[gpui::test]
    fn a_swipe_ends_an_inline_rename_before_leaving_the_space(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update_in(cx, |this, window, cx| {
            window.activate_window();
            this.apply(Intent::StartRename("chat".into()), window, cx);
        });
        cx.run_until_parked();
        cx.simulate_input("Fresh");
        cx.run_until_parked();
        let samples = [
            SwipeSample::Began { dx: 0.0, dy: 0.0 },
            SWIPE,
            SwipeSample::Ended,
        ];
        for sample in samples {
            sidebar.update_in(cx, |this, window, cx| this.feed_swipe(sample, window, cx));
            cx.run_until_parked();
        }
        let sent = recorder.sent();
        let renamed = matches!(
            sent.as_slice(),
            [Command::Rename { name, .. }, Command::SelectProject(_)] if name.contains("Fresh")
        );
        assert!(renamed, "{sent:?}");
        assert!(sidebar.read_with(cx, |this, _| this.inline.is_none()));
    }

    #[gpui::test]
    fn a_refused_commit_heads_back(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let now = Instant::now();
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || now));
        recorder.refuse(Command::SelectProject("website".into()), "not now");
        sidebar.update(cx, |this, cx| this.commit_swipe((Forward, 0.3), cx));
        let blend = sidebar.read_with(cx, Sidebar::space_blend);
        assert_eq!(blend.map(|blend| blend.progress), Some(0.3), "from there");
        let active = sidebar.read_with(cx, |this, _| this.data.active_project());
        assert_eq!(active, Some("inv".into()));
    }
}
