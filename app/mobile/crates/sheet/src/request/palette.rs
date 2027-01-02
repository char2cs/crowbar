use serde::{Deserialize, Serialize};

use crate::shape::color::Color;

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Palette {
    pub surface: Color,
    pub raised: Color,
    pub text: Color,
    pub quiet: Color,
    pub accent: Color,
    pub on_accent: Color,
    pub danger: Color,
    pub waiting: Color,
    pub positive: Color,
    pub link: Color,
}
