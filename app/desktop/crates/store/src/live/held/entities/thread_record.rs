use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct ThreadRecord {
    pub(crate) thread: String,
    pub(crate) folder_id: String,
    pub(crate) parent_thread_id: String,
    pub(crate) order: i64,
}
