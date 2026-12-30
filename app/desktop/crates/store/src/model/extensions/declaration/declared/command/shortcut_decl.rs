use serde::Deserialize;

use crate::extensions::declaration::declared::command::when::When;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ShortcutDecl {
    #[serde(default)]
    pub when: When,
    #[serde(default)]
    pub show: Vec<String>,
}
