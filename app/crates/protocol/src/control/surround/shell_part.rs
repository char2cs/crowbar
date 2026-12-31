use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum ShellPart {
    Header,
    Models,
    Add,
    Menu,
    Places,
    Name,
    Confirm,
}
