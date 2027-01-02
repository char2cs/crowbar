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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_thread_is_where_its_space_its_id_and_its_kind_say_whatever_its_name() {
        let named = Thread {
            name: Some("Name the boats".to_owned()),
            ..Thread::at(("inv", "chat"), RowKind::Thread)
        };
        for (place, is_there) in [
            (("inv", "chat"), true),
            (("inv", "other"), false),
            (("garden", "chat"), false),
        ] {
            assert_eq!(named.is_at(place, RowKind::Thread), is_there, "{place:?}");
        }
        assert!(!named.is_at(("inv", "chat"), RowKind::Folder));
    }
}
