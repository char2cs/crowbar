use crate::session::chats::entry::Row;
use crate::session::chats::entry::RowKind;
use crate::session::command::Command;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(super) enum Cause<'a> {
    Folder,
    Thread,
    Owner { extension: &'a str, action: &'a str },
}

impl<'a> Cause<'a> {
    pub(super) fn of(
        root: &Row,
        run: Option<&'a Command>,
    ) -> Self {
        if let Some(Command::RunHeldRowAction {
            extension, action, ..
        }) = run
        {
            return Self::Owner { extension, action };
        }
        match root.kind {
            RowKind::Folder => Self::Folder,
            RowKind::Chat => Self::Thread,
        }
    }

    pub(super) fn takes_owned(
        self,
        root: &Row,
        row: &Row,
    ) -> bool {
        let Self::Owner { extension, action } = self else {
            return false;
        };
        let is_its_own = row.owner.as_deref() == Some(extension);
        is_its_own && (root.owned_root || row.offers((extension, action)))
    }

    pub(super) fn takes_threads(self) -> bool {
        self != Self::Folder
    }

    pub(super) fn is_plain(self) -> bool {
        matches!(self, Self::Folder | Self::Thread)
    }

    pub(super) fn leaves_folder(
        self,
        root: &Row,
    ) -> bool {
        self == Self::Thread && root.owner.is_some()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::chats::entry::RowId;

    #[test]
    fn a_held_item_removes_for_its_owner_and_a_plain_delete_by_the_kind_of_the_row() {
        let run = Command::RunHeldRowAction {
            row: RowId::from("r"),
            extension: "git".into(),
            action: "git.discard".into(),
        };
        let owner = Cause::Owner {
            extension: "git",
            action: "git.discard",
        };
        let cases = [
            (RowKind::Folder, None, Cause::Folder),
            (RowKind::Chat, None, Cause::Thread),
            (RowKind::Folder, Some(&run), owner),
            (RowKind::Chat, Some(&run), owner),
        ];
        for (kind, run, expected) in cases {
            let row = Row::new("r", kind, 0, "r");
            assert_eq!(Cause::of(&row, run), expected, "{kind:?} {run:?}");
        }
    }
}
