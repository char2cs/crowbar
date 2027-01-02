use serde::{Deserialize, Serialize};

use crate::shape::color::Color;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum GroundFill {
    Solid { color: Color },
    Wash { png: String },
}
