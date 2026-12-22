use crate::session::{Row, RowKind};

use crate::session::lookup::search::ownership;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum HitKind {
    Thread,
    Root,
    Folder,
}

impl HitKind {
    pub(crate) fn of(
        ancestry: &[&Row],
        row: &Row,
    ) -> Option<Self> {
        if row.kind == RowKind::Chat {
            return Some(Self::Thread);
        }
        if row.kind != RowKind::Folder || !ownership::is_owned(row) {
            return None;
        }
        if ownership::under_owned(ancestry) {
            return Some(Self::Folder);
        }
        Some(Self::Root)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn owned(
        kind: RowKind,
        owner: Option<&str>,
    ) -> Row {
        let mut row = Row::new("row", kind, 1, "row");
        row.owner = owner.map(str::to_owned);
        row
    }

    #[test]
    fn a_hit_is_a_thread_an_owned_root_or_an_owned_folder_under_one() {
        let root = owned(RowKind::Folder, Some("git"));
        let user = owned(RowKind::Folder, None);
        let cases = [
            (
                "a chat",
                owned(RowKind::Chat, None),
                vec![],
                Some(HitKind::Thread),
            ),
            (
                "an owned thread",
                owned(RowKind::Chat, Some("git")),
                vec![&root],
                Some(HitKind::Thread),
            ),
            ("a user folder", owned(RowKind::Folder, None), vec![], None),
            (
                "a root",
                owned(RowKind::Folder, Some("git")),
                vec![],
                Some(HitKind::Root),
            ),
            (
                "an owned folder under a root",
                owned(RowKind::Folder, Some("git")),
                vec![&root],
                Some(HitKind::Folder),
            ),
            (
                "an owned folder under a user folder",
                owned(RowKind::Folder, Some("git")),
                vec![&user],
                Some(HitKind::Root),
            ),
        ];
        for (name, row, ancestry, expected) in cases {
            assert_eq!(HitKind::of(&ancestry, &row), expected, "{name}");
        }
    }
}
