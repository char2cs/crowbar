use serde::{Deserialize, Serialize};

use crate::shape::color::Color;
use crate::shape::frame::Frame;

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct RunningPlace {
    pub page: Frame,
    pub clip: Frame,
    pub round: (f32, f32),
    pub opacity: f32,
    pub come: f32,
    pub veil: Color,
}
