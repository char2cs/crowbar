use sidebar::{Command, Editing, RowId};

pub(super) fn command_for(
    editing: &Editing,
    row: &RowId,
    name: String,
) -> Command {
    if let Some(command) = editing.file_command(&name) {
        return command;
    }
    match editing {
        Editing::RenamingProject(project) => Command::RenameProject {
            project: project.clone(),
            name,
        },
        _ => Command::Rename {
            row: row.clone(),
            name,
        },
    }
}

#[cfg(test)]
mod tests {
    use sidebar::ProjectId;

    use super::*;

    #[test]
    fn what_is_being_edited_decides_the_command() {
        let row = RowId::from("row");
        let space = ProjectId::from("space");
        let renaming = Editing::RenamingProject(space.clone());
        let sent = command_for(&renaming, &row, "Atlas".into());
        let renamed = Command::RenameProject {
            project: space,
            name: "Atlas".into(),
        };
        assert_eq!(sent, renamed);
        let moved = Editing::RenamingFile("src/a.rs".into());
        let sent = command_for(&moved, &row, "b.rs".into());
        let beside = Command::RenameFile {
            path: "src/a.rs".into(),
            new_path: "src/b.rs".into(),
        };
        assert_eq!(sent, beside);
    }
}
