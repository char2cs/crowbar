use std::rc::Rc;

use gpui::{Context, InteractiveElement, IntoElement, ParentElement, Render, Styled, Window, div};
use ui::{Surface, Theme};

use crate::host_contract::actions::Actions;
use crate::host_contract::content::Content;
use crate::host_contract::report::Input;
use crate::panel::halt_panel::halt_panel;
use crate::panel::stage::Stage;
use crate::panel::starting::starting_logo;
use crate::panel::upgrade_panel::upgrade_panel;

const TITLEBAR_HEIGHT: f32 = 32.0;

pub struct View {
    stage: Stage,
    content: Content,
    actions: Rc<dyn Actions>,
}

impl View {
    pub fn new(actions: Rc<dyn Actions>) -> Self {
        Self {
            stage: Stage::default(),
            content: Content::default(),
            actions,
        }
    }

    pub fn apply(
        &mut self,
        input: Input,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(stage) = self.stage.after(input) else {
            return;
        };
        self.stage = stage;
        cx.notify();
    }

    pub fn set_content(
        &mut self,
        content: Content,
        cx: &mut Context<'_, Self>,
    ) {
        if self.content == content {
            return;
        }
        self.content = content;
        cx.notify();
    }

    pub fn covers(&self) -> bool {
        self.stage != Stage::Running || self.content == Content::Loading
    }
}

impl std::fmt::Debug for View {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("View")
            .field("stage", &self.stage)
            .finish_non_exhaustive()
    }
}

impl Render for View {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        if !self.covers() {
            return div();
        }
        let content = match &self.stage {
            Stage::Starting | Stage::Running => starting_logo(window, cx),
            Stage::Upgrading(step) => upgrade_panel(step, window, cx).into_any_element(),
            Stage::Halted { report, reached } => halt_panel(
                report,
                reached.as_ref(),
                &self.actions,
                &Theme::of(window, cx),
            )
            .into_any_element(),
        };
        let palette = Theme::of(window, cx).palette(Surface::Window);
        div()
            .occlude()
            .relative()
            .size_full()
            .flex()
            .items_center()
            .justify_center()
            .text_color(palette.foreground())
            .font_family(Theme::of(window, cx).ui_family())
            .child(content)
            .child(ui::window_drag_strip(TITLEBAR_HEIGHT))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::{
        App, AppContext as _, Entity, MouseButton, MouseDownEvent, Pixels, TestAppContext,
        VisualTestContext, px,
    };
    use ui::Motion;

    use super::*;
    use crate::host_contract::command::Command;
    use crate::host_contract::content::Content;
    use crate::host_contract::report::{HaltReport, MigrationStep, Outage};
    use crate::test_support::RecordingActions;

    struct Harness {
        view: Entity<View>,
        actions: Rc<RecordingActions>,
    }

    fn open(cx: &mut TestAppContext) -> (Harness, &mut VisualTestContext) {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let actions = Rc::new(RecordingActions::default());
        let view_actions = Rc::clone(&actions);
        let (view, cx) = cx.add_window_view(move |_, _| View::new(view_actions));
        (Harness { view, actions }, cx)
    }

    fn feed(
        harness: &Harness,
        cx: &mut VisualTestContext,
        input: Input,
    ) {
        harness.view.update(cx, |view, cx| view.apply(input, cx));
        cx.run_until_parked();
    }

    fn halted() -> Input {
        Input::Halted(HaltReport::new("layout 9 is newer than 7").because("layout_newer"))
    }

    fn migrating(
        number: u32,
        index: u32,
    ) -> Input {
        let step = MigrationStep::new(number, "chat-ledger", index, 5);
        Input::Migrating { step: Some(step) }
    }

    fn halted_on(number: u32) -> Input {
        let report = HaltReport::new("no space left on device")
            .because("step_failed")
            .at_step(number, "chat-ledger")
            .backed_up_to("/home/crowbar/migrate/backups/1.tar.gz");
        Input::Halted(report)
    }

    fn drawn(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> bool {
        cx.debug_bounds(selector).is_some()
    }

    #[gpui::test]
    fn a_halt_on_the_step_the_app_saw_stops_the_board_there(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        feed(&harness, cx, migrating(6, 2));
        feed(&harness, cx, halted_on(6));
        assert!(drawn(cx, "startup-board"), "the board");
        assert!(drawn(cx, "startup-backup"), "the backup");
    }

    fn halted_at(
        cx: &mut VisualTestContext,
        harness: &Harness,
        (height, reason): (f32, &str),
    ) {
        cx.simulate_resize(gpui::size(px(640.0), px(height)));
        let report = HaltReport::new("step failed\nno space left\nbacked up")
            .because(reason)
            .at_step(6, "chat-ledger")
            .backed_up_to("/home/crowbar/migrate/backups/1.tar.gz");
        feed(harness, cx, Input::Restarted);
        feed(harness, cx, migrating(6, 2));
        feed(harness, cx, Input::Halted(report));
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
    }

    fn assert_reason_above_the_buttons(
        cx: &mut VisualTestContext,
        code: &str,
    ) {
        let buttons = cx.debug_bounds("startup-quit").expect("the buttons").top();
        for part in ["startup-code", "startup-message", "startup-backup"] {
            let bounds = cx.debug_bounds(part).expect(part);
            assert!(bounds.bottom() <= buttons, "{code} {part}: {bounds:?}");
        }
    }

    #[gpui::test]
    fn the_smallest_window_shows_why_it_halted_above_the_buttons(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        for code in ["step_failed", "verify_failed"] {
            halted_at(cx, &harness, (480.0, code));
            assert_reason_above_the_buttons(cx, code);
            assert!(drawn(cx, "startup-board"), "the board, smaller");
        }
    }

    #[gpui::test]
    fn a_halt_board_shrinks_only_as_far_as_a_short_window_needs(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        let full = gpui::size(px(525.0), px(195.0));
        halted_at(cx, &harness, (900.0, "step_failed"));
        assert_eq!(cx.debug_bounds("startup-board").expect("tall").size, full);
        halted_at(cx, &harness, (600.0, "step_failed"));
        let between = cx.debug_bounds("startup-board").expect("between").size;
        halted_at(cx, &harness, (480.0, "step_failed"));
        let least = cx.debug_bounds("startup-board").expect("short").size;
        assert!(least.height < between.height, "{least:?} {between:?}");
        assert!(between.height < full.height, "{between:?}");
    }

    #[gpui::test]
    fn a_halt_without_progress_for_its_step_has_no_board(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        let cases = [
            vec![halted_on(6)],
            vec![migrating(2, 2), halted_on(6)],
            vec![
                migrating(6, 2),
                halted_on(6),
                Input::Restarted,
                halted_on(6),
            ],
        ];
        for inputs in cases {
            let afresh = std::iter::once(Input::Restarted).chain(inputs.clone());
            afresh.for_each(|input| feed(&harness, cx, input));
            assert!(!drawn(cx, "startup-board"), "{inputs:?}");
            assert!(drawn(cx, "startup-why"), "{inputs:?}");
        }
    }

    #[gpui::test]
    fn a_halt_without_a_backup_names_none(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        feed(&harness, cx, halted());
        assert!(drawn(cx, "startup-why"), "the card");
        assert!(drawn(cx, "startup-code"), "its code");
        assert!(!drawn(cx, "startup-backup"), "no backup");
    }

    type Case = (Vec<Input>, bool);

    fn covers_after(
        cx: &mut TestAppContext,
        inputs: &[Input],
    ) -> bool {
        let view = cx.new(|_| View::new(Rc::new(RecordingActions::default())));
        for input in inputs {
            view.update(cx, |view, cx| view.apply(input.clone(), cx));
        }
        view.read_with(cx, |view, _| view.covers())
    }

    #[gpui::test]
    fn the_window_is_covered_until_the_daemon_is_ready(cx: &mut TestAppContext) {
        let ready = Input::Ready;
        let wedged = Input::Unavailable(Outage::Unresponsive);
        let migrating = Input::Migrating {
            step: Some(MigrationStep::new(6, "index chats", 2, 5)),
        };
        let unstepped = Input::Migrating { step: None };
        let cases: [Case; 14] = [
            (vec![migrating.clone()], true),
            (vec![ready.clone(), migrating.clone()], true),
            (vec![ready.clone(), unstepped], false),
            (vec![migrating.clone(), ready.clone()], false),
            (vec![], true),
            (vec![Input::Starting], true),
            (vec![ready.clone()], false),
            (vec![ready.clone(), Input::Starting], false),
            (vec![ready.clone(), Input::Restarted], false),
            (vec![ready.clone(), wedged], false),
            (vec![halted()], true),
            (vec![halted(), ready.clone()], true),
            (vec![halted(), Input::Restarted], true),
            (vec![halted(), Input::Restarted, ready], false),
        ];
        for (inputs, covers) in cases {
            assert_eq!(covers_after(cx, &inputs), covers, "{inputs:?}");
        }
    }

    #[gpui::test]
    fn the_logo_stays_until_the_content_is_there(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        feed(&harness, cx, Input::Ready);
        for (content, covered) in [(Content::Loading, true), (Content::Ready, false)] {
            harness
                .view
                .update(cx, |view, cx| view.set_content(content, cx));
            cx.run_until_parked();
            let covers = harness.view.read_with(cx, |view, _| view.covers());
            assert_eq!(covers, covered, "{content:?}");
            assert_eq!(drawn(cx, "startup-logo"), covered, "{content:?}");
        }
    }

    struct Under {
        gate: Entity<View>,
        pressed: Rc<Cell<u32>>,
    }

    fn counting(pressed: Rc<Cell<u32>>) -> impl Fn(&MouseDownEvent, &mut Window, &mut App) {
        move |_, _, _| pressed.set(pressed.get() + 1)
    }

    impl Render for Under {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let pressed = counting(Rc::clone(&self.pressed));
            let below = div()
                .absolute()
                .inset_0()
                .on_mouse_down(MouseButton::Left, pressed);
            let gate = div().absolute().inset_0().child(self.gate.clone());
            div().relative().size_full().child(below).child(gate)
        }
    }

    fn presses_below(
        cx: &mut TestAppContext,
        input: Input,
    ) -> u32 {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let pressed = Rc::new(Cell::new(0));
        let gate = cx.new(|_| View::new(Rc::new(RecordingActions::default())));
        gate.update(cx, |gate, cx| gate.apply(input, cx));
        let below = Rc::clone(&pressed);
        let (_, window) = cx.add_window_view(move |_, _| Under {
            gate,
            pressed: below,
        });
        window.run_until_parked();
        let corner = gpui::point(px(5.0), px(200.0));
        window.simulate_click(corner, gpui::Modifiers::none());
        pressed.get()
    }

    #[gpui::test]
    fn what_is_under_the_gate_is_pressed_only_once_it_is_gone(cx: &mut TestAppContext) {
        let cases = [
            (Input::Starting, 0),
            (migrating(6, 2), 0),
            (halted(), 0),
            (Input::Ready, 1),
        ];
        for (input, presses) in cases {
            assert_eq!(presses_below(cx, input.clone()), presses, "{input:?}");
        }
    }

    #[gpui::test]
    fn the_starting_screen_shows_only_the_logo(cx: &mut TestAppContext) {
        let (_, cx) = open(cx);
        cx.run_until_parked();
        let logo = cx.debug_bounds("startup-logo").expect("the logo");
        assert_eq!(logo.size.width, px(220.0));
        assert_eq!(cx.debug_bounds("stage-panel"), None);
        assert!(cx.debug_bounds("window-grip").is_some(), "movable");
    }

    fn logo_top(
        cx: &mut VisualTestContext,
        elapsed: Duration,
    ) -> Pixels {
        cx.executor().advance_clock(elapsed);
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        cx.debug_bounds("startup-logo").expect("the logo").top()
    }

    #[gpui::test]
    fn the_logo_rises_into_place(cx: &mut TestAppContext) {
        let (_, cx) = open(cx);
        let first = logo_top(cx, Duration::ZERO);
        let settled = logo_top(cx, Duration::from_millis(850));
        assert_eq!(first - settled, px(14.0));
    }

    #[gpui::test]
    fn with_reduced_motion_the_logo_starts_in_place(cx: &mut TestAppContext) {
        let (_, cx) = open(cx);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let first = logo_top(cx, Duration::ZERO);
        let settled = logo_top(cx, Duration::from_millis(850));
        assert_eq!(first, settled);
    }

    #[gpui::test]
    fn an_upgrade_shows_the_stage_panel_with_the_board(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        let step = MigrationStep::new(6, "index chats", 2, 5);
        feed(&harness, cx, Input::Migrating { step: Some(step) });
        assert!(cx.debug_bounds("stage-panel").is_some(), "the panel");
        let board = cx.debug_bounds("startup-board").expect("the board");
        assert_eq!(board.size, gpui::size(px(525.0), px(195.0)));
        assert_eq!(cx.debug_bounds("startup-logo"), None, "no logo");
        assert!(cx.debug_bounds("window-grip").is_some(), "movable");
    }

    #[gpui::test]
    fn the_halt_screen_keeps_a_strip_along_its_top_to_move_the_window_by(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        feed(&harness, cx, halted());
        let size = cx.update(|window, _| window.viewport_size());
        let strip = cx.debug_bounds("window-grip").expect("a grip");
        assert_eq!(strip.origin, gpui::point(px(0.0), px(0.0)));
        assert_eq!(strip.size.width, size.width);
        assert!(cx.debug_bounds("stage-panel").is_some(), "the halt");
        assert_eq!(cx.debug_bounds("startup-logo"), None, "no logo");
    }

    #[gpui::test]
    fn the_halt_screen_opens_the_log_and_quits(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        feed(&harness, cx, halted());
        for action in ["startup-open-log", "startup-quit"] {
            let at = cx.debug_bounds(action).expect(action).center();
            cx.simulate_click(at, gpui::Modifiers::none());
        }
        let performed = harness.actions.performed();
        assert_eq!(performed, [Command::OpenLog, Command::Quit]);
    }
}
