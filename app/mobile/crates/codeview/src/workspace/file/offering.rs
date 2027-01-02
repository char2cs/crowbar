use std::rc::Rc;

use sheet::{Entry, Group};
use sidebar::{
    Expansion, FileAction, FileEntry, FileKind, FolderWrites, Intent, MenuScope, ShellAnswers,
    file_items,
};

use crate::workspace::Workspace;
use crate::workspace::file::menu::{groups, picked, share};
use crate::workspace::part::folder::Folder;

const ROW: &str = "file ";
const PASTE: &str = "Paste";

pub(crate) const ROOT: (&str, FileKind) = ("", FileKind::Directory(Expansion::Expanded));

pub(crate) fn row_id(path: &str) -> String {
    format!("{ROW}{path}")
}

pub(crate) fn path_of(row: &str) -> Option<&str> {
    row.strip_prefix(ROW)
}

impl Workspace {
    pub(crate) fn file_groups(
        &self,
        row: (&str, FileKind),
    ) -> Vec<Group<Entry>> {
        let shared = (row.1 == FileKind::File).then(share);
        let mut groups = groups(&self.file_entries(row));
        if let Some(first) = groups.first_mut() {
            first.entries.extend(shared);
        }
        groups
    }

    pub(crate) fn file_action(
        &self,
        row: &str,
        entry: &str,
    ) -> Option<FileAction> {
        let path = path_of(row)?;
        let entries = self.file_entries((path, self.kind_of(path)?));
        picked(&entries, entry)
    }

    pub(crate) fn kind_of(
        &self,
        path: &str,
    ) -> Option<FileKind> {
        if path == ROOT.0 {
            return Some(ROOT.1);
        }
        let mut files = self.folder.files().into_iter();
        files.find(|row| row.path == path).map(|row| row.kind)
    }

    fn file_entries(
        &self,
        row: (&str, FileKind),
    ) -> Vec<Option<FileEntry>> {
        let scope = self.menu_scope();
        let paste = self.paste_into(row, &scope);
        let mut entries = file_items(row, &scope);
        let staged = entries.iter().rposition(|entry| is_staging(entry.as_ref()));
        let below = staged.map_or(entries.len(), |at| at + 1);
        entries.splice(below..below, paste.map(Some));
        entries
    }

    fn paste_into(
        &self,
        (path, kind): (&str, FileKind),
        scope: &MenuScope,
    ) -> Option<FileEntry> {
        let is_folder = matches!(kind, FileKind::Directory(_));
        let is_open = is_folder && scope.writes == FolderWrites::Allowed;
        let staged = self.staged.as_ref().filter(|_| is_open)?;
        let dir = path.to_owned();
        let has_some = !staged.paste_into((&scope.root, path)).is_empty();
        has_some.then(|| (PASTE, FileAction::Do(Intent::PasteFiles { dir })))
    }

    fn menu_scope(&self) -> MenuScope {
        let folder = &self.folder;
        MenuScope {
            root: folder.workspace_root(),
            chat: folder.files_chat(),
            local: false,
            writes: writes_of(&**folder),
            can_generate_image: folder.can_generate_image(),
            answers: ShellAnswers::of(Rc::<dyn Folder>::clone(folder)),
        }
    }
}

fn is_staging(entry: Option<&FileEntry>) -> bool {
    let action = entry.map(|(_, action)| action);
    matches!(action, Some(FileAction::Do(Intent::StageFile { .. })))
}

fn writes_of(folder: &dyn Folder) -> FolderWrites {
    if folder.files_locked() {
        return FolderWrites::Locked;
    }
    FolderWrites::Allowed
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::folder::file;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_folder_offers_what_the_desktop_offers_and_takes_what_was_copied(cx: &mut TestAppContext) {
        let folder = [
            "New File",
            "New Folder",
            "Upload File",
            "Refresh",
            "Open All Files",
            "Collapse All",
            "Open in Terminal",
            "|",
            "Copy Path",
            "Copy Relative Path",
            "Copy",
            "Cut",
            "Duplicate",
            "Rename",
            "|",
            "Delete",
        ];
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        assert_eq!(screen.offered_on("file src"), folder);
        screen.pick_on("file README.md", "Copy");
        let cut = folder.iter().position(|entry| *entry == "Cut").unwrap();
        let (above, below) = folder.split_at(cut + 1);
        let with_paste = [above, &["Paste"], below].concat();
        assert_eq!(screen.offered_on("file src"), with_paste);
        assert!(
            !screen
                .offered_on("file README.md")
                .contains(&"Paste".to_owned())
        );
    }

    #[gpui::test]
    fn every_entry_has_its_icon_and_deleting_stands_alone_at_the_end(cx: &mut TestAppContext) {
        let files = vec![file("src", ROOT.1), file(".env", FileKind::File)];
        let mut screen = Screen::with_files(cx, files);
        screen.turn_to_files();
        screen.pick_on("file .env", "Copy");
        for row in ["file .env", "file src", "files heading"] {
            let groups = screen.held_in_files(row).unwrap().groups;
            let mut entries = groups.iter().flat_map(|group| &group.entries);
            assert!(
                entries.all(|entry| entry.icon.is_some()),
                "{row}: {groups:?}"
            );
        }
        for row in ["file .env", "file src"] {
            let last = screen.held_in_files(row).unwrap().groups.pop().unwrap();
            let last: Vec<_> = last.entries.iter().map(|it| it.title.as_str()).collect();
            assert_eq!(last, ["Delete"], "{row}");
        }
    }

    #[gpui::test]
    fn a_locked_folder_offers_nothing_that_changes_it(cx: &mut TestAppContext) {
        let mut screen = Screen::with_locked_files(cx);
        screen.turn_to_files();
        screen.pick_on("file README.md", "Copy");
        let offered = screen.offered_on("file src");
        for entry in [
            "New File",
            "Upload File",
            "Cut",
            "Rename",
            "Delete",
            "Paste",
        ] {
            assert!(!offered.iter().any(|it| it == entry), "{entry}");
        }
        assert!(offered.iter().any(|it| it == "Copy Path"));
    }
}
