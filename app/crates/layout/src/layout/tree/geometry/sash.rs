use crate::layout::tree::axis::Axis;
use crate::layout::tree::geometry::rect::Rect;
use crate::layout::tree::half::Half;

#[derive(Debug, Clone, PartialEq)]
pub struct Sash {
    pub path: Vec<Half>,
    pub axis: Axis,
    pub rect: Rect,
}
