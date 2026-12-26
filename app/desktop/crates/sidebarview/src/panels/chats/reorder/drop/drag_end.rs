use gpui::{
    AnyElement, App, Context, DispatchPhase, DragMoveEvent, Entity, IntoElement, MouseButton,
    MouseMoveEvent, MouseUpEvent, Pixels, Point, Styled, Window, canvas,
};
use ui::DraggedRow;

use crate::sidebar::Sidebar;

fn listen_for_release(
    sidebar: &Entity<Sidebar>,
    window: &mut Window,
) {
    let sidebar = sidebar.clone();
    window.on_mouse_event(move |event: &MouseUpEvent, phase, _, cx: &mut App| {
        release_after_dispatch(&sidebar, (event.button, phase), cx);
    });
}

fn release_after_dispatch(
    sidebar: &Entity<Sidebar>,
    (button, phase): (MouseButton, DispatchPhase),
    cx: &mut App,
) {
    if phase != DispatchPhase::Capture || button != MouseButton::Left {
        return;
    }
    let sidebar = sidebar.clone();
    cx.defer(move |cx| sidebar.update(cx, Sidebar::release_pointer));
}

impl Sidebar {
    pub(crate) fn release_listener(cx: &Context<'_, Self>) -> AnyElement {
        let sidebar = cx.entity();
        canvas(
            |_, _, _| {},
            move |_, (), window, _| listen_for_release(&sidebar, window),
        )
        .absolute()
        .size_0()
        .into_any_element()
    }

    pub(crate) fn track_pointer(
        &mut self,
        event: &MouseMoveEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.move_resize(event, cx);
        self.track_drag_buttons(event, window, cx);
        self.track_peek(event.position, window, cx);
    }

    fn track_drag_buttons(
        &mut self,
        event: &MouseMoveEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let pressed = self.drag.press.is_some() || self.file_drag.is_live();
        if event.pressed_button.is_none() && pressed {
            self.cancel_drag(window, cx);
        }
    }

    pub(crate) fn leave_tree(
        &mut self,
        event: &DragMoveEvent<DraggedRow>,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.tree_holds(event.event.position) {
            self.aim_hint(None, cx);
        }
    }

    pub(crate) fn tree_holds(
        &mut self,
        at: Point<Pixels>,
    ) -> bool {
        let active = self.data.active_project();
        active.is_some_and(|project| self.scrolls.of_space(&project).bounds().contains(&at))
    }

    pub fn cancel_drag(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        cx.stop_active_drag(window);
        self.end_drag(cx);
        self.end_file_drag(cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, Bounds, InteractiveElement as _, Styled as _, point, px, size};
    use sidebar::{DropMode, RowId};

    use crate::sidebar::{DragPoint, DragPress};
    use crate::test_support::open_over;
    use crate::test_support::prelude::*;

    fn lifted(
        sidebar: &gpui::Entity<crate::sidebar::Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) {
        let press = DragPress {
            row: RowId::from("working"),
            at: point(px(0.0), px(200.0)),
        };
        let over = DragPoint {
            subject: RowId::from("working"),
            target: RowId::from("folder"),
            bounds: Bounds::new(point(px(0.0), px(200.0)), size(px(200.0), px(36.0))),
            at: point(px(20.0), px(218.0)),
        };
        sidebar.update(cx, |this, cx| {
            this.press_row(press);
            this.drag_over(&over, cx);
        });
    }

    fn still_lifted(
        sidebar: &gpui::Entity<crate::sidebar::Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> bool {
        sidebar.read_with(cx, |this, _| this.drag.lifted.is_some())
    }

    #[gpui::test]
    fn a_move_with_no_button_held_ends_the_drag_and_a_held_one_keeps_it(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        lifted(&sidebar, cx);
        let moved = |held| gpui::MouseMoveEvent {
            position: point(px(20.0), px(30.0)),
            pressed_button: held,
            modifiers: gpui::Modifiers::default(),
        };
        sidebar.update_in(cx, |this, window, cx| {
            this.track_drag_buttons(&moved(Some(gpui::MouseButton::Left)), window, cx);
        });
        assert!(still_lifted(&sidebar, cx), "held");
        sidebar.update_in(cx, |this, window, cx| {
            this.track_drag_buttons(&moved(None), window, cx);
        });
        assert!(!still_lifted(&sidebar, cx), "released outside");
        assert_eq!(recorder.sent(), vec![], "nothing dropped");
    }

    struct Claims;

    impl gpui::Render for Claims {
        fn render(
            &mut self,
            _: &mut gpui::Window,
            _: &mut gpui::Context<'_, Self>,
        ) -> impl gpui::IntoElement {
            gpui::div()
                .size_full()
                .on_mouse_up(gpui::MouseButton::Left, |_, _, cx| cx.stop_propagation())
        }
    }

    #[gpui::test]
    fn a_release_that_the_content_claims_still_ends_the_drag(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) =
            open_over(cx, DemoShell::rich(), |cx| cx.new(|_| Claims).into());
        lifted(&sidebar, cx);
        cx.simulate_mouse_up(
            point(px(900.0), px(400.0)),
            gpui::MouseButton::Left,
            gpui::Modifiers::none(),
        );
        cx.run_until_parked();
        assert!(!still_lifted(&sidebar, cx), "released over the content");
        let line = sidebar.read_with(cx, |this, _| this.line_target());
        assert!(line.is_none(), "{line:?}");
        assert_eq!(recorder.sent(), vec![], "nothing dropped on a row");
    }

    #[gpui::test]
    fn a_release_on_a_row_still_reaches_the_row_before_the_drag_ends(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let row =
            |name: &str| sidebar.read_with(cx, |this, _| this.row_bounds.of(&RowId::from(name)));
        let from = row("chat").expect("the dragged row").center();
        let onto = row("folder").expect("the target row").center();
        let none = gpui::Modifiers::none();
        cx.simulate_mouse_down(from, gpui::MouseButton::Left, none);
        for _ in 0..2 {
            cx.simulate_mouse_move(onto, gpui::MouseButton::Left, none);
        }
        cx.simulate_mouse_up(onto, gpui::MouseButton::Left, none);
        let dropped = Command::Drop {
            row: RowId::from("chat"),
            target: RowId::from("folder"),
            mode: DropMode::Into,
        };
        assert_eq!(recorder.sent(), vec![dropped]);
        assert!(!still_lifted(&sidebar, cx));
    }

    #[gpui::test]
    fn a_release_below_an_open_row_lands_as_its_first_child(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let row =
            |name: &str| sidebar.read_with(cx, |this, _| this.row_bounds.of(&RowId::from(name)));
        let from = row("chat").expect("the dragged row").center();
        let parent = row("folder").expect("the open row");
        let low = point(parent.center().x, parent.bottom() - px(2.0));
        let none = gpui::Modifiers::none();
        cx.simulate_mouse_down(from, gpui::MouseButton::Left, none);
        for _ in 0..2 {
            cx.simulate_mouse_move(low, gpui::MouseButton::Left, none);
        }
        cx.simulate_mouse_up(low, gpui::MouseButton::Left, none);
        let dropped = Command::Drop {
            row: RowId::from("chat"),
            target: RowId::from("child"),
            mode: DropMode::Before,
        };
        assert_eq!(recorder.sent(), vec![dropped]);
    }

    #[gpui::test]
    fn losing_window_focus_ends_the_drag(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        lifted(&sidebar, cx);
        sidebar.update_in(cx, crate::sidebar::Sidebar::cancel_drag);
        assert!(!still_lifted(&sidebar, cx));
        assert_eq!(recorder.sent(), vec![]);
    }

    fn is_bar(
        quad: &gpui::Quad,
        (color, thick): (gpui::Hsla, f32),
    ) -> bool {
        let flat = (quad.bounds.size.height.as_f32() - thick).abs() < f32::EPSILON;
        flat && quad.background.as_solid() == Some(color)
    }

    fn line_painted(cx: &mut gpui::VisualTestContext) -> bool {
        cx.run_until_parked();
        cx.update(|window, cx| {
            let chrome = ui::Theme::of(window, cx).palette(ui::Surface::Chrome);
            let bar = (chrome.sidebar_drop_line(), 2.0 * window.scale_factor());
            window.painted_quads().iter().any(|quad| is_bar(quad, bar))
        })
    }

    #[gpui::test]
    fn the_insertion_line_goes_once_a_held_row_leaves_the_tree(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let row =
            |name: &str| sidebar.read_with(cx, |this, _| this.row_bounds.of(&RowId::from(name)));
        let from = row("chat").expect("the dragged row").center();
        let onto = row("folder").expect("the target row");
        let between = point(onto.center().x, onto.top() + px(2.0));
        let strip = point(px(700.0), px(21.0));
        let above_the_tree = point(onto.center().x, px(2.0));
        let none = gpui::Modifiers::none();
        let held = Some(gpui::MouseButton::Left);
        cx.simulate_mouse_down(from, gpui::MouseButton::Left, none);
        for away in [strip, above_the_tree] {
            cx.simulate_mouse_move(between, held, none);
            cx.simulate_mouse_move(between, held, none);
            assert!(line_painted(cx), "over the tree");
            cx.simulate_mouse_move(away, held, none);
            assert!(!line_painted(cx), "at {away:?}");
        }
        cx.simulate_mouse_up(strip, gpui::MouseButton::Left, none);
        assert_eq!(recorder.sent(), vec![], "nothing dropped");
    }
}
