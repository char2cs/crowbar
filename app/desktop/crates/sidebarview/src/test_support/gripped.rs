use std::cell::RefCell;
use std::rc::Rc;
use std::time::Duration;

use gpui::{
    Entity, Modifiers, MouseButton, MouseDownEvent, MouseMoveEvent, MouseUpEvent, Pixels,
    PlatformInput, Point, VisualTestContext,
};
use sidebar::DockSide;
use ui::Motion;

use crate::sidebar::Sidebar;
use crate::sidebar::geometry::window_grip::Pull;
use crate::sidebar::geometry::window_pull::WindowPull;
use crate::test_support::open;
use crate::test_support::prelude::*;

pub(crate) type Pulls = Rc<RefCell<Vec<WindowPull>>>;

pub(crate) const TRAVEL: f32 = 12.0;
pub(crate) const ABOVE: f32 = 12.0;
pub(crate) const FAR: f32 = 500.0;
pub(crate) const FORM_GAP: f32 = 80.0;
pub(crate) const FIELD_REACH: f32 = 40.0;
pub(crate) const SHORT: f32 = 320.0;
pub(crate) const THUMB_INSET: f32 = 7.0;
pub(crate) const THUMB_REACH: f32 = 8.0;
pub(crate) const PAST_THE_SLIDE: Duration = Duration::from_secs(1);

pub(crate) struct Gripped<'a> {
    pub(crate) sidebar: Entity<Sidebar>,
    pub(crate) pulls: Pulls,
    pub(crate) cx: &'a mut VisualTestContext,
}

impl<'a> Gripped<'a> {
    pub(crate) fn over(
        cx: &'a mut TestAppContext,
        data: DemoShell,
    ) -> Self {
        let (_, sidebar, cx) = open(cx, data);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let pulls = Pulls::default();
        let seen = Rc::clone(&pulls);
        let record: Pull = Rc::new(move |pull, _| seen.borrow_mut().push(pull));
        sidebar.update(cx, |this, _| this.grip.pull = record);
        cx.run_until_parked();
        Self { sidebar, pulls, cx }
    }

    pub(crate) fn bounds(
        &mut self,
        selector: &'static str,
    ) -> gpui::Bounds<Pixels> {
        self.cx.debug_bounds(selector).expect(selector)
    }

    pub(crate) fn middle(
        &mut self,
        selector: &'static str,
    ) -> Point<Pixels> {
        self.bounds(selector).center()
    }

    pub(crate) fn above_footer(&mut self) -> Point<Pixels> {
        let footer = self.bounds("sidebar-footer");
        point(footer.center().x, footer.top() - px(ABOVE))
    }

    pub(crate) fn row(
        &mut self,
        name: &str,
    ) -> Point<Pixels> {
        let row = self
            .sidebar
            .read_with(self.cx, |this, _| this.row_bounds.of(&RowId::from(name)));
        row.expect("a drawn row").center()
    }

    pub(crate) fn drag(
        &mut self,
        from: Point<Pixels>,
    ) -> Vec<WindowPull> {
        let none = Modifiers::none();
        let to = from + point(px(0.0), px(TRAVEL));
        self.cx.simulate_mouse_down(from, MouseButton::Left, none);
        self.cx.simulate_mouse_move(to, MouseButton::Left, none);
        self.cx.simulate_mouse_move(from, MouseButton::Left, none);
        self.cx.simulate_mouse_up(from, MouseButton::Left, none);
        self.cx.run_until_parked();
        self.pulls.take()
    }

    pub(crate) fn nudge(
        &mut self,
        at: Point<Pixels>,
    ) -> Vec<WindowPull> {
        let none = Modifiers::none();
        let nudged = at + point(px(1.0), px(0.0));
        let outside = at + point(px(FAR), px(0.0));
        self.cx.simulate_mouse_down(at, MouseButton::Left, none);
        self.cx.simulate_mouse_move(nudged, MouseButton::Left, none);
        self.cx.simulate_mouse_up(outside, MouseButton::Left, none);
        self.cx.run_until_parked();
        self.pulls.take()
    }

    pub(crate) fn double_click(
        &mut self,
        at: Point<Pixels>,
    ) -> Vec<WindowPull> {
        self.click_numbered(at, 1);
        self.click_numbered(at, 2);
        self.cx.run_until_parked();
        self.pulls.take()
    }

    pub(crate) fn click_numbered(
        &mut self,
        position: Point<Pixels>,
        click_count: usize,
    ) {
        let button = MouseButton::Left;
        self.cx.simulate_event(MouseDownEvent {
            position,
            button,
            click_count,
            ..MouseDownEvent::default()
        });
        self.cx.simulate_event(MouseUpEvent {
            position,
            button,
            click_count,
            ..MouseUpEvent::default()
        });
    }

    pub(crate) fn select_main_file(&mut self) {
        let sidebar = self.sidebar.clone();
        sidebar.update_in(self.cx, select_main);
        self.cx.run_until_parked();
    }

    pub(crate) fn rail_gaps(&mut self) -> [(&'static str, Point<Pixels>); 2] {
        let rail = self.bounds("overview-rail");
        let back = self.bounds("rail-back");
        [
            ("rail top", point(rail.center().x, rail.top() + px(ABOVE))),
            ("rail gap", point(rail.center().x, back.top() - px(ABOVE))),
        ]
    }

    pub(crate) fn focused(&mut self) -> Option<gpui::FocusHandle> {
        self.cx.update(|window, cx| window.focused(cx))
    }

    pub(crate) fn moves_from_each(
        &mut self,
        spots: &[(&str, Point<Pixels>)],
    ) {
        let still = spots.iter().find(|(_, at)| self.drag(*at) != MOVED);
        assert_eq!(still, None, "no window move from there");
    }

    pub(crate) fn show(
        &mut self,
        mode: Mode,
    ) {
        let sidebar = self.sidebar.clone();
        sidebar.update(self.cx, |this, cx| this.set_mode(mode, cx));
        self.cx.run_until_parked();
    }

    pub(crate) fn dock(
        &mut self,
        side: DockSide,
    ) {
        let sidebar = self.sidebar.clone();
        sidebar.update(self.cx, |this, cx| this.dock_to(side, cx));
        self.cx.run_until_parked();
    }
}

pub(crate) const MOVED: &[WindowPull] = &[WindowPull::Move];

pub(crate) fn select_main(
    sidebar: &mut Sidebar,
    window: &mut gpui::Window,
    cx: &mut gpui::Context<'_, Sidebar>,
) {
    sidebar.tree.select_file(Some("src/main.rs".into()));
    window.focus(&sidebar.files_focus, cx);
}

pub(crate) fn press_and_pull_in_one_frame(
    cx: &mut VisualTestContext,
    (from, to): (Point<Pixels>, Point<Pixels>),
) {
    let down = MouseDownEvent {
        position: from,
        button: MouseButton::Left,
        click_count: 1,
        ..MouseDownEvent::default()
    };
    let held = MouseMoveEvent {
        position: to,
        pressed_button: Some(MouseButton::Left),
        modifiers: Modifiers::none(),
    };
    cx.update(|window, cx| {
        window.dispatch_event(PlatformInput::MouseDown(down), cx);
        window.dispatch_event(PlatformInput::MouseMove(held), cx);
    });
}
