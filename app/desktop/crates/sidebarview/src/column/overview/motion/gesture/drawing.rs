use gpui::{App, Context, Window};
use sidebar::OverviewStep;
use ui::Motion;

use crate::column::overview::OPEN;
use crate::column::overview::space::Heading;
use crate::column::overview::space::Opener;
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(super) fn draw_step(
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
    use std::rc::Rc;

    use gpui::{TestAppContext, size};

    use super::super::test_support::*;
    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;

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
    fn keys_typed_right_after_a_committed_pull_land_in_search(cx: &mut TestAppContext) {
        for pulled in [40.0, 125.0] {
            let mut fingers = Fingers::on(&mut *cx, DemoShell::rich());
            fingers.elsewhere();
            fingers.land();
            fingers.drag(0.0, pulled);
            fingers.lift();
            assert_eq!(fingers.type_text("c"), Some("c".into()), "{pulled}");
            fingers.frames(2);
            assert_eq!(fingers.type_text("hat"), Some("chat".into()), "{pulled}");
            fingers.frames(FRAMES);
            assert!(fingers.cx.debug_bounds("space-hit-chat").is_some());
        }
    }

    #[gpui::test]
    fn closing_the_view_gives_the_keyboard_back(cx: &mut TestAppContext) {
        let ways: [fn(&mut Fingers<'_>); 4] = [
            |fingers| {
                fingers.over("space-search");
                fingers.swipe_up(125.0);
                fingers.lift();
            },
            |fingers| {
                fingers.land();
                fingers.drag(-125.0, 0.0);
                fingers.lift();
            },
            |fingers| fingers.cx.simulate_keystrokes("escape"),
            |fingers| fingers.sidebar.update(fingers.cx, Sidebar::close_overview),
        ];
        for (nth, close) in ways.into_iter().enumerate() {
            let mut fingers = Fingers::on(&mut *cx, DemoShell::rich());
            let before = fingers.elsewhere();
            fingers.land();
            fingers.drag(0.0, 125.0);
            fingers.lift();
            fingers.frames(FRAMES);
            assert_ne!(fingers.focused(), Some(before.clone()), "way {nth}");
            close(&mut fingers);
            fingers.frames(FRAMES);
            assert_eq!(fingers.view(), (false, false), "way {nth}");
            assert_eq!(fingers.focused(), Some(before), "way {nth}");
        }
    }

    #[gpui::test]
    fn a_view_taken_back_while_closing_types_into_search_again(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        let before = fingers.elsewhere();
        fingers
            .sidebar
            .update_in(fingers.cx, Sidebar::open_overview);
        fingers.frames(FRAMES);
        fingers.sidebar.update(fingers.cx, Sidebar::close_overview);
        fingers.frames(3);
        assert_eq!(fingers.focused(), Some(before.clone()), "given back");
        fingers.land();
        fingers.drag(0.0, 200.0);
        fingers.lift();
        assert_eq!(fingers.type_text("ch"), Some("ch".into()));
        fingers.sidebar.update(fingers.cx, Sidebar::close_overview);
        fingers.frames(FRAMES);
        assert_eq!(fingers.focused(), Some(before));
    }

    #[gpui::test]
    fn a_swipe_that_springs_open_again_leaves_the_keyboard_alone(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        fingers.open_at_once();
        let other = fingers.elsewhere();
        fingers.land();
        fingers.drag(-30.0, 0.0);
        fingers.rest_then_lift();
        fingers.frames(2);
        assert_eq!(fingers.focused(), Some(other));
    }

    #[gpui::test]
    fn a_short_pull_springs_back_and_drops_the_view(cx: &mut TestAppContext) {
        let mut fingers = Fingers::on(cx, DemoShell::rich());
        let keyboard = Some(fingers.elsewhere());
        fingers.land();
        fingers.drag(0.0, 30.0);
        assert_eq!(fingers.focused(), keyboard, "only a commit takes it");
        fingers.rest_then_lift();
        assert_eq!(fingers.focused(), keyboard, "nor does springing back");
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
    fn the_list_fades_in(cx: &mut TestAppContext) {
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
            this.fade_in(cx);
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
        let flat = fingers
            .sidebar
            .update(fingers.cx, |this, cx| this.tail(294.0, cx));
        (0..15).for_each(|_| fingers.drag(0.0, 5.0));
        fingers.lift();
        fingers.frames(FRAMES);
        let rested = fingers.top("overview-head");
        fingers.land();
        (0..10).for_each(|_| fingers.drag(0.0, -40.0));
        fingers.lift();
        assert!(fingers.top("overview-head") < rested, "it scrolled");
        assert_eq!(fingers.recorder.trees_read(), read, "no tree read");
        let kept = fingers
            .sidebar
            .update(fingers.cx, |this, cx| this.tail(294.0, cx));
        assert!(Rc::ptr_eq(&flat, &kept), "flattened once");
    }
}
