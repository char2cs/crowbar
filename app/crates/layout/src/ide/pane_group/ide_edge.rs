use crate::ide::pane_group::PaneGroup;
use crate::ide::pane_group::narrow::Narrow;
use crate::ide::presentation::Presentation;
use crate::ide::presentation::sidebar_side::SidebarSide;
use crate::ide::swipe::track::stop::ide_stop::{COVER_BELOW, IdeStop};
use crate::layout::tree::edge::Edge;
use crate::layout::tree::geometry::rect::Rect;

impl PaneGroup {
    #[must_use]
    pub fn ide_edge_in(
        &self,
        area: Rect,
        side: SidebarSide,
    ) -> Edge {
        let kept = self.peeked.or(self.ide_edge);
        kept.unwrap_or_else(|| self.unkept_edge(area, side))
    }

    fn unkept_edge(
        &self,
        area: Rect,
        side: SidebarSide,
    ) -> Edge {
        let usual = default_edge(area, side);
        let is_cramped = !IdeStop::can_dock(usual, area);
        let asked = self.narrow.filter(|_| is_cramped);
        asked.map_or(usual, |Narrow::Below| Edge::Bottom)
    }

    #[must_use]
    pub fn ide_stop_in(
        &self,
        area: Rect,
        side: SidebarSide,
    ) -> Option<IdeStop> {
        self.chat()?;
        let shown = Presentation::of(self, area, side);
        let edge = self.ide_edge_in(area, side);
        Some(match (shown.card, shown.chat) {
            (None, _) => IdeStop::Closed(edge),
            (Some(_), None) => IdeStop::Full,
            (Some(_), Some(_)) => IdeStop::Dock(edge),
        })
    }
}

fn default_edge(
    area: Rect,
    side: SidebarSide,
) -> Edge {
    let wide = area.width >= COVER_BELOW;
    if wide && area.height > area.width {
        return Edge::Bottom;
    }
    match side {
        SidebarSide::Left => Edge::Right,
        SidebarSide::Right => Edge::Left,
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;
    use crate::ide::pane_group::ide_spread::IdeSpread;

    #[test]
    fn a_default_edge_is_bottom_in_a_tall_wide_pane_else_opposite_the_sidebar() {
        let cases = [
            ((700.0, 701.0), SidebarSide::Left, None, Edge::Bottom),
            ((700.0, 700.0), SidebarSide::Left, None, Edge::Right),
            ((699.0, 900.0), SidebarSide::Right, None, Edge::Left),
            ((1200.0, 800.0), SidebarSide::Right, None, Edge::Left),
            (
                (700.0, 900.0),
                SidebarSide::Left,
                Some(Edge::Top),
                Edge::Top,
            ),
        ];
        for (size, side, stored, expected) in cases {
            let edge = edge_of(size, side, stored);
            assert_eq!(edge, expected, "{size:?} {side:?} {stored:?}");
        }
    }

    fn area(width: f32) -> Rect {
        Rect {
            x: 0.0,
            y: 0.0,
            width,
            height: 400.0,
        }
    }

    fn chatting(open: Option<IdeSpread>) -> PaneGroup {
        PaneGroup {
            chat: Some(PaneId::new("c").unwrap()),
            editor_open: open.is_some(),
            spread: open.unwrap_or(IdeSpread::Beside),
            ..PaneGroup::single(PaneId::new("t").unwrap())
        }
    }

    #[test]
    fn a_chat_s_ide_stands_closed_docked_or_full_as_the_pane_shows_it() {
        use IdeStop::{Closed, Dock, Full};
        let cases = [
            ((1200.0, None), Some(Closed(Edge::Right))),
            ((1200.0, Some(IdeSpread::Beside)), Some(Dock(Edge::Right))),
            ((1200.0, Some(IdeSpread::Cover)), Some(Full)),
            ((600.0, Some(IdeSpread::Beside)), Some(Full)),
        ];
        for ((width, open), expected) in cases {
            let group = chatting(open);
            let stop = group.ide_stop_in(area(width), SidebarSide::Left);
            assert_eq!(stop, expected, "{width} {open:?}");
        }
        let alone = PaneGroup::single(PaneId::new("s").unwrap());
        let stop = alone.ide_stop_in(area(900.0), SidebarSide::Left);
        assert_eq!(stop, None, "no chat");
    }

    fn edge_of(
        (width, height): (f32, f32),
        side: SidebarSide,
        stored: Option<Edge>,
    ) -> Edge {
        let area = Rect {
            x: 0.0,
            y: 0.0,
            width,
            height,
        };
        let group = PaneGroup {
            ide_edge: stored,
            ..PaneGroup::single(PaneId::new("s").unwrap())
        };
        group.ide_edge_in(area, side)
    }

    fn asking(
        narrow: Option<Narrow>,
        ide_edge: Option<Edge>,
    ) -> PaneGroup {
        PaneGroup {
            narrow,
            ide_edge,
            ..chatting(None)
        }
    }

    #[test]
    fn a_narrow_pane_puts_its_ide_below_when_asked_unless_one_was_dragged() {
        let below = Some(Narrow::Below);
        let cases = [
            ("narrow", below, None, 699.0, Edge::Bottom),
            ("wide", below, None, 700.0, Edge::Right),
            ("narrow and unasked", None, None, 699.0, Edge::Right),
            ("dragged", below, Some(Edge::Left), 699.0, Edge::Left),
        ];
        for (name, narrow, ide_edge, width, expected) in cases {
            let group = asking(narrow, ide_edge);
            let found = group.ide_edge_in(area(width), SidebarSide::Left);
            assert_eq!(found, expected, "{name}");
        }
    }
}
