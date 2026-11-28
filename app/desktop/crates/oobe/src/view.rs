use std::rc::Rc;
use std::sync::Arc;

use gpui::{
    Context, Div, EventEmitter, InteractiveElement as _, IntoElement, MouseButton, MouseDownEvent,
    ParentElement, Render, Styled, Window, div, px,
};
use store::SystemCheck;
use ui::Theme;

use crate::check_source::CheckSource;
use crate::chosen_folder::ChosenFolder;
use crate::event::Event;
use crate::look::{fill, ink};
use crate::screen::Screen;
use crate::view::step_motion::StepMotion;

mod add_space;
mod checks;
mod letter_pose;
mod letter_rise;
mod step_motion;
mod steps;
mod system_check;
mod welcome;

const DRAG_STRIP_HEIGHT: f32 = 32.0;

type Adding = Rc<dyn Fn(&str) -> bool>;

pub struct View {
    screen: Screen,
    source: Rc<dyn CheckSource>,
    folder: Option<ChosenFolder>,
    adding: Adding,
    motion: StepMotion,
}

impl std::fmt::Debug for View {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("View")
            .field("screen", &self.screen)
            .finish_non_exhaustive()
    }
}

impl EventEmitter<Event> for View {}

impl View {
    /// The first-run screens. `adding` says whether a space is being made from a folder.
    #[must_use]
    pub fn first_run(
        check: Arc<SystemCheck>,
        adding: Adding,
    ) -> Self {
        Self::over(Screen::Welcome, Rc::new(check), adding)
    }

    fn over(
        screen: Screen,
        source: Rc<dyn CheckSource>,
        adding: Adding,
    ) -> Self {
        let motion = match screen {
            Screen::Welcome => StepMotion::Unshown,
            _ => StepMotion::Still,
        };
        Self {
            screen,
            source,
            folder: None,
            adding,
            motion,
        }
    }

    /// The folder chosen for the first space.
    pub fn folder(&self) -> Option<&ChosenFolder> {
        self.folder.as_ref()
    }

    /// Shows `folder` as the one the first space will be made from.
    pub fn set_folder(
        &mut self,
        folder: ChosenFolder,
        cx: &mut Context<'_, Self>,
    ) {
        self.folder = Some(folder);
        cx.notify();
    }

    pub fn changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        cx.notify();
    }

    fn drag_strip(cx: &mut Context<'_, Self>) -> Div {
        div()
            .absolute()
            .top_0()
            .left_0()
            .right_0()
            .h(px(DRAG_STRIP_HEIGHT))
            .on_mouse_down(
                MouseButton::Left,
                cx.listener(|_, _: &MouseDownEvent, _, cx| cx.emit(Event::MoveWindow)),
            )
    }
}

fn stage(content: impl IntoElement) -> Div {
    div()
        .absolute()
        .inset_0()
        .flex()
        .items_center()
        .justify_center()
        .child(content)
}

impl Render for View {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let now = self.tick(window, cx);
        let content = match self.screen {
            Screen::Welcome => self.welcome(now, cx).into_any_element(),
            Screen::SystemCheck => self.posed(self.system_check(cx), now).into_any_element(),
            Screen::AddSpace => {
                let panel = self.add_space(window, cx);
                self.posed(panel, now).into_any_element()
            },
        };
        let theme = Theme::of(cx);
        let appearance = theme.appearance();
        div()
            .size_full()
            .relative()
            .font_family(theme.ui_family())
            .text_color(ink(appearance))
            .child(stage(content).bg(fill(appearance)))
            .child(Self::drag_strip(cx))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::time::Duration;

    use gpui::{Entity, Modifiers, TestAppContext, VisualTestContext};

    use super::*;
    use crate::test_support::FakeCheck;

    const NOBODY: &str = "";
    const LONG_ENOUGH: Duration = Duration::from_secs(5);

    pub(super) fn open_adding<'a>(
        cx: &'a mut TestAppContext,
        (screen, busy): (Screen, &'static str),
        check: &Rc<FakeCheck>,
    ) -> (Entity<View>, &'a mut VisualTestContext) {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let source: Rc<dyn CheckSource> = Rc::clone(check) as Rc<dyn CheckSource>;
        let adding: Adding = Rc::new(move |path| path == busy);
        let (view, cx) = cx.add_window_view(move |_, _| View::over(screen, source, adding));
        cx.run_until_parked();
        (view, cx)
    }

    pub(super) fn open<'a>(
        cx: &'a mut TestAppContext,
        screen: Screen,
        check: &Rc<FakeCheck>,
    ) -> (Entity<View>, &'a mut VisualTestContext) {
        open_adding(cx, (screen, NOBODY), check)
    }

    pub(super) fn screen_of(
        view: &Entity<View>,
        cx: &mut VisualTestContext,
    ) -> Screen {
        view.read_with(cx, |view, _| view.screen)
    }

    pub(super) fn click(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) {
        let bounds = cx.debug_bounds(selector).expect(selector);
        cx.simulate_click(bounds.center(), Modifiers::none());
        cx.run_until_parked();
    }

    pub(super) fn wait(
        cx: &mut VisualTestContext,
        by: Duration,
    ) {
        cx.executor().advance_clock(by);
        cx.update(Window::simulate_next_frame);
        cx.run_until_parked();
    }

    pub(super) fn press(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) {
        click(cx, selector);
        wait(cx, LONG_ENOUGH);
    }

    fn collect(
        sink: Rc<RefCell<Vec<Event>>>
    ) -> impl FnMut(Entity<View>, &Event, &mut gpui::App) + 'static {
        move |_, event, _| sink.borrow_mut().push(*event)
    }

    pub(super) fn events(
        view: &Entity<View>,
        cx: &mut VisualTestContext,
    ) -> Rc<RefCell<Vec<Event>>> {
        let seen = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&seen);
        cx.update(|_, cx| cx.subscribe(view, collect(sink)).detach());
        seen
    }

    pub(super) fn acme() -> ChosenFolder {
        ChosenFolder {
            path: "/work/acme".into(),
            name: "acme".into(),
        }
    }

    pub(super) fn choose(
        view: &Entity<View>,
        cx: &mut VisualTestContext,
    ) {
        view.update(cx, |view, cx| view.set_folder(acme(), cx));
        cx.run_until_parked();
    }

    #[gpui::test]
    fn a_press_on_the_top_strip_moves_the_window(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open(cx, Screen::Welcome, &check);
        let seen = events(&view, cx);
        let strip = gpui::point(px(400.0), px(DRAG_STRIP_HEIGHT / 2.0));
        cx.simulate_click(strip, Modifiers::none());
        let below = gpui::point(px(5.0), px(DRAG_STRIP_HEIGHT + 4.0));
        cx.simulate_click(below, Modifiers::none());
        assert_eq!(seen.borrow().as_slice(), [Event::MoveWindow]);
    }

    #[gpui::test]
    fn every_screen_draws_its_own_controls(cx: &mut TestAppContext) {
        const CASES: [(Screen, &str, bool); 3] = [
            (Screen::Welcome, "oobe-start", false),
            (Screen::SystemCheck, "oobe-continue", true),
            (Screen::AddSpace, "oobe-add-space", true),
        ];
        let check = Rc::new(FakeCheck::default());
        for (screen, control, panelled) in CASES {
            let (_, cx) = open(cx, screen, &check);
            assert!(cx.debug_bounds(control).is_some(), "{screen:?}");
            let panel = cx.debug_bounds("stage-panel").is_some();
            assert_eq!(panel, panelled, "{screen:?}");
        }
    }

    #[test]
    fn the_stage_is_pinned_to_every_edge_because_a_percent_size_collapses_in_the_live_window() {
        let mut shown = stage(div());
        let inset = &shown.style().inset;
        let pinned = [inset.top, inset.left, inset.right, inset.bottom]
            .iter()
            .all(|edge| *edge == Some(px(0.0).into()));
        assert!(pinned, "{inset:?}");
    }
}
