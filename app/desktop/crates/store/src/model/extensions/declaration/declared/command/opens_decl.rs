use serde::Deserialize;

use crate::extensions::declaration::declared::content::new_thread_decl::NewThreadDecl;

#[derive(Debug, Clone, PartialEq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct OpensDecl {
    #[serde(default)]
    pub modal: String,
    #[serde(default)]
    pub on_close: String,
    #[serde(default)]
    pub when: String,
    #[serde(default)]
    pub new_thread: Option<NewThreadDecl>,
    #[serde(default)]
    pub ide_tab: String,
    #[serde(default)]
    pub sidebar: String,
}
