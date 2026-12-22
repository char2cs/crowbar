use crate::session::NewEntry;
use crate::session::RowId;

use crate::session::ProjectId;
#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub enum Editing {
    #[default]
    Nothing,
    Renaming(RowId),
    RenamingProject(ProjectId),
    RenamingFile(String),
    Creating {
        dir: String,
        entry: NewEntry,
    },
}

impl Editing {
    pub(crate) fn row(&self) -> Option<&RowId> {
        match self {
            Self::Nothing
            | Self::RenamingProject(_)
            | Self::RenamingFile(_)
            | Self::Creating { .. } => None,
            Self::Renaming(row) => Some(row),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_owner_row_is_exposed() {
        let row = RowId::from("r");
        assert_eq!(Editing::Nothing.row(), None, "idle");
        let file_edits = [
            Editing::RenamingFile("a.rs".into()),
            Editing::Creating {
                dir: String::new(),
                entry: NewEntry::File,
            },
        ];
        for editing in file_edits {
            assert_eq!(editing.row(), None, "{editing:?} belongs to no tree row");
        }
        assert_eq!(Editing::Renaming(row.clone()).row(), Some(&row));
    }
}
