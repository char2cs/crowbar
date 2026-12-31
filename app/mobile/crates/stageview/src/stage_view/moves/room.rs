use gpui::{Edges, Pixels, Window};
use stage::{Room, Sides};

pub(crate) fn room(
    safe: Edges<Pixels>,
    window: &Window,
) -> Room {
    let sides = Sides {
        left: safe.left.into(),
        right: safe.right.into(),
    };
    let width = window.viewport_size().width.into();
    Room { width, sides }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use stage::Page;

    use super::*;
    use crate::test_support::opened::{between, open};

    #[gpui::test]
    fn a_window_has_its_width_and_what_lies_beside_it(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(874.0)));
        for (left, right) in [(0.0, 0.0), (0.0, 84.0), (59.0, 59.0)] {
            let safe = between(left, right);
            let found = opened.window.update(|window, _| room(safe, window));
            let sides = Sides { left, right };
            assert_eq!((found.width, found.sides), (874.0, sides));
        }
    }
}
