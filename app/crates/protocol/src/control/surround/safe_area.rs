use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, Default, PartialEq, Serialize, Deserialize)]
pub struct SafeArea {
    pub top: f32,
    pub left: f32,
    pub bottom: f32,
    pub right: f32,
}
