use serde::Deserialize;

use crate::extensions::declaration::declared::command::opens_decl::OpensDecl;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct CommandDecl {
    pub id: String,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub when: Vec<String>,
    #[serde(default)]
    pub keybinding: String,
    #[serde(default)]
    pub opens: Option<OpensDecl>,
}
