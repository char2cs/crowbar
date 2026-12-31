use serde::{Deserialize, Serialize};

use crate::shape::color::Color;
use crate::shape::frame::Frame;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Note {
    pub id: String,
    pub color: Option<Color>,
    pub title: Option<String>,
    pub text: String,
    pub area: Frame,
}
