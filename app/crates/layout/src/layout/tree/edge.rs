use serde::{Deserialize, Serialize};

use crate::layout::tree::axis::Axis;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Edge {
    Left,
    Right,
    Top,
    Bottom,
}

impl Edge {
    #[must_use]
    pub fn axis(self) -> Axis {
        match self {
            Self::Left | Self::Right => Axis::Horizontal,
            Self::Top | Self::Bottom => Axis::Vertical,
        }
    }

    #[must_use]
    pub fn opposite(self) -> Self {
        match self {
            Self::Left => Self::Right,
            Self::Right => Self::Left,
            Self::Top => Self::Bottom,
            Self::Bottom => Self::Top,
        }
    }

    #[must_use]
    pub fn new_pane_first(self) -> bool {
        matches!(self, Self::Left | Self::Top)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn edges_map_to_axis_and_order() {
        let cases = [
            (Edge::Left, Axis::Horizontal, true, Edge::Right),
            (Edge::Right, Axis::Horizontal, false, Edge::Left),
            (Edge::Top, Axis::Vertical, true, Edge::Bottom),
            (Edge::Bottom, Axis::Vertical, false, Edge::Top),
        ];
        for (edge, axis, first, across) in cases {
            assert_eq!(edge.axis(), axis, "{edge:?} axis");
            assert_eq!(edge.new_pane_first(), first, "{edge:?} order");
            assert_eq!(edge.opposite(), across, "{edge:?} across");
        }
    }
}
