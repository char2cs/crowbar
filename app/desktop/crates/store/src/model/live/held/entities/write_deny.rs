use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct WriteDeny {
    pub(crate) denied: bool,
    pub(crate) reason: String,
}
