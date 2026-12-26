use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct FolderStyle {
    pub(crate) icon: String,
    pub(crate) title_from: String,
    pub(crate) font: String,
    pub(crate) label: String,
    pub(crate) subtext: String,
    pub(crate) view: String,
}
