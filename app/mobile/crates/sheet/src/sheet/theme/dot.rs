use serde::{Deserialize, Serialize};

use crate::shape::color::Color;
use crate::shape::point::Point;

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct Dot {
    pub at: Point,
    pub color: Color,
}
