use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(default)]
pub(crate) struct LastTurn {
    pub(crate) id: String,
    pub(crate) status: String,
    pub(crate) text: String,
}
