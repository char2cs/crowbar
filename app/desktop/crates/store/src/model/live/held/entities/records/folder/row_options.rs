use serde::Deserialize;
use sidebar::{Attention, RowFlow};

use crate::model::wire;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct RowOptions {
    #[serde(deserialize_with = "wire::field")]
    pub(crate) newest_first: bool,
    #[serde(deserialize_with = "wire::field")]
    pub(crate) folded: bool,
    #[serde(deserialize_with = "wire::field")]
    pub(crate) fixed: bool,
    #[serde(deserialize_with = "wire::field")]
    pub(crate) attention: Attention,
    #[serde(deserialize_with = "wire::field")]
    pub(crate) flow: Option<RowFlow>,
}
