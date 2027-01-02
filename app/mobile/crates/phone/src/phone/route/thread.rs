use serde::{Deserialize, Serialize};

use crate::phone::route::row_kind::RowKind;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Thread {
    pub space: String,
    pub id: String,
    #[serde(default)]
    pub kind: RowKind,
    #[serde(default)]
    pub name: Option<String>,
    #[serde(default)]
    pub space_name: Option<String>,
}

impl Thread {
    pub(crate) fn at(
        (space, id): (&str, &str),
        kind: RowKind,
    ) -> Self {
        Self {
            space: space.to_owned(),
            id: id.to_owned(),
            kind,
            name: None,
            space_name: None,
        }
    }

    pub(super) fn is_at(
        &self,
        (space, id): (&str, &str),
        kind: RowKind,
    ) -> bool {
        self.space == space && self.id == id && self.kind == kind
    }
}
