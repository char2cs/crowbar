use crate::ide::pane_group::PaneGroup;
use crate::ide::presentation::sidebar_side::SidebarSide;
use crate::ide::swipe::track::ide_stop::COVER_BELOW;
use crate::tree::edge::Edge;
use crate::tree::geometry::rect::Rect;

impl PaneGroup {
    #[must_use]
    pub fn ide_edge_in(
        &self,
        area: Rect,
        side: SidebarSide,
    ) -> Edge {
        self.ide_edge.unwrap_or_else(|| default_edge(area, side))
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
}
