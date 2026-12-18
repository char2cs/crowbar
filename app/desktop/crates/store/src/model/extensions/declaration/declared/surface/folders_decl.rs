use serde::Deserialize;

use crate::extensions::declaration::declared::content::icon_source_decl::IconSourceDecl;

#[derive(Debug, Clone, Default, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct FoldersDecl {
    #[serde(default)]
    pub owner: bool,
    #[serde(default)]
    pub rename: Option<String>,
    #[serde(default)]
    pub icon: Option<String>,
    #[serde(default)]
    pub icon_sources: Vec<IconSourceDecl>,
    #[serde(default)]
    pub remove: Option<String>,
}
