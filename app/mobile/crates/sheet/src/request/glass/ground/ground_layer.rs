use serde::{Deserialize, Serialize};

use crate::request::glass::ground::grain::Grain;
use crate::request::glass::ground::ground_fill::GroundFill;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct GroundLayer {
    pub fill: GroundFill,
    pub grain: Option<Grain>,
}
