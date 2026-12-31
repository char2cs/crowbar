use gpui::{Bounds, HitboxBehavior, Hsla, Pixels, Point, Window};
use gpui_kit::base::{SelectionEdge, TouchHandle};

pub(super) struct Grip {
    pub(super) edge: SelectionEdge,
    caret: Bounds<Pixels>,
    area: Bounds<Pixels>,
}

impl Grip {
    pub(super) fn at(
        edge: SelectionEdge,
        caret: Bounds<Pixels>,
        window: &mut Window,
    ) -> Self {
        let area = TouchHandle::hit_bounds(edge, caret);
        window.insert_hitbox(area, HitboxBehavior::BlockMouse);
        Self { edge, caret, area }
    }

    pub(super) fn holds(
        &self,
        finger: Point<Pixels>,
    ) -> bool {
        self.area.contains(&finger)
    }

    pub(super) fn draw(
        &self,
        color: Hsla,
        window: &mut Window,
    ) {
        TouchHandle::paint(self.edge, self.caret, color, window);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_finger_away_from_a_handle_leaves_the_selection(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("words.txt", "one two three");
        screen.open_path("words.txt");
        screen.hold_word("one");
        screen.drag_from_below(200.0, "three");
        assert_eq!(screen.selected_text(), "one");
    }
}
