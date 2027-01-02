use serde::{Deserialize, Serialize};

use crate::part::choice::Choice;
use crate::shape::color::Color;
use crate::sheet::theme::amount::Amount;
use crate::sheet::theme::dot::Dot;
use crate::sheet::theme::theme_step::ThemeStep;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Colors {
    pub dots: Vec<Dot>,
    pub strength: Amount,
    pub textures: Vec<Choice>,
    pub texture: Option<String>,
    pub depth: Amount,
    pub swatches: Vec<Color>,
    pub steps: Vec<ThemeStep>,
}
