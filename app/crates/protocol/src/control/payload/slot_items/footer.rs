use serde::{Deserialize, Serialize};

use crate::control::payload::Field;
use crate::identity::CommandId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Footer {
    pub fields: Vec<Field>,
    pub submit: CommandId,
}
