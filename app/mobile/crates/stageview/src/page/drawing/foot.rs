use gpui::Pixels;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub enum Foot {
    #[default]
    AtTheEdge,
    AboveTheEdge,
}

impl Foot {
    pub(crate) fn room(
        self,
        keyboard: Pixels,
        edge: Pixels,
    ) -> Pixels {
        match self {
            Self::AtTheEdge => keyboard,
            Self::AboveTheEdge => keyboard.max(edge),
        }
    }

    pub(crate) fn rise(
        self,
        (from, to): (Pixels, Pixels),
        edge: Pixels,
    ) -> Pixels {
        self.room(to, edge) - self.room(from, edge)
    }
}

#[cfg(test)]
mod tests {
    use gpui::px;

    use super::*;

    const EDGE: Pixels = px(34.0);

    #[test]
    fn a_keyboard_covers_the_edge_so_only_the_higher_of_both_is_kept_free() {
        let cases = [
            (Foot::AtTheEdge, 0.0, 0.0),
            (Foot::AtTheEdge, 308.0, 308.0),
            (Foot::AboveTheEdge, 0.0, 34.0),
            (Foot::AboveTheEdge, 20.0, 34.0),
            (Foot::AboveTheEdge, 308.0, 308.0),
        ];
        for (foot, keyboard, room) in cases {
            assert_eq!(foot.room(px(keyboard), EDGE), px(room), "{foot:?}");
        }
    }

    #[test]
    fn a_page_moves_only_by_what_its_room_changes() {
        let cases = [
            (Foot::AtTheEdge, (0.0, 308.0), 308.0),
            (Foot::AboveTheEdge, (0.0, 308.0), 274.0),
            (Foot::AboveTheEdge, (308.0, 360.0), 52.0),
            (Foot::AboveTheEdge, (308.0, 0.0), -274.0),
        ];
        for (foot, (from, to), by) in cases {
            assert_eq!(foot.rise((px(from), px(to)), EDGE), px(by), "{foot:?}");
        }
    }
}
