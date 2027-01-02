use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct SpaceRecord {
    pub(crate) id: String,
    pub(crate) name: String,
    pub(crate) root: String,
    pub(crate) order: i64,
    pub(crate) avatar_url: String,
    pub(crate) avatar_emoji: String,
    pub(crate) theme: String,
}
