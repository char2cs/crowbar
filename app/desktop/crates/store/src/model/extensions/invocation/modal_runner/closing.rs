use serde_json::Value;
use sidebar::{Command, RowId};

#[derive(Debug, Clone, PartialEq)]
pub enum Closing {
    Restore(RowId),
    Post {
        command: Command,
        space: Option<String>,
        then: Option<Value>,
    },
}
