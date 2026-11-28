use std::rc::Rc;

use gpui::{Context, IntoElement, ParentElement, Render, Styled, Window, div};
use ui::{Surface, Theme};

use crate::actions::Actions;
use crate::halt_panel::HaltPanel;
use crate::report::Input;
use crate::stage::Stage;
use crate::starting::starting_logo;
use crate::upgrade_panel::upgrade_panel;

const TITLEBAR_HEIGHT: f32 = 32.0;

pub struct View {
    stage: Stage,
    actions: Rc<dyn Actions>,
}

impl View {
    pub fn new(actions: Rc<dyn Actions>) -> Self {
        Self {
            stage: Stage::default(),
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

    /// Whether the gate hides the shell: until the daemon is ready, and once it halts.
    pub fn covers(&self) -> bool {
        self.stage != Stage::Running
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
        _window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let content = match &self.stage {
            Stage::Running => return div(),
            Stage::Starting => starting_logo(cx),
            Stage::Upgrading(step) => upgrade_panel(step, cx).into_any_element(),
            Stage::Halted { reason, message } => {
                HaltPanel::new(reason, message.clone(), &self.actions).into_any_element()
            },
        };
        let palette = Theme::of(cx).palette(Surface::Window);
        div()
            .relative()
            .size_full()
            .flex()
            .items_center()
            .justify_center()
            .text_color(palette.foreground())
            .font_family(Theme::of(cx).ui_family())
            .child(content)
            .child(ui::window_drag_strip(TITLEBAR_HEIGHT))
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::{AppContext as _, Entity, Pixels, TestAppContext, VisualTestContext, px};
    use ui::Motion;

    use super::*;
    use crate::command::Command;
    use crate::report::{MigrationStep, Outage};
    use crate::test_support::RecordingActions;

    const SWEEP_STEP: f32 = 12.0;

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
        Input::Halted {
            reason: Some("layout_newer".to_owned()),
            message: "layout 9 is newer than 7".to_owned(),
        }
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
            step: Some(MigrationStep::new("index chats", 2, 5)),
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
    fn the_starting_screen_shows_only_the_logo(cx: &mut TestAppContext) {
        let (_, cx) = open(cx);
        cx.run_until_parked();
        let logo = cx.debug_bounds("startup-logo").expect("the logo");
        assert_eq!(logo.size.width, px(220.0));
        assert_eq!(cx.debug_bounds("startup-halt"), None);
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
        let step = MigrationStep::new("index chats", 2, 5);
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
        assert!(cx.debug_bounds("startup-halt").is_some(), "the halt");
        assert_eq!(cx.debug_bounds("startup-logo"), None, "no logo");
    }

    #[gpui::test]
    fn the_halt_screen_can_quit(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        feed(&harness, cx, halted());
        let size = cx.update(|window, _| window.viewport_size());
        let along = |to: f32| {
            std::iter::successors(Some(0.0), |at| Some(at + SWEEP_STEP))
                .take_while(move |at| *at < to)
        };
        let under_the_strip = |y: &f32| *y > TITLEBAR_HEIGHT;
        let (width, height) = (f32::from(size.width), f32::from(size.height));
        let rows = along(height).filter(under_the_strip);
        for (x, y) in rows.flat_map(|y| along(width).map(move |x| (x, y))) {
            cx.simulate_click(gpui::point(px(x), px(y)), gpui::Modifiers::none());
        }
        let performed = harness.actions.performed();
        assert!(performed.contains(&Command::Quit), "{performed:?}");
    }
}
