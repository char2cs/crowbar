use crate::session::{Command, NewEntry, PathText, ProjectId, RowId};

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

    pub fn file_command(
        &self,
        name: &str,
    ) -> Option<Command> {
        match self {
            Self::RenamingFile(path) => Some(Command::RenameFile {
                path: path.clone(),
                new_path: PathText::new(PathText::new(path).parent()).join(name),
            }),
            Self::Creating { dir, entry } => Some(creation(PathText::new(dir).join(name), *entry)),
            Self::Nothing | Self::Renaming(_) | Self::RenamingProject(_) => None,
        }
    }
}

fn creation(
    path: String,
    entry: NewEntry,
) -> Command {
    match entry {
        NewEntry::File => Command::CreateFile { path },
        NewEntry::Folder => Command::CreateDirectory { path },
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

    #[test]
    fn a_file_is_named_beside_itself_and_a_new_one_in_its_folder() {
        let creating = |entry| Editing::Creating {
            dir: "src".into(),
            entry,
        };
        let path = || "src/b".to_owned();
        let cases = [
            (
                Editing::RenamingFile("src/a.rs".into()),
                Some(Command::RenameFile {
                    path: "src/a.rs".into(),
                    new_path: path(),
                }),
            ),
            (
                creating(NewEntry::File),
                Some(Command::CreateFile { path: path() }),
            ),
            (
                creating(NewEntry::Folder),
                Some(Command::CreateDirectory { path: path() }),
            ),
            (Editing::Renaming(RowId::from("r")), None),
        ];
        for (editing, expected) in cases {
            assert_eq!(editing.file_command("b"), expected, "{editing:?}");
        }
    }
}
