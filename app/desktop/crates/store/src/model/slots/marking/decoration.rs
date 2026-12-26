use serde_json::Value;

use crate::slots::marking::decoration_kind::DecorationKind;

#[derive(Debug, Clone, PartialEq)]
pub struct Decoration {
    pub owner: String,
    pub kind: DecorationKind,
    pub data: Value,
}
