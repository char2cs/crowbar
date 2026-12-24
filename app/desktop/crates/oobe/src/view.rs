use gpui::{
    AnyView, Context, Div, EventEmitter, FocusHandle, InteractiveElement as _, IntoElement,
    KeyDownEvent, MouseButton, MouseDownEvent, ParentElement, Render, SharedString, Styled, Window,
    div, px,
};
use ui::Theme;

use crate::chosen_folder::ChosenFolder;
use crate::event::Event;
use crate::look::{fill, ink};
use crate::parts::{Adding, Parts};
use crate::view::motion::step_motion::StepMotion;
use crate::view::screen::Screen;

mod departure;
mod motion;
mod page;
mod screen;
mod steps;

const DRAG_STRIP_HEIGHT: f32 = 32.0;

pub struct View {
    screen: Screen,
    folder: Option<ChosenFolder>,
    adding: Adding,
    colors: AnyView,
    requested: Option<ChosenFolder>,
    failure: Option<SharedString>,
    motion: StepMotion,
    focus: Option<FocusHandle>,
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
    #[must_use]
    pub fn first_run(parts: Parts) -> Self {
        Self::over(Screen::Welcome, (parts.adding, parts.colors))
    }

    fn over(
        screen: Screen,
        (adding, colors): (Adding, AnyView),
    ) -> Self {
        let motion = match screen {
            Screen::Welcome => StepMotion::Unshown,
            _ => StepMotion::Still,
        };
        Self {
            screen,
            folder: None,
            adding,
            colors,
            requested: None,
            failure: None,
            motion,
            focus: None,
        }
    }

    pub fn folder(&self) -> Option<&ChosenFolder> {
        self.folder.as_ref()
    }

    pub fn requested(&self) -> Option<&ChosenFolder> {
        self.requested.as_ref()
    }

    pub fn failed(
        &mut self,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        self.failure = Some(reason.into());
        cx.notify();
    }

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

impl View {
    fn keyboard(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> FocusHandle {
        if let Some(focus) = &self.focus {
            return focus.clone();
        }
        let focus = cx.focus_handle();
        window.focus(&focus, cx);
        self.focus = Some(focus.clone());
        focus
    }

    fn key_pressed(
        &mut self,
        event: &KeyDownEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if event.is_held {
            return;
        }
        match event.keystroke.key.as_str() {
            "enter" => self.confirm(cx),
            "escape" if self.screen == Screen::PickColors => self.back(cx),
            _ => return,
        }
        cx.stop_propagation();
    }

    fn confirm(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.screen == Screen::AddSpace && self.folder.is_none() {
            return self.ask_folder(cx);
        }
        self.advance(cx);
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
        let focus = self.keyboard(window, cx);
        let now = self.tick(window, cx);
        let content = match self.screen {
            Screen::Welcome => self.welcome(now, window, cx).into_any_element(),
            Screen::AddSpace => {
                let panel = self.add_space(window, cx);
                self.posed(panel, now).into_any_element()
            },
            Screen::PickColors => self.posed(self.pick_colors(cx), now).into_any_element(),
        };
        let theme = Theme::of(window, cx);
        let appearance = theme.appearance();
        let ground = fill(appearance).opacity(self.motion.fill_alpha(self.screen, now));
        let shown = self.motion.stage_alpha(now);
        div()
            .size_full()
            .relative()
            .track_focus(&focus)
            .on_key_down(cx.listener(Self::key_pressed))
            .font_family(theme.ui_family())
            .text_color(ink(appearance))
            .child(Self::drag_strip(cx))
            .child(stage(content).bg(ground).opacity(shown))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::{AppContext as _, Entity, Modifiers, TestAppContext, VisualTestContext};

    use super::*;

    struct FakeColors;

    impl Render for FakeColors {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().w(px(364.0)).h(px(300.0))
        }
    }

    const NOBODY: &str = "";
    const LONG_ENOUGH: Duration = Duration::from_secs(5);

    pub(super) fn open_adding<'a>(
        cx: &'a mut TestAppContext,
        (screen, busy): (Screen, &'static str),
    ) -> (Entity<View>, &'a mut VisualTestContext) {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let adding: Adding = Rc::new(move |path| path == busy);
        let (view, cx) = cx.add_window_view(move |_, cx| {
            let colors = cx.new(|_| FakeColors).into();
            View::over(screen, (adding, colors))
        });
        cx.run_until_parked();
        (view, cx)
    }

    pub(super) fn open(
        cx: &mut TestAppContext,
        screen: Screen,
    ) -> (Entity<View>, &mut VisualTestContext) {
        open_adding(cx, (screen, NOBODY))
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

    pub(super) fn settle(cx: &mut VisualTestContext) {
        wait(cx, LONG_ENOUGH);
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
        let (view, cx) = open(cx, Screen::Welcome);
        let seen = events(&view, cx);
        let strip = gpui::point(px(400.0), px(DRAG_STRIP_HEIGHT / 2.0));
        cx.simulate_click(strip, Modifiers::none());
        let below = gpui::point(px(5.0), px(DRAG_STRIP_HEIGHT + 4.0));
        cx.simulate_click(below, Modifiers::none());
        assert_eq!(seen.borrow().as_slice(), [Event::MoveWindow]);
    }

    #[gpui::test]
    fn back_is_still_pressed_where_a_short_window_puts_it_under_the_strip(cx: &mut TestAppContext) {
        let (view, cx) = open(cx, Screen::PickColors);
        cx.simulate_resize(gpui::size(px(900.0), px(780.0)));
        cx.run_until_parked();
        let seen = events(&view, cx);
        let back = cx.debug_bounds("stage-back").expect("a back button");
        let shared = gpui::point(back.center().x, px(DRAG_STRIP_HEIGHT - 4.0));
        assert!(back.contains(&shared), "{back:?}");
        let header = cx.debug_bounds("stage-header").expect("the header");
        cx.simulate_click(gpui::point(header.center().x, shared.y), Modifiers::none());
        assert_eq!(seen.borrow_mut().drain(..).count(), 1, "the header drags");
        cx.simulate_click(shared, Modifiers::none());
        cx.run_until_parked();
        wait(cx, LONG_ENOUGH);
        assert_eq!(screen_of(&view, cx), Screen::AddSpace);
        assert_eq!(seen.borrow().as_slice(), []);
    }

    #[gpui::test]
    fn every_screen_draws_its_own_controls(cx: &mut TestAppContext) {
        const CASES: [(Screen, &str, bool); 3] = [
            (Screen::Welcome, "oobe-start", false),
            (Screen::AddSpace, "oobe-add-space", true),
            (Screen::PickColors, "oobe-colors", true),
        ];
        for (screen, control, panelled) in CASES {
            let (_, cx) = open(cx, screen);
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
