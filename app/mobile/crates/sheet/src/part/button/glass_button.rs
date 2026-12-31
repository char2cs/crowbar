use serde::{Deserialize, Serialize};

use crate::part::button::face::Face;
use crate::shape::frame::Frame;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct GlassButton {
    pub spot: String,
    pub frame: Frame,
    #[serde(flatten)]
    pub face: Face,
}
