use serde::{Deserialize, Serialize};

use crate::control::payload::Choice;
use crate::identity::CommandId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "kind", content = "value", rename_all = "camelCase")]
pub enum OptionsSource {
    Fixed(Vec<Choice>),
    FromAction(CommandId),
}
