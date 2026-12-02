use gpui::{AnyElement, IntoElement};
use sidebar::{
    CopyNote, Editing, Expansion, FileDrop, FileKind, FileRow, GitStatus, MenuScope, NewEntry,
};
use std::ops::Range;
use std::rc::Rc;

use crate::panels::chats::RowInput;
use crate::panels::explorer::file_list::{FileList, Slot};
use crate::panels::explorer::file_tree_entry::FileTreeEntry;
use crate::panels::explorer::file_tree_row::FileTreeRow;
use crate::panels::explorer::file_tree_row::TreeLook;
use crate::panels::explorer::sticky_ancestors::sticky_ancestors;
use crate::sidebar::RowHandler;

pub(crate) struct FilesContext {
    pub(crate) handler: RowHandler,
    pub(crate) scope: Rc<MenuScope>,
    pub(crate) editing: Editing,
    pub(crate) input: Option<RowInput>,
    pub(crate) selected: Option<String>,
    pub(crate) cut: Vec<String>,
    pub(crate) copied: Option<(String, CopyNote)>,
    pub(crate) target: Option<FileDrop>,
    pub(crate) look: TreeLook,
}

fn entry(row: &FileRow) -> FileTreeEntry {
    FileTreeEntry {
        path: row.path.clone(),
        name: row.name.clone(),
        depth: row.depth,
        kind: row.kind,
        status: row.status,
        counts: None,
    }
}

pub(crate) fn neighbours(
    depths: &[u8],
    at: usize,
) -> (u8, u8) {
    let above = at.checked_sub(1).and_then(|above| depths.get(above));
    let below = depths.get(at.saturating_add(1));
    (above.copied().unwrap_or(0), below.copied().unwrap_or(0))
}

impl FilesContext {
    fn row(
        &self,
        entry: FileTreeEntry,
        input: Option<RowInput>,
    ) -> FileTreeRow {
        FileTreeRow {
            selected: self.selected.as_deref() == Some(entry.path.as_str()),
            cut: self.cut.contains(&entry.path),
            note: self.note_of(&entry.path),
            target: self
                .target
                .clone()
                .filter(|target| target.marks(&entry.path)),
            entry,
            neighbours: (0, 0),
            input,
            look: self.look.clone(),
            scope: Rc::clone(&self.scope),
            handler: Rc::clone(&self.handler),
        }
    }

    fn note_of(
        &self,
        path: &str,
    ) -> Option<CopyNote> {
        let (copied, note) = self.copied.as_ref()?;
        (copied == path).then_some(*note)
    }

    fn rename_input(
        &self,
        path: &str,
    ) -> Option<RowInput> {
        match &self.editing {
            Editing::RenamingFile(target) if target == path => self.input.clone(),
            _ => None,
        }
    }

    fn draft_at(
        &self,
        (dir, depth): (&str, u8),
    ) -> Option<FileTreeRow> {
        let Editing::Creating { entry: new, .. } = &self.editing else {
            return None;
        };
        let kind = match new {
            NewEntry::File => FileKind::File,
            NewEntry::Folder => FileKind::Directory(Expansion::Collapsed),
        };
        let draft = FileTreeEntry {
            path: format!("draft:{dir}"),
            name: String::new(),
            depth,
            kind,
            status: GitStatus::Clean,
            counts: None,
        };
        Some(self.row(draft, self.input.clone()))
    }

    fn row_at(
        &self,
        list: &FileList,
        at: usize,
    ) -> Option<FileTreeRow> {
        let mut row = match list.slot(at)? {
            Slot::File(file) => self.row(entry(file), self.rename_input(&file.path)),
            Slot::Draft { dir, depth } => self.draft_at((dir, depth))?,
        };
        row.neighbours = neighbours(&list.depths, at);
        Some(row)
    }

    pub(crate) fn window(
        &self,
        list: &FileList,
        range: Range<usize>,
    ) -> Vec<AnyElement> {
        let rows = range.filter_map(|at| self.row_at(list, at));
        rows.map(IntoElement::into_any_element).collect()
    }

    pub(crate) fn stuck(
        &self,
        list: &FileList,
        top: usize,
    ) -> Vec<FileTreeRow> {
        let pinned = sticky_ancestors(&list.depths, top).into_iter();
        let files = pinned.filter_map(|at| match list.slot(at)? {
            Slot::File(file) => Some(entry(file)),
            Slot::Draft { .. } => None,
        });
        let row = |entry| FileTreeRow {
            selected: false,
            ..self.row(entry, None)
        };
        files.map(row).collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panels::explorer::file_list::ListKey;
    use sidebar::FileTreeView;

    fn file(
        path: &str,
        depth: u8,
        kind: FileKind,
    ) -> FileRow {
        FileRow {
            path: path.into(),
            name: path.into(),
            depth,
            kind,
            status: GitStatus::Clean,
        }
    }

    fn listed(editing: &Editing) -> FileList {
        let draft = match editing {
            Editing::Creating { dir, .. } => Some(dir.clone()),
            _ => None,
        };
        let key = ListKey {
            stamp: Some(1),
            view: FileTreeView::default(),
            query: String::new(),
            draft,
        };
        FileList::of(files(), key)
    }

    fn built(
        context: &FilesContext,
        list: &FileList,
    ) -> Vec<FileTreeRow> {
        (0..list.len())
            .filter_map(|at| context.row_at(list, at))
            .collect()
    }

    fn context(editing: Editing) -> FilesContext {
        FilesContext {
            handler: Rc::new(|_, _, _| {}),
            scope: Rc::default(),
            editing,
            input: None,
            selected: None,
            cut: Vec::new(),
            copied: None,
            target: None,
            look: TreeLook::default(),
        }
    }

    #[test]
    fn the_folder_of_the_top_row_is_pinned_above_it_without_its_selection() {
        let selecting = FilesContext {
            selected: Some("src".into()),
            ..context(Editing::default())
        };
        let list = listed(&Editing::default());
        let pinned = selecting.stuck(&list, 1);
        let drawn: Vec<(&str, bool)> = pinned
            .iter()
            .map(|row| (row.entry.path.as_str(), row.selected))
            .collect();
        assert_eq!(drawn, [("src", false)]);
        assert!(selecting.stuck(&list, 0).is_empty());
    }

    #[test]
    fn a_file_staged_by_cut_is_drawn_cut_and_its_neighbours_are_not() {
        let staged = FilesContext {
            cut: vec!["src/a.rs".into()],
            ..context(Editing::default())
        };
        let rows = built(&staged, &listed(&Editing::default()));
        let cut: Vec<(&str, bool)> = rows
            .iter()
            .map(|row| (row.entry.path.as_str(), row.cut))
            .collect();
        assert_eq!(cut, [("src", false), ("src/a.rs", true)]);
    }

    fn files() -> Vec<FileRow> {
        vec![
            file("src", 0, FileKind::Directory(Expansion::Expanded)),
            file("src/a.rs", 1, FileKind::File),
        ]
    }

    fn paths(rows: &[FileTreeRow]) -> Vec<&str> {
        rows.iter().map(|row| row.entry.path.as_str()).collect()
    }

    #[test]
    fn a_new_entry_row_is_placed_where_its_directory_says() {
        type Case = (&'static str, Editing, &'static [&'static str]);
        let creating = |dir: &str, entry| Editing::Creating {
            dir: dir.into(),
            entry,
        };
        let cases: [Case; 3] = [
            (
                "below its directory",
                creating("src", NewEntry::File),
                &["src", "draft:src", "src/a.rs"],
            ),
            (
                "first at the root",
                creating("", NewEntry::Folder),
                &["draft:", "src", "src/a.rs"],
            ),
            (
                "none while renaming",
                Editing::RenamingFile("src/a.rs".into()),
                &["src", "src/a.rs"],
            ),
        ];
        for (name, editing, want) in cases {
            let list = listed(&editing);
            let rows = built(&context(editing), &list);
            assert_eq!(paths(&rows), want, "{name}");
        }
    }

    #[test]
    fn a_new_entry_nests_one_level_below_its_directory_between_its_neighbours() {
        let creating = Editing::Creating {
            dir: "src".into(),
            entry: NewEntry::File,
        };
        let list = listed(&creating);
        let rows = built(&context(creating), &list);
        let placed: Vec<_> = rows
            .iter()
            .map(|row| (row.entry.depth, row.neighbours))
            .collect();
        assert_eq!(placed, [(0, (0, 1)), (1, (0, 1)), (1, (1, 0))]);
    }
}
