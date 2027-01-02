use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Grain {
    pub tile: String,
    pub scale: f32,
    pub opacity: f32,
}
