use std::rc::Rc;

use gpui::{App, Div, InteractiveElement as _, MouseButton, Styled as _, Window, div};

pub type TabAction = Rc<dyn Fn(&mut Window, &mut App)>;

pub(crate) fn spacer(
    drag: Option<TabAction>,
    tabs: usize,
) -> Option<Div> {
    let room = div().flex_1().h_full();
    match drag {
        Some(drag) => {
            Some(room.on_mouse_down(MouseButton::Left, move |_, window, cx| drag(window, cx)))
        },
        None => (tabs == 0).then_some(room),
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Modifiers, TestAppContext, px};

    #[gpui::test]
    fn a_strip_in_the_window_corner_leaves_the_button_room_and_drags_the_window_from_empty_room(
        cx: &mut TestAppContext
    ) {
        let drags = Rc::new(std::cell::Cell::new(0));
        let cx = crate::test_support::strip_host::opened_in_corner(
            cx,
            (2, 800.0),
            (38.0, Rc::clone(&drags)),
        );
        let mut of = |part| cx.debug_bounds(part).unwrap_or_default();
        let (first, add, split) = (
            of("strip-tab-frame-t0"),
            of("row-button-add-t0"),
            of("row-button-split-t0"),
        );
        assert!(first.left() >= px(38.0), "{first:?} clears the button");
        let mut pressed = |at: gpui::Point<gpui::Pixels>| {
            cx.simulate_mouse_down(at, gpui::MouseButton::Left, Modifiers::none());
            cx.simulate_mouse_up(at, gpui::MouseButton::Left, Modifiers::none());
            cx.run_until_parked();
            drags.get()
        };
        let past_the_tabs = gpui::point((add.right() + split.left()) / 2.0, add.center().y);
        let presses = [
            pressed(first.center()),
            pressed(add.center()),
            pressed(past_the_tabs),
        ];
        assert_eq!(presses, [0, 0, 1], "only empty room drags");
    }
}
