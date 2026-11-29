use gpui::{App, Context, Pixels, Window};
use sidebar::{DockSide, Mode, OverviewStance, OverviewStep, SwipeSample};
use ui::Motion;

use crate::column::overview::opening::Opener;
use crate::column::overview::opening::heading::Heading;
use crate::column::overview::{OPEN, Overview};
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn feed_overview(
        &mut self,
        sample: SwipeSample,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> OverviewStep {
        let stance = self.overview_stance();
        let step = self.pull.feed(sample, stance, self.clock.now());
        self.draw_step(step, window, cx);
        step
    }

    pub(crate) fn drop_unseen_overview(&mut self) {
        let side = self.panel.side();
        let seen = |view: &Overview| view.stance(side).is_some();
        self.overview = self.overview.take().filter(seen);
    }

    fn overview_stance(&mut self) -> OverviewStance {
        let side = self.panel.side();
        let shown = self.overview.as_ref().and_then(|view| view.stance(side));
        shown.unwrap_or_else(|| self.closed_stance(side))
    }

    fn closed_stance(
        &mut self,
        side: DockSide,
    ) -> OverviewStance {
        let chats = self.mode.shown(self.data.focus()) == Mode::Chats;
        let busy = self.space.is_some() || self.drag.lifted.is_some();
        let pullable = chats && !busy && self.is_tree_at_top();
        if pullable {
            return OverviewStance::AtTop(side);
        }
        OverviewStance::Scrolled
    }

    fn is_tree_at_top(&mut self) -> bool {
        let Some(project) = self.data.active_project() else {
            return true;
        };
        self.scrolls.of_space(&project).offset().y >= Pixels::ZERO
    }

    fn draw_step(
        &mut self,
        step: OverviewStep,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match step {
            OverviewStep::Pull { progress, dip } => self.pull_to((progress, dip), window, cx),
            OverviewStep::Shut { progress } => self.shut_to(progress, cx),
            OverviewStep::Show { velocity } => self.show_from(velocity, window, cx),
            OverviewStep::Hide { velocity } => self.leave_overview(velocity, cx),
            _ => return,
        }
        cx.notify();
    }

    fn pull_to(
        &mut self,
        (progress, dip): (f32, f32),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.overview.is_none() {
            self.raise_overview((Opener::Field, Heading::Pulling), window, cx);
        }
        self.hold_overview((progress, dip), cx);
    }

    fn shut_to(
        &mut self,
        progress: f32,
        cx: &App,
    ) {
        if let Some(overview) = self.overview.as_mut() {
            overview.take_by_hand();
        }
        self.start_leaving();
        self.hold_overview((progress, 0.0), cx);
    }

    fn hold_overview(
        &mut self,
        drawn: (f32, f32),
        cx: &App,
    ) {
        let at = (self.clock.now(), Motion::of(cx));
        if let Some(overview) = self.overview.as_mut() {
            overview.hold(drawn, at);
        }
    }

    fn show_from(
        &mut self,
        velocity: f32,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(overview) = self.overview.as_mut() {
            overview.arrive();
        }
        self.claim_keyboard(window, cx);
        self.release_overview((OPEN, velocity), cx);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{Entity, ScrollDelta, ScrollEvent, TouchPhase, VisualTestContext, size};
    use sidebar::DockSide;
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{Recorder, open};

    const FRAME: Duration = Duration::from_millis(16);
    const FRAMES: usize = 90;
    const WINDOW: (f32, f32) = (1200.0, 700.0);

    struct Fingers<'a> {
        recorder: Rc<Recorder>,
        sidebar: Entity<Sidebar>,
        time: Rc<Cell<Instant>>,
        at: (f32, f32),
        cx: &'a mut VisualTestContext,
    }

    impl<'a> Fingers<'a> {
        fn on(
            cx: &'a mut TestAppContext,
            data: DemoShell,
        ) -> Self {
            let (recorder, sidebar, cx) = open(cx, data);
            cx.simulate_resize(size(px(WINDOW.0), px(WINDOW.1)));
            let time = Rc::new(Cell::new(Instant::now()));
            let read = Rc::clone(&time);
            sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
            sidebar.update_in(cx, |_, window, _| window.activate_window());
            cx.run_until_parked();
            Self {
                recorder,
                sidebar,
                time,
                at: (200.0, 300.0),
                cx,
            }
        }

        fn scroll(
            &mut self,
            touch_phase: TouchPhase,
            (dx, dy): (f32, f32),
        ) {
            self.time.set(self.time.get() + FRAME);
            self.cx.simulate_event(ScrollEvent {
                position: point(px(self.at.0), px(self.at.1)),
                delta: ScrollDelta::Pixels(point(px(dx), px(dy))),
                touch_phase,
                ..ScrollEvent::default()
            });
            self.cx.run_until_parked();
        }

        fn land(&mut self) {
            self.scroll(TouchPhase::Started, (0.0, 0.0));
        }

        fn drag(
            &mut self,
            dx: f32,
            dy: f32,
        ) {
            self.scroll(TouchPhase::Moved, (dx, dy));
        }

        fn lift(&mut self) {
            self.scroll(TouchPhase::Ended, (0.0, 0.0));
        }

        fn rest_then_lift(&mut self) {
            self.time.set(self.time.get() + FRAME * 20);
            self.lift();
        }

        fn frames(
            &mut self,
            count: usize,
        ) {
            (0..count).for_each(|_| self.frame());
        }

        fn frame(&mut self) {
            self.time.set(self.time.get() + FRAME);
            self.sidebar.update(self.cx, |_, cx| cx.notify());
            self.cx.run_until_parked();
        }

        fn left(
            &mut self,
            selector: &'static str,
        ) -> f32 {
            let bounds = self.cx.debug_bounds(selector).expect(selector);
            f32::from(bounds.left())
        }

        fn top(
            &mut self,
            selector: &'static str,
        ) -> f32 {
            let bounds = self.cx.debug_bounds(selector).expect(selector);
            f32::from(bounds.top())
        }

        fn shift(&mut self) -> f32 {
            self.left("sidebar-header")
        }

        fn view(&mut self) -> (bool, bool) {
            self.sidebar.read_with(self.cx, view_of)
        }

        fn open_at_once(&mut self) {
            self.cx.update(|_, cx| cx.set_global(Motion::reduced()));
            self.sidebar.update_in(self.cx, Sidebar::open_overview);
            self.cx.run_until_parked();
        }

        fn tree_offset(&mut self) -> f32 {
            self.sidebar.update(self.cx, offset_of)
        }
    }

    fn view_of(
        sidebar: &Sidebar,
        _: &gpui::App,
    ) -> (bool, bool) {
        (sidebar.overview.is_some(), sidebar.is_overview_open())
    }

    fn offset_of(
        sidebar: &mut Sidebar,
        _: &mut gpui::Context<'_, Sidebar>,
    ) -> f32 {
        let project = sidebar.data.active_project().expect("a space");
        -f32::from(sidebar.scrolls.of_space(&project).offset().y)
    }

    #[gpui::test]
    fn a_pull_at_the_top_opens_following_the_fingers(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 50.0);
        assert_eq!(fingers.shift(), 22.0, "a fifth of the way");
        fingers.drag(0.0, 75.0);
        assert_eq!(fingers.shift(), 55.0, "half way, on that event");
        assert_eq!(fingers.tree_offset(), 0.0, "the tree did not scroll");
        fingers.rest_then_lift();
        assert_eq!(fingers.shift(), 55.0, "springs on from the drawn place");
        fingers.frames(FRAMES);
        assert_eq!(fingers.shift(), 110.0);
        assert_eq!(fingers.view(), (true, true));
    }

    #[gpui::test]
    fn a_committed_pull_takes_the_keyboard(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 125.0);
        fingers.lift();
        fingers.frames(FRAMES);
        fingers.cx.simulate_keystrokes("escape");
        fingers.frames(FRAMES);
        assert_eq!(fingers.view(), (false, false));
    }

    #[gpui::test]
    fn a_short_pull_springs_back_and_drops_the_view(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        let keyboard = fingers.cx.update(|window, cx| window.focused(cx));
        fingers.land();
        fingers.drag(0.0, 30.0);
        let held = fingers.cx.update(|window, cx| window.focused(cx));
        assert_eq!(held, keyboard, "a pull takes it only when it commits");
        fingers.rest_then_lift();
        assert!(fingers.view().0, "still on its way out");
        fingers.frames(FRAMES);
        assert_eq!(fingers.view(), (false, false));
        assert_eq!(fingers.shift(), 0.0);
        fingers.drag(0.0, 90.0);
        assert_eq!(fingers.view(), (false, false), "momentum starts nothing");
    }

    #[gpui::test]
    fn a_pull_taken_back_to_nothing_keeps_its_view_under_the_fingers(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 50.0);
        fingers.drag(0.0, -50.0);
        fingers.frames(2);
        assert_eq!((fingers.view().0, fingers.shift()), (true, 0.0));
        fingers.drag(0.0, 50.0);
        assert_eq!(fingers.shift(), 22.0);
    }

    #[gpui::test]
    fn a_pull_in_a_scrolled_tree_scrolls(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.cx.simulate_resize(size(px(WINDOW.0), px(320.0)));
        fingers.at = (100.0, 200.0);
        fingers.land();
        fingers.drag(0.0, -80.0);
        fingers.lift();
        let before = fingers.tree_offset();
        assert!(before > 0.0, "scrolled");
        fingers.land();
        fingers.drag(0.0, 40.0);
        assert!(fingers.tree_offset() < before);
        assert_eq!(fingers.view(), (false, false));
    }

    #[gpui::test]
    fn a_pull_works_with_a_single_space(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::alone());
        fingers.land();
        fingers.drag(0.0, 125.0);
        assert_eq!(fingers.shift(), 55.0);
    }

    #[gpui::test]
    fn a_swipe_toward_the_edge_closes_from_the_column_or_the_rail(cx: &mut TestAppContext) {
        let cases = [
            (DockSide::Left, 250.0, -1.0),
            (DockSide::Left, 40.0, -1.0),
            (DockSide::Right, WINDOW.0 - 250.0, 1.0),
            (DockSide::Right, WINDOW.0 - 40.0, 1.0),
        ];
        for (side, x, outward) in cases {
            let mut fingers = Fingers::on(&mut *cx, DemoShell::rich());
            fingers
                .sidebar
                .update(fingers.cx, |this, cx| this.dock_to(side, cx));
            let home = fingers.left("sidebar-header");
            fingers.open_at_once();
            fingers.at = (x, 300.0);
            fingers.land();
            fingers.drag(125.0 * outward, 0.0);
            let moved = (fingers.left("sidebar-header") - home).abs();
            assert_eq!(moved, 55.0, "{side:?} at {x}");
            fingers.lift();
            assert_eq!(fingers.view(), (false, false), "{side:?} at {x}");
        }
    }

    #[gpui::test]
    fn a_swipe_short_of_closing_springs_open_again(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.open_at_once();
        fingers.land();
        fingers.drag(-30.0, 0.0);
        fingers.rest_then_lift();
        assert_eq!((fingers.view(), fingers.shift()), ((true, true), 110.0));
        fingers.land();
        fingers.drag(30.0, 0.0);
        assert_eq!(fingers.shift(), 110.0, "inward does nothing");
    }

    #[gpui::test]
    fn fingers_catch_a_closing_view_where_it_is(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers
            .sidebar
            .update_in(fingers.cx, Sidebar::open_overview);
        fingers.frames(FRAMES);
        fingers.sidebar.update(fingers.cx, Sidebar::close_overview);
        fingers.frames(5);
        let drawn = fingers.shift();
        assert!(drawn > 5.0 && drawn < 105.0, "on its way: {drawn}");
        fingers.land();
        assert_eq!(fingers.shift(), drawn, "no jump");
        fingers.frames(10);
        assert_eq!(fingers.shift(), drawn, "held");
        fingers.drag(25.0, 0.0);
        assert!((fingers.shift() - drawn - 11.0).abs() <= 1.0, "a tenth on");
    }

    #[gpui::test]
    fn fingers_catching_an_opening_pull_hold_its_dip(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 125.0);
        fingers.lift();
        fingers.frames(3);
        fingers.land();
        let drawn = fingers.top("overview-head");
        fingers.frames(10);
        assert_eq!(fingers.top("overview-head"), drawn);
        fingers.lift();
        fingers.frames(FRAMES);
        assert!(fingers.top("overview-head") < drawn, "returns on release");
    }

    #[gpui::test]
    fn a_reverted_pull_taken_back_open_gets_the_keyboard(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 30.0);
        fingers.rest_then_lift();
        fingers.frames(2);
        fingers.land();
        fingers.drag(0.0, 125.0);
        fingers.lift();
        fingers.frames(FRAMES);
        assert_eq!(fingers.view(), (true, true));
        fingers.cx.simulate_keystrokes("escape");
        fingers.frames(FRAMES);
        assert_eq!(fingers.view(), (false, false));
    }

    #[gpui::test]
    fn a_pull_on_a_view_that_has_all_but_left_starts_a_new_one(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 30.0);
        let fresh = fingers.top("overview-head");
        fingers.rest_then_lift();
        for _ in 0..FRAMES {
            let gone = fingers.shift() < 1.0;
            fingers.frames(usize::from(!gone));
        }
        assert!(fingers.view().0, "still settling");
        fingers.land();
        fingers.drag(0.0, 30.0);
        assert_eq!(fingers.top("overview-head"), fresh, "dips like the first");
    }

    #[gpui::test]
    fn a_sideways_swipe_on_a_view_that_has_all_but_left_switches_spaces(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 30.0);
        fingers.rest_then_lift();
        for _ in 0..FRAMES {
            let gone = fingers.shift() < 1.0;
            fingers.frames(usize::from(!gone));
        }
        assert!(fingers.view().0, "still settling");
        fingers.land();
        fingers.drag(-60.0, 0.0);
        let blend = fingers.sidebar.read_with(fingers.cx, Sidebar::space_blend);
        assert_eq!(blend.map(|blend| blend.progress), Some(0.3));
        assert!(!fingers.view().0);
    }

    #[gpui::test]
    fn only_a_leaving_view_drops_the_other_spaces_and_only_a_pull_dips(cx: &mut TestAppContext) {
        let mut pulled = Fingers::on(&mut *cx, DemoShell::rich());
        pulled.land();
        pulled.drag(0.0, 125.0);
        let pull = (pulled.top("overview-head"), pulled.top("space-row-website"));
        let mut shut = Fingers::on(cx, DemoShell::rich());
        shut.open_at_once();
        shut.land();
        shut.drag(-125.0, 0.0);
        let leave = (shut.top("overview-head"), shut.top("space-row-website"));
        let dip = 26.0 * (1.0 - (-125.0_f32 / 90.0).exp());
        assert!((pull.0 - leave.0 - dip).abs() <= 1.0, "{pull:?} {leave:?}");
        let fallen = leave.1 - leave.0 - (pull.1 - pull.0);
        assert!((fallen - 11.0).abs() <= 1.0, "half of 22: {fallen}");
    }

    #[gpui::test]
    fn leaving_part_way_starts_from_what_is_drawn(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.land();
        fingers.drag(0.0, 30.0);
        let held = fingers.top("space-row-website");
        fingers.rest_then_lift();
        assert_eq!(
            fingers.top("space-row-website"),
            held,
            "no jump on the lift"
        );
    }

    #[gpui::test]
    fn a_flick_shut_keeps_the_view_until_the_dip_is_back(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        let home = fingers.top("foot-slot-inv");
        fingers.land();
        fingers.drag(0.0, 90.0);
        fingers.time.set(fingers.time.get() + FRAME * 20);
        fingers.drag(0.0, -30.0);
        fingers.drag(0.0, -30.0);
        fingers.lift();
        let seen: Vec<(bool, f32)> = (0..FRAMES)
            .map(|_| {
                let drawn = (fingers.view().0, fingers.top("foot-slot-inv"));
                fingers.frame();
                drawn
            })
            .collect();
        let kept = seen.iter().rev().find(|(kept, _)| *kept);
        let last = kept.expect("drawn with the view").1;
        assert_eq!(fingers.view(), (false, false));
        assert!((last - home).abs() < 2.0, "{last} dropped to {home}");
    }

    #[gpui::test]
    fn only_a_view_not_opened_from_the_footer_lowers_its_search_field(cx: &mut TestAppContext) {
        let mut pulled = Fingers::on(&mut *cx, DemoShell::rich());
        pulled.land();
        pulled.drag(0.0, 187.5);
        let lowered = pulled.top("space-search");
        pulled.drag(0.0, 62.5);
        let rest = pulled.top("space-search");
        assert!((rest - lowered - 3.5).abs() <= 1.0, "{lowered} {rest}");
        let mut footed = Fingers::on(cx, DemoShell::rich());
        let hosts = footed.cx.debug_bounds("sidebar-hosts").expect("shown");
        footed
            .cx
            .simulate_click(hosts.center(), gpui::Modifiers::none());
        footed.frames(4);
        let early = footed.top("space-search");
        footed.frames(FRAMES);
        assert_eq!(footed.top("space-search"), early);
    }

    #[gpui::test]
    fn browsing_another_host_fades_its_spaces_in(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers
            .sidebar
            .update_in(fingers.cx, Sidebar::open_overview);
        fingers.frames(FRAMES);
        let faded = |fingers: &mut Fingers<'_>| {
            let sidebar = fingers.sidebar.clone();
            sidebar.update(fingers.cx, |this, cx| this.overview_fade(cx))
        };
        assert_eq!(faded(&mut fingers), 1.0);
        fingers.sidebar.update(fingers.cx, |this, cx| {
            this.browse(sidebar::HostId::from("devbox"), cx);
        });
        assert_eq!(faded(&mut fingers), 0.0);
        fingers.frames(3);
        let between = faded(&mut fingers);
        assert!(between > 0.0 && between < 1.0, "{between}");
        fingers.frames(FRAMES);
        assert_eq!(faded(&mut fingers), 1.0);
    }

    #[gpui::test]
    fn scrolling_and_a_held_pull_neither_read_trees_nor_flatten(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        let lend = |nth| fingers.recorder.lend("local", &format!("space-{nth}"));
        (0..40).for_each(lend);
        fingers.sidebar.update(fingers.cx, Sidebar::data_changed);
        fingers.cx.run_until_parked();
        fingers.land();
        fingers.drag(0.0, 50.0);
        let read = fingers.recorder.trees_read();
        let flat = fingers.sidebar.update(fingers.cx, |this, _| this.tail());
        (0..15).for_each(|_| fingers.drag(0.0, 5.0));
        fingers.lift();
        fingers.frames(FRAMES);
        let rested = fingers.top("overview-head");
        fingers.land();
        (0..10).for_each(|_| fingers.drag(0.0, -40.0));
        fingers.lift();
        assert!(fingers.top("overview-head") < rested, "it scrolled");
        assert_eq!(fingers.recorder.trees_read(), read, "no tree read");
        let kept = fingers.sidebar.update(fingers.cx, |this, _| this.tail());
        assert!(Rc::ptr_eq(&flat, &kept), "flattened once");
    }
}
