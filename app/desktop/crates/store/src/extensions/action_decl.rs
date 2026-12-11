use serde::Deserialize;

use crate::extensions::confirm_decl::ConfirmDecl;
use crate::extensions::directory_input::DirectoryInput;
use crate::extensions::opens_decl::OpensDecl;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ActionDecl {
    pub id: String,
    #[serde(default)]
    pub surface: String,
    #[serde(default)]
    pub placement: String,
    #[serde(default)]
    pub label: String,
    #[serde(default)]
    pub icon: String,
    #[serde(default)]
    pub tooltip: String,
    #[serde(default)]
    pub order: String,
    #[serde(default)]
    pub parent: String,
    #[serde(default)]
    pub on: String,
    #[serde(default)]
    pub input: Option<DirectoryInput>,
    #[serde(default)]
    pub hold: bool,
    #[serde(default)]
    pub retry: bool,
    #[serde(default)]
    pub opens: Option<OpensDecl>,
    #[serde(default)]
    pub confirm: Option<ConfirmDecl>,
}
