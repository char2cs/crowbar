use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct VisibleHeight {
    pub height: f32,
    pub duration: f32,
    pub keyboard: bool,
}
