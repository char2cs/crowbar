use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum Value {
    Switch { on: bool },
    Choice { choice: String },
    Number { number: f64 },
    Text { text: String },
    Texts { texts: Vec<String> },
}
