use crate::layout::tree::axis::Axis;
use crate::layout::tree::edge::Edge;
use crate::layout::tree::geometry::rect::Rect;

pub const COVER_BELOW: f32 = 700.0;
pub(crate) const DOCK_LEVEL_FROM: f32 = 500.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum IdeStop {
    Closed(Edge),
    Dock(Edge),
    Full,
}

impl IdeStop {
    #[must_use]
    pub fn edge(self) -> Option<Edge> {
        match self {
            Self::Closed(edge) | Self::Dock(edge) => Some(edge),
            Self::Full => None,
        }
    }

    #[must_use]
    pub fn can_dock(
        edge: Edge,
        area: Rect,
    ) -> bool {
        match edge.axis() {
            Axis::Horizontal => area.width >= COVER_BELOW,
            Axis::Vertical => area.height >= DOCK_LEVEL_FROM,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_side_needs_700_across_and_top_or_bottom_need_500_down() {
        let cases = [
            (Edge::Left, (700.0, 100.0), true),
            (Edge::Right, (699.0, 900.0), false),
            (Edge::Top, (100.0, 500.0), true),
            (Edge::Bottom, (900.0, 499.0), false),
        ];
        for (edge, size, fits) in cases {
            let area = sized(size);
            assert_eq!(IdeStop::can_dock(edge, area), fits, "{edge:?} {area:?}");
        }
    }

    #[test]
    fn only_a_full_shell_names_no_edge() {
        let named = [IdeStop::Closed(Edge::Top), IdeStop::Dock(Edge::Left)];
        let edges = named.map(IdeStop::edge);
        assert_eq!(edges, [Some(Edge::Top), Some(Edge::Left)]);
        assert_eq!(IdeStop::Full.edge(), None);
    }

    fn sized((width, height): (f32, f32)) -> Rect {
        Rect {
            x: 0.0,
            y: 0.0,
            width,
            height,
        }
    }
}
