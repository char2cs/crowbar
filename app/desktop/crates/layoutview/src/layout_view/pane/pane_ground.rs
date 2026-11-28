use gpui::{Div, Hsla, Styled as _, div, px};
use layout::Rect;

use crate::geometry::corners::Corners;

pub(crate) fn ground(
    (part, corners): (Rect, Corners),
    fill: Hsla,
) -> Div {
    div()
        .absolute()
        .left(px(part.x))
        .top(px(part.y))
        .w(px(part.width))
        .h(px(part.height))
        .rounded_tl(px(corners.top_left))
        .rounded_tr(px(corners.top_right))
        .rounded_bl(px(corners.bottom_left))
        .rounded_br(px(corners.bottom_right))
        .bg(fill)
}

pub(crate) fn within(
    part: Rect,
    hole: Rect,
) -> Rect {
    Rect {
        x: hole.x + part.x,
        y: hole.y + part.y,
        ..part
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_part_of_a_pane_is_placed_from_the_pane_s_origin() {
        let hole = Rect {
            x: 100.0,
            y: 50.0,
            width: 200.0,
            height: 200.0,
        };
        let part = Rect {
            x: 8.0,
            y: 42.0,
            width: 10.0,
            height: 10.0,
        };
        let placed = within(part, hole);
        assert_eq!((placed.x, placed.y, placed.width), (108.0, 92.0, 10.0));
    }
}
