use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, Default, PartialEq, Serialize, Deserialize)]
pub struct WindowHeader {
    pub inset: f32,
    pub height: f32,
    pub close: bool,
}
