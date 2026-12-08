use gpui::{
    App, Div, InteractiveElement as _, MouseButton, MouseDownEvent, Styled as _, Window, div, px,
};

const fn zooms(clicks: usize) -> bool {
    clicks >= 2
}

// PLATFORM: macos the app owns its title bar, so AppKit moves and zooms nothing by itself.
pub fn drag_window(
    event: &MouseDownEvent,
    window: &mut Window,
    _: &mut App,
) {
    if zooms(event.click_count) {
        window.zoom_window();
        return;
    }
    window.start_window_move();
}

fn strip(height: f32) -> Div {
    div()
        .debug_selector(|| "window-grip".into())
        .absolute()
        .top_0()
        .left_0()
        .right_0()
        .h(px(height))
}

pub fn window_drag_strip(height: f32) -> Div {
    strip(height).on_mouse_down(MouseButton::Left, drag_window)
}

pub fn window_move_strip(height: f32) -> Div {
    strip(height).on_mouse_down(MouseButton::Left, |_, window, _| window.start_window_move())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn one_press_moves_the_window_and_a_second_zooms_it() {
        assert!(!zooms(1));
        assert!(zooms(2) && zooms(3));
    }
}
