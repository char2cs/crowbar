use serde::Deserialize;

use crate::extensions::declaration::declared::command::opens_decl::OpensDecl;
use crate::extensions::declaration::declared::command::when::When;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct CommandDecl {
    pub id: String,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub icon: String,
    #[serde(default)]
    pub when: When,
    #[serde(default)]
    pub keybinding: String,
    #[serde(default)]
    pub opens: Option<OpensDecl>,
}
