use serde::{Deserialize, Serialize};

use crate::control::payload::OptionsSource;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "kind", content = "value", rename_all = "camelCase")]
pub enum FieldKind {
    Text,
    Toggle(bool),
    Select(OptionsSource),
    Multiselect(OptionsSource),
}
