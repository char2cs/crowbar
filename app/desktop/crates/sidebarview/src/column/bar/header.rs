mod mark_strip;
mod sliding_faces;
mod space_button;
mod space_marks;

use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement, Styled, Window,
    WindowControlArea, div, px,
};
use sidebar::{DockSide, ProjectId, Visibility};

use crate::column::overview::Shares;
use crate::sidebar::Sidebar;
use crate::sidebar::{HEADER_HEIGHT, RAIL_WIDTH, TRAFFIC_LIGHT_INSET};

const GAP: f32 = 2.0;
const PADDING: f32 = 8.0;

impl Sidebar {
    pub(crate) fn header(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let side = self.panel.side();
        let strip = div()
            .debug_selector(|| "sidebar-header".into())
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(px(HEADER_HEIGHT))
            .w_full()
            .overflow_hidden()
            .window_control_area(WindowControlArea::Drag)
            .pl(px(leading_padding(
                side,
                self.corner_taken(),
                window.is_fullscreen(),
            )))
            .pr(px(PADDING))
            .when(side == DockSide::Right, Styled::flex_row_reverse);
        if !self.scope.is_window_wide() {
            return strip.into_any_element();
        }
        let shown = self.shown_spaces(cx);
        let named: Vec<ProjectId> = shown.iter().map(|(id, _)| id.clone()).collect();
        let room = self
            .live_width(Self::container_width(window))
            .max(self.panel.preferred());
        let reached = space_marks::reach(room, &self.scrolls.marks);
        let (spaces, total) = self.data.projects_among(reached, &named);
        strip
            .child(self.space_button(&spaces, shown, (window, cx)))
            .child(div().flex_1())
            .child(self.space_marks((&spaces, total), (window, cx)))
            .into_any_element()
    }

    fn corner_taken(&self) -> f32 {
        let pushed = self.panel.visibility() == Visibility::Open;
        let shares = self.overview_shares().filter(|_| pushed);
        let shift = shares.map_or(0.0, Shares::shift);
        (shift / RAIL_WIDTH).min(1.0)
    }
}

fn leading_padding(
    side: DockSide,
    taken: f32,
    full_screen: bool,
) -> f32 {
    match side {
        DockSide::Left if !full_screen => {
            TRAFFIC_LIGHT_INSET + (PADDING - TRAFFIC_LIGHT_INSET) * taken
        },
        DockSide::Left | DockSide::Right => PADDING,
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{
        Bounds, Entity, Modifiers, Pixels, ScrollDelta, ScrollEvent, TouchPhase, VisualTestContext,
    };
    use sidebar::DockSide;
    use ui::Motion;

    use super::leading_padding;
    use crate::chrome::Peek;
    use crate::sidebar::Sidebar;
    use crate::sidebar::TRAFFIC_LIGHT_INSET;
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    const FRAME: Duration = Duration::from_millis(16);
    const FRAMES: usize = 90;
    const RAIL: f32 = 110.0;
    const EDGE: f32 = 8.0;
    const SNAP: f32 = 0.5;

    fn bounds(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        cx.debug_bounds(selector).expect(selector)
    }

    #[gpui::test]
    fn a_frame_lists_the_spaces_once(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let lists = recorder.projects_listed();
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
        assert_eq!(recorder.projects_listed() - lists, 1);
    }

    #[gpui::test]
    fn a_chat_header_keeps_the_window_strip_without_any_space(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open_chat(cx, DemoShell::rich());
        sidebar.update_in(cx, Sidebar::toggle);
        cx.run_until_parked();
        assert_eq!(bounds(cx, "sidebar-header").size.height, px(44.0));
        let spaces = ["space-button", "space-quick-website"].map(|part| cx.debug_bounds(part));
        assert_eq!(spaces, [None, None]);
        assert_eq!(recorder.projects_listed(), 0);
    }

    #[gpui::test]
    fn the_header_is_44px(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        assert_eq!(bounds(cx, "sidebar-header").size.height, px(44.0));
    }

    #[gpui::test]
    fn the_space_button_sits_on_the_outer_side(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        for side in [DockSide::Left, DockSide::Right] {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let header = bounds(cx, "sidebar-header");
            let button = bounds(cx, "space-button");
            let mark = bounds(cx, "space-quick-website");
            let inset = match side {
                DockSide::Left => button.left() - header.left(),
                DockSide::Right => header.right() - button.right(),
            };
            assert_eq!(inset, px(leading_padding_or_edge(side)), "{side:?}");
            assert_eq!(
                button.left() < mark.left(),
                side == DockSide::Left,
                "{side:?}: {button:?} against {mark:?}"
            );
        }
    }

    fn leading_padding_or_edge(side: DockSide) -> f32 {
        match side {
            DockSide::Left => leading_padding(side, 0.0, false),
            DockSide::Right => 8.0,
        }
    }

    #[test]
    fn only_a_left_dock_leaves_room_for_the_traffic_lights() {
        let cases = [
            (DockSide::Left, 0.0, TRAFFIC_LIGHT_INSET),
            (DockSide::Left, 1.0, 8.0),
            (DockSide::Right, 0.0, 8.0),
            (DockSide::Right, 1.0, 8.0),
        ];
        for (side, taken, padding) in cases {
            assert_eq!(
                leading_padding(side, taken, false),
                padding,
                "{side:?} {taken}"
            );
            assert_eq!(leading_padding(side, taken, true), 8.0, "{side:?} {taken}");
        }
    }

    #[gpui::test]
    fn full_screen_gives_the_traffic_light_room_back_until_it_is_left(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        for wanted in [EDGE, TRAFFIC_LIGHT_INSET] {
            cx.update(|window, _| window.toggle_fullscreen());
            cx.run_until_parked();
            assert_eq!(lead(cx), wanted);
        }
    }

    #[gpui::test]
    fn clicking_another_spaces_mark_selects_it(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        assert!(
            cx.debug_bounds("space-quick-inv").is_none(),
            "not the current one"
        );
        let mark = bounds(cx, "space-quick-website");
        cx.simulate_click(mark.center(), Modifiers::none());
        cx.run_until_parked();
        let picked = Command::SelectProject(ProjectId::from("website"));
        assert_eq!(recorder.sent(), vec![picked]);
    }

    fn lead(cx: &mut VisualTestContext) -> f32 {
        f32::from(bounds(cx, "space-button").left() - bounds(cx, "sidebar-header").left())
    }

    fn outer_padding(
        side: DockSide,
        cx: &mut VisualTestContext,
    ) -> f32 {
        let header = bounds(cx, "sidebar-header");
        let button = bounds(cx, "space-button");
        f32::from(match side {
            DockSide::Left => button.left() - header.left(),
            DockSide::Right => header.right() - button.right(),
        })
    }

    #[gpui::test]
    fn only_the_left_dock_gives_up_the_traffic_light_room_in_the_view(cx: &mut TestAppContext) {
        for side in [DockSide::Left, DockSide::Right] {
            let (_, sidebar, cx) = open(&mut *cx, DemoShell::rich());
            cx.update(|_, cx| cx.set_global(Motion::reduced()));
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let closed = outer_padding(side, cx);
            press(cx, "space-button");
            assert_eq!(outer_padding(side, cx), EDGE, "{side:?}");
            press(cx, "space-button");
            assert_eq!(outer_padding(side, cx), closed, "{side:?}");
        }
    }

    struct Moving<'a> {
        sidebar: Entity<Sidebar>,
        time: Rc<Cell<Instant>>,
        cx: &'a mut VisualTestContext,
        furthest: f32,
    }

    impl<'a> Moving<'a> {
        fn on(cx: &'a mut TestAppContext) -> Self {
            let (_, sidebar, cx) = open(cx, DemoShell::rich());
            let time = Rc::new(Cell::new(Instant::now()));
            let read = Rc::clone(&time);
            sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
            sidebar.update(cx, |this, _| this.peek = Peek::new(Rc::clone(&this.clock)));
            sidebar.update_in(cx, |_, window, _| window.activate_window());
            cx.run_until_parked();
            Self {
                sidebar,
                time,
                cx,
                furthest: 0.0,
            }
        }

        fn follows(&mut self) -> f32 {
            let shift = f32::from(bounds(self.cx, "sidebar-header").left());
            let taken = (shift / RAIL).min(1.0);
            let wanted = TRAFFIC_LIGHT_INSET + (EDGE - TRAFFIC_LIGHT_INSET) * taken;
            let seen = lead(self.cx);
            assert!(
                (seen - wanted).abs() <= SNAP,
                "{seen} for {wanted} at {shift}"
            );
            let button = f32::from(bounds(self.cx, "space-button").left());
            assert!(button >= TRAFFIC_LIGHT_INSET - SNAP, "{button} at {shift}");
            self.furthest = self.furthest.max(shift);
            shift
        }

        fn scroll(
            &mut self,
            touch_phase: TouchPhase,
            (dx, dy): (f32, f32),
        ) -> f32 {
            self.time.set(self.time.get() + FRAME);
            self.cx.simulate_event(ScrollEvent {
                position: point(px(200.0), px(300.0)),
                delta: ScrollDelta::Pixels(point(px(dx), px(dy))),
                touch_phase,
                ..ScrollEvent::default()
            });
            self.cx.run_until_parked();
            self.follows()
        }

        fn frame(&mut self) -> f32 {
            self.time.set(self.time.get() + FRAME);
            self.sidebar.update(self.cx, |_, cx| cx.notify());
            self.cx.run_until_parked();
            self.follows()
        }

        fn settle(&mut self) -> f32 {
            let drawn = std::iter::repeat_with(|| self.frame()).take(FRAMES);
            drawn.count();
            self.follows()
        }
    }

    #[gpui::test]
    fn the_traffic_light_room_goes_with_the_view_wherever_it_is_drawn(cx: &mut TestAppContext) {
        let mut moving = Moving::on(cx);
        moving.scroll(TouchPhase::Started, (0.0, 0.0));
        assert_eq!(moving.scroll(TouchPhase::Moved, (0.0, 50.0)), 22.0);
        assert_eq!(moving.scroll(TouchPhase::Moved, (0.0, 75.0)), 55.0);
        moving.scroll(TouchPhase::Ended, (0.0, 0.0));
        assert_eq!(moving.settle(), RAIL);
        moving.scroll(TouchPhase::Started, (0.0, 0.0));
        assert_eq!(moving.scroll(TouchPhase::Moved, (-125.0, 0.0)), 55.0);
        moving.scroll(TouchPhase::Ended, (0.0, 0.0));
        assert_eq!(moving.settle(), 0.0);
        moving.furthest = 0.0;
        press(moving.cx, "space-button");
        assert_eq!(moving.settle(), RAIL);
        assert!(moving.furthest > RAIL, "overshot: {}", moving.furthest);
        press(moving.cx, "space-button");
        assert_eq!(moving.settle(), 0.0);
    }

    #[gpui::test]
    fn a_peek_at_a_view_still_leaving_keeps_the_traffic_light_room(cx: &mut TestAppContext) {
        let mut moving = Moving::on(cx);
        press(moving.cx, "space-button");
        moving.settle();
        moving.sidebar.update_in(moving.cx, Sidebar::toggle);
        moving.sidebar.update(moving.cx, Sidebar::begin_peek);
        moving.time.set(moving.time.get() + FRAME);
        moving.sidebar.update(moving.cx, |_, cx| cx.notify());
        moving.cx.run_until_parked();
        let leaving = moving.sidebar.read_with(moving.cx, |this, _| {
            this.overview_shares().is_some_and(|shares| shares.0 > 0.5)
        });
        assert!(leaving, "the view is still on its way out");
        assert!(moving.cx.debug_bounds("sidebar-peek-card").is_some());
        assert_eq!(lead(moving.cx), TRAFFIC_LIGHT_INSET);
    }
}
