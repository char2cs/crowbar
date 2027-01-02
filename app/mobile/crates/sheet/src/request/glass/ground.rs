pub(crate) mod grain;
pub(crate) mod ground_fill;
pub(crate) mod ground_layer;

use serde::{Deserialize, Serialize};

use crate::request::glass::ground::ground_layer::GroundLayer;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Ground {
    pub below: GroundLayer,
    pub above: Option<GroundLayer>,
}
