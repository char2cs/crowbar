use crate::session::NewEntry;
use crate::session::ProjectId;
use crate::session::Row;
use crate::session::RowId;
use crate::view::tree::Tree;
use crate::view::tree::editing::Editing;

impl Tree {
    pub fn editing(&self) -> &Editing {
        &self.editing
    }

    pub fn start_rename(
        &mut self,
        row: &Row,
    ) {
        self.editing = Editing::Renaming(row.id.clone());
    }

    pub fn start_naming(
        &mut self,
        row: &RowId,
    ) {
        self.editing = Editing::Renaming(row.clone());
    }

    pub fn start_file_rename(
        &mut self,
        path: String,
    ) {
        self.editing = Editing::RenamingFile(path);
    }

    pub fn start_project_rename(
        &mut self,
        project: ProjectId,
    ) {
        self.editing = Editing::RenamingProject(project);
    }

    pub fn start_file_create(
        &mut self,
        dir: String,
        entry: NewEntry,
    ) {
        self.editing = Editing::Creating { dir, entry };
    }

    pub fn stop_editing(&mut self) {
        self.editing = Editing::Nothing;
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;

    #[test]
    fn renaming_marks_the_row_until_editing_stops() {
        let chat = Row::new("chat", RowKind::Chat, 2, "Untitled");
        let mut state = Tree::default();
        state.start_rename(&chat);
        assert_eq!(state.editing(), &Editing::Renaming(RowId::from("chat")));
        state.stop_editing();
        assert_eq!(state.editing(), &Editing::Nothing);
    }
}
