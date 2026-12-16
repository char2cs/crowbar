use crate::tree::axis::Axis;
use crate::tree::geometry::rect::Rect;
use crate::tree::half::Half;

#[derive(Debug, Clone, PartialEq)]
pub struct Sash {
    pub path: Vec<Half>,
    pub axis: Axis,
    pub rect: Rect,
}
