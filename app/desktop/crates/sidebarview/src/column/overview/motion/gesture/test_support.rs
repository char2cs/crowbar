use std::cell::Cell;
use std::rc::Rc;
use std::time::{Duration, Instant};

use gpui::{Entity, ScrollDelta, ScrollEvent, TouchPhase, VisualTestContext, size};
use sidebar::DockSide;
use ui::Motion;

use crate::sidebar::Sidebar;
use crate::test_support::prelude::*;
use crate::test_support::{Recorder, open};

pub(super) const FRAME: Duration = Duration::from_millis(16);
pub(super) const FRAMES: usize = 90;
pub(super) const WINDOW: (f32, f32) = (1200.0, 700.0);
pub(super) const SHORT: f32 = 320.0;

pub(super) struct Fingers<'a> {
    pub(super) recorder: Rc<Recorder>,
    pub(super) sidebar: Entity<Sidebar>,
    pub(super) time: Rc<Cell<Instant>>,
    pub(super) at: (f32, f32),
    pub(super) cx: &'a mut VisualTestContext,
}

impl<'a> Fingers<'a> {
    pub(super) fn on(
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

    pub(super) fn scroll(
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

    pub(super) fn land(&mut self) {
        self.scroll(TouchPhase::Started, (0.0, 0.0));
    }

    pub(super) fn drag(
        &mut self,
        dx: f32,
        dy: f32,
    ) {
        self.scroll(TouchPhase::Moved, (dx, dy));
    }

    pub(super) fn lift(&mut self) {
        self.scroll(TouchPhase::Ended, (0.0, 0.0));
    }

    pub(super) fn rest_then_lift(&mut self) {
        self.time.set(self.time.get() + FRAME * 20);
        self.lift();
    }

    pub(super) fn frames(
        &mut self,
        count: usize,
    ) {
        (0..count).for_each(|_| self.frame());
    }

    pub(super) fn frame(&mut self) {
        self.time.set(self.time.get() + FRAME);
        self.sidebar.update(self.cx, |_, cx| cx.notify());
        self.cx.run_until_parked();
    }

    pub(super) fn left(
        &mut self,
        selector: &'static str,
    ) -> f32 {
        let bounds = self.cx.debug_bounds(selector).expect(selector);
        f32::from(bounds.left())
    }

    pub(super) fn top(
        &mut self,
        selector: &'static str,
    ) -> f32 {
        let bounds = self.cx.debug_bounds(selector).expect(selector);
        f32::from(bounds.top())
    }

    pub(super) fn shift(&mut self) -> f32 {
        self.left("sidebar-header")
    }

    pub(super) fn view(&mut self) -> (bool, bool) {
        self.sidebar.read_with(self.cx, view_of)
    }

    pub(super) fn open_at_once(&mut self) {
        self.cx.update(|_, cx| cx.set_global(Motion::reduced()));
        self.sidebar.update_in(self.cx, Sidebar::open_overview);
        self.cx.run_until_parked();
    }

    pub(super) fn tree_offset(&mut self) -> f32 {
        self.sidebar.update(self.cx, offset_of)
    }

    pub(super) fn elsewhere(&mut self) -> gpui::FocusHandle {
        let handle = self.cx.update(focus_anew);
        self.cx.run_until_parked();
        handle
    }

    pub(super) fn focused(&mut self) -> Option<gpui::FocusHandle> {
        self.cx.update(|window, cx| window.focused(cx))
    }

    pub(super) fn type_text(
        &mut self,
        text: &str,
    ) -> Option<String> {
        self.cx.simulate_input(text);
        self.cx.run_until_parked();
        self.sidebar.read_with(self.cx, query_of)
    }

    pub(super) fn list_offset(&mut self) -> f32 {
        self.sidebar.read_with(self.cx, list_offset_of)
    }

    pub(super) fn listing(
        cx: &'a mut TestAppContext,
        side: DockSide,
        height: f32,
    ) -> Self {
        let mut fingers = Self::on(cx, DemoShell::rich());
        fingers.cx.simulate_resize(size(px(WINDOW.0), px(height)));
        fingers
            .sidebar
            .update(fingers.cx, |this, cx| this.dock_to(side, cx));
        fingers
            .sidebar
            .update_in(fingers.cx, Sidebar::open_overview);
        fingers.frames(FRAMES);
        let x = match side {
            DockSide::Left => 250.0,
            DockSide::Right => WINDOW.0 - 250.0,
        };
        fingers.at = (x, 200.0);
        fingers
    }

    pub(super) fn scroll_to_end(&mut self) {
        self.land();
        self.drag(0.0, -4000.0);
        self.lift();
    }

    pub(super) fn over(
        &mut self,
        selector: &'static str,
    ) {
        let center = self.cx.debug_bounds(selector).expect(selector).center();
        self.at = (f32::from(center.x), f32::from(center.y));
    }

    pub(super) fn swipe_up(
        &mut self,
        by: f32,
    ) {
        self.land();
        self.drag(0.0, -by);
    }
}

pub(super) fn view_of(
    sidebar: &Sidebar,
    _: &gpui::App,
) -> (bool, bool) {
    (sidebar.overview.is_some(), sidebar.is_overview_open())
}

pub(super) fn focus_anew(
    window: &mut gpui::Window,
    cx: &mut gpui::App,
) -> gpui::FocusHandle {
    let handle = cx.focus_handle();
    handle.focus(window, cx);
    handle
}

pub(super) fn query_of(
    sidebar: &Sidebar,
    cx: &gpui::App,
) -> Option<String> {
    let query = sidebar.overview.as_ref()?.search_query()?;
    Some(query.read(cx).text().to_owned())
}

pub(super) fn list_offset_of(
    sidebar: &Sidebar,
    _: &gpui::App,
) -> f32 {
    let view = sidebar.overview.as_ref().expect("a view");
    -f32::from(view.list.as_ref().expect("a list").offset().y)
}

pub(super) fn offset_of(
    sidebar: &mut Sidebar,
    _: &mut gpui::Context<'_, Sidebar>,
) -> f32 {
    let project = sidebar.data.active_project().expect("a space");
    -f32::from(sidebar.scrolls.of_space(&project).offset().y)
}
