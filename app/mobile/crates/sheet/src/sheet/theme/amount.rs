use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct Amount {
    pub value: f32,
    pub least: f32,
    pub most: f32,
    pub step: f32,
}
