use gpui::{
    Bounds, CursorStyle, Decorations, Div, HitboxBehavior, InteractiveElement as _, MouseButton,
    ParentElement as _, Pixels, Point, ResizeEdge, Size, Styled as _, Window, canvas, div, point,
    px,
};
use ui::{Surface, Theme};

const SHADOW: Pixels = px(10.0);
const ROUNDING: Pixels = px(10.0);

pub(super) fn content_origin(window: &Window) -> Point<Pixels> {
    match window.window_decorations() {
        Decorations::Client { .. } => point(SHADOW, SHADOW),
        Decorations::Server => Point::default(),
    }
}

pub(in crate::shell::shell_view::pips) fn framed(
    content: Div,
    window: &mut Window,
    cx: &gpui::App,
) -> Div {
    if let Decorations::Server = window.window_decorations() {
        return content;
    }
    window.set_client_inset(SHADOW);
    let edge = Theme::of(window, cx).palette(Surface::Window).border();
    let content = content
        .overflow_hidden()
        .rounded(ROUNDING)
        .border_1()
        .border_color(edge)
        .shadow_lg();
    div()
        .size_full()
        .p(SHADOW)
        .child(
            canvas(
                |_, window, _| ring_hitbox(window),
                |_, hitbox, window, _| point_cursor(&hitbox, window),
            )
            .size_full()
            .absolute(),
        )
        .on_mouse_move(|_, window, _| window.refresh())
        .on_mouse_down(MouseButton::Left, |event, window, _| {
            resize_from(event.position, window);
        })
        .child(content)
}

fn resize_from(
    at: Point<Pixels>,
    window: &mut Window,
) {
    if let Some(edge) = edge_at(at, size_of(window)) {
        window.start_window_resize(edge);
    }
}

fn size_of(window: &Window) -> Size<Pixels> {
    window.window_bounds().get_bounds().size
}

fn ring_hitbox(window: &mut Window) -> gpui::Hitbox {
    let whole = Bounds::new(Point::default(), size_of(window));
    window.insert_hitbox(whole, HitboxBehavior::Normal)
}

fn point_cursor(
    hitbox: &gpui::Hitbox,
    window: &mut Window,
) {
    if let Some(edge) = edge_at(window.mouse_position(), size_of(window)) {
        window.set_cursor_style(cursor_for(edge), hitbox);
    }
}

const fn cursor_for(edge: ResizeEdge) -> CursorStyle {
    match edge {
        ResizeEdge::Top | ResizeEdge::Bottom => CursorStyle::ResizeUpDown,
        ResizeEdge::Left | ResizeEdge::Right => CursorStyle::ResizeLeftRight,
        ResizeEdge::TopLeft | ResizeEdge::BottomRight => CursorStyle::ResizeUpLeftDownRight,
        ResizeEdge::TopRight | ResizeEdge::BottomLeft => CursorStyle::ResizeUpRightDownLeft,
    }
}

fn edge_at(
    at: Point<Pixels>,
    size: Size<Pixels>,
) -> Option<ResizeEdge> {
    let top = at.y < SHADOW;
    let bottom = at.y > size.height - SHADOW;
    let left = at.x < SHADOW;
    let right = at.x > size.width - SHADOW;
    match (top, bottom, left, right) {
        (true, _, true, _) => Some(ResizeEdge::TopLeft),
        (true, _, _, true) => Some(ResizeEdge::TopRight),
        (_, true, true, _) => Some(ResizeEdge::BottomLeft),
        (_, true, _, true) => Some(ResizeEdge::BottomRight),
        (true, ..) => Some(ResizeEdge::Top),
        (_, true, ..) => Some(ResizeEdge::Bottom),
        (_, _, true, _) => Some(ResizeEdge::Left),
        (_, _, _, true) => Some(ResizeEdge::Right),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use gpui::size;

    use super::*;

    #[test]
    fn the_ring_outside_the_frame_resizes_from_the_edge_or_corner_under_the_pointer() {
        let window = size(px(500.0), px(400.0));
        let cases = [
            ((2.0, 2.0), Some(ResizeEdge::TopLeft)),
            ((498.0, 3.0), Some(ResizeEdge::TopRight)),
            ((1.0, 399.0), Some(ResizeEdge::BottomLeft)),
            ((499.0, 395.0), Some(ResizeEdge::BottomRight)),
            ((250.0, 4.0), Some(ResizeEdge::Top)),
            ((250.0, 396.0), Some(ResizeEdge::Bottom)),
            ((5.0, 200.0), Some(ResizeEdge::Left)),
            ((495.0, 200.0), Some(ResizeEdge::Right)),
            ((250.0, 200.0), None),
            ((10.0, 10.0), None),
        ];
        for ((x, y), edge) in cases {
            assert_eq!(edge_at(point(px(x), px(y)), window), edge, "{x},{y}");
        }
    }
}
