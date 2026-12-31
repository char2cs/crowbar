use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct WishAnchor {
    pub x: f64,
    pub y: f64,
    pub width: f64,
    pub height: f64,
}
