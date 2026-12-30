use serde::{Deserialize, Serialize};

use crate::control::surround::device_trait::DeviceTrait;
use crate::control::surround::safe_area::SafeArea;

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Surroundings {
    pub safe_area: SafeArea,
    pub traits: Vec<DeviceTrait>,
}
