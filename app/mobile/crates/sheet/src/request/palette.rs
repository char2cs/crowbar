use serde::{Deserialize, Serialize};

use crate::shape::color::Color;

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct Palette {
    pub surface: Color,
    pub raised: Color,
    pub text: Color,
    pub quiet: Color,
    pub accent: Color,
    pub danger: Color,
}
