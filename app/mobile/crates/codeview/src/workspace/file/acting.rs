use gpui::{ClipboardItem, Context};
use sidebar::{
    ClipMode, Command, Editing, Expansion, FileAction, FileClipboard, FileDialog, FileKind,
    FileProperties, Intent, PendingFile,
};
use store::Overwrite;
use ui::{ToastContent, ToastKind};

use crate::workspace::Workspace;
use crate::workspace::file::carried::upload::Upload;
use crate::workspace::file::file_inquiry::FileInquiry;
use crate::workspace::file::menu::SHARE;
use crate::workspace::file::offering::path_of;
use crate::workspace::question::inquiry::Inquiry;

pub(crate) const COPIED: &str = "file-copied";

impl Workspace {
    pub(crate) fn file_picked(
        &mut self,
        (row, entry): (&str, &str),
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(path) = path_of(row).filter(|_| entry == SHARE) {
            return self.share_file(path, cx);
        }
        match self.file_action(row, entry) {
            Some(FileAction::CopyText(text, note)) => {
                cx.write_to_clipboard(ClipboardItem::new_string(text));
                let said = ToastContent::new(ToastKind::Info, note.text());
                self.show_toast(COPIED, said, cx);
            },
            Some(FileAction::Do(intent)) => self.follow_intent(intent, cx),
            None => {},
        }
    }

    pub(crate) fn file_agreed(
        &mut self,
        inquiry: FileInquiry,
        text: &str,
        cx: &mut Context<'_, Self>,
    ) {
        match inquiry {
            FileInquiry::Name(editing) => self.file_named(&editing, text.trim(), cx),
            FileInquiry::Dialog(FileDialog::Delete { path, .. }) => {
                self.order(Command::DeleteFile { path }, cx);
            },
            FileInquiry::Dialog(FileDialog::Properties(_)) => {},
            FileInquiry::Pending(PendingFile::OpenAll(files)) => self.open_files(&files, cx),
            FileInquiry::Pending(PendingFile::Overwrite { path, target }) => {
                self.make_template((path, target), Overwrite::Replace, cx);
            },
        }
    }

    fn follow_intent(
        &mut self,
        intent: Intent,
        cx: &mut Context<'_, Self>,
    ) {
        let asked = match intent {
            Intent::Send(command) => return self.follow_command(command, cx),
            Intent::StageFile { path, mode } => return self.stage(path, mode),
            Intent::PasteFiles { dir } => return self.paste(&dir, cx),
            Intent::StartFileCreate { dir, entry } => {
                FileInquiry::Name(Editing::Creating { dir, entry })
            },
            Intent::StartFileRename(path) => FileInquiry::Name(Editing::RenamingFile(path)),
            Intent::RequestFileDelete { path, is_dir } => {
                FileInquiry::Dialog(FileDialog::Delete { path, is_dir })
            },
            Intent::ShowProperties(path) => {
                FileInquiry::Dialog(FileDialog::Properties(FileProperties::of(&path)))
            },
            _ => return,
        };
        self.ask(Inquiry::File(asked), cx);
    }

    fn follow_command(
        &mut self,
        command: Command,
        cx: &mut Context<'_, Self>,
    ) {
        match command {
            Command::OpenFile(path) => self.open_file(&path, cx),
            Command::OpenTerminalAt { path } => self.open_terminal_in(&path, cx),
            Command::OpenAllFiles { path } => self.open_all(&path, cx),
            Command::CreateEnvTemplate { path, target } => {
                self.make_template((path, target), Overwrite::Ask, cx);
            },
            Command::UploadFile { path } => {
                self.ask(Inquiry::Upload(Upload::into_folder(path)), cx);
            },
            other => self.order(other, cx),
        }
    }

    fn stage(
        &mut self,
        path: String,
        mode: ClipMode,
    ) {
        self.staged = Some(FileClipboard {
            root: self.folder.workspace_root(),
            paths: vec![path],
            mode,
        });
    }

    fn paste(
        &mut self,
        dir: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(staged) = self.staged.take() else {
            return;
        };
        for command in staged.paste_into((&self.folder.workspace_root(), dir)) {
            self.order(command, cx);
        }
        self.staged = Some(staged).filter(FileClipboard::survives_paste);
    }

    fn file_named(
        &mut self,
        editing: &Editing,
        name: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(command) = editing.file_command(name).filter(|_| !name.is_empty()) else {
            return;
        };
        if let Editing::Creating { dir, .. } = editing {
            self.unfold(dir, cx);
        }
        self.order(command, cx);
    }

    fn unfold(
        &mut self,
        folder: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if self.kind_of(folder) == Some(FileKind::Directory(Expansion::Collapsed)) {
            self.toggle_folder(folder, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;

    fn owned(path: &str) -> String {
        path.to_owned()
    }

    #[gpui::test]
    fn an_entry_that_needs_nothing_more_is_done_at_once(cx: &mut TestAppContext) {
        let path = || owned("src");
        let cases = [
            ("Refresh", Command::RefreshDirectory { path: path() }),
            ("Collapse All", Command::CollapseDirectory { path: path() }),
            ("Duplicate", Command::DuplicateFile { path: path() }),
        ];
        for (entry, order) in cases {
            let mut screen = Screen::open(cx);
            screen.turn_to_files();
            screen.pick_on("file src", entry);
            assert_eq!(screen.work.orders(), [order], "{entry}");
        }
    }

    #[gpui::test]
    fn a_name_is_asked_for_and_nothing_happens_without_one(cx: &mut TestAppContext) {
        let new_path = || owned("src/new");
        let renamed = Command::RenameFile {
            path: owned("src/lib.rs"),
            new_path: new_path(),
        };
        let cases = [
            (
                "file src",
                "New File",
                "Create",
                Command::CreateFile { path: new_path() },
            ),
            (
                "file src",
                "New Folder",
                "Create",
                Command::CreateDirectory { path: new_path() },
            ),
            ("file src/lib.rs", "Rename", "Rename", renamed),
        ];
        for (row, entry, button, order) in cases {
            let mut screen = Screen::open(cx);
            screen.turn_to_files();
            screen.pick_on(row, entry);
            screen.answer_alert(button, Some("  "));
            assert_eq!(screen.work.orders().len(), 0, "{entry} without a name");
            screen.pick_on(row, entry);
            screen.answer_alert(button, Some(" new "));
            assert_eq!(screen.work.orders(), [order], "{entry}");
        }
    }

    #[gpui::test]
    fn a_new_file_shows_the_folder_it_is_made_in(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.press("file src");
        screen.pick_on("file src", "New File");
        screen.answer_alert("Create", Some("new"));
        assert_eq!(screen.files(), ["src", "src/lib.rs", "README.md"]);
    }

    #[gpui::test]
    fn a_file_is_deleted_only_when_the_person_agrees(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.pick_on("file README.md", "Delete");
        assert_eq!(screen.alert().title, "Delete File");
        screen.answer_alert("Cancel", None);
        assert_eq!(screen.work.orders().len(), 0);
        screen.pick_on("file README.md", "Delete");
        screen.answer_alert("Delete", None);
        let path = owned("README.md");
        assert_eq!(screen.work.orders(), [Command::DeleteFile { path }]);
    }

    #[gpui::test]
    fn what_was_copied_can_be_pasted_again_and_what_was_cut_only_once(cx: &mut TestAppContext) {
        let copied = Command::CopyFile {
            path: owned("README.md"),
            destination: owned("src/README.md"),
        };
        let moved = Command::RenameFile {
            path: owned("README.md"),
            new_path: owned("src/README.md"),
        };
        for (entry, order, is_kept) in [("Copy", copied, true), ("Cut", moved, false)] {
            let mut screen = Screen::open(cx);
            screen.turn_to_files();
            screen.pick_on("file README.md", entry);
            screen.pick_on("file src", "Paste");
            assert_eq!(screen.work.orders(), [order], "{entry}");
            let offered = screen.offered_on("file src");
            assert_eq!(offered.contains(&owned("Paste")), is_kept, "{entry}");
        }
    }

    #[gpui::test]
    fn a_path_is_copied_and_said(cx: &mut TestAppContext) {
        let cases = [
            ("Copy Path", "/work/app/src/lib.rs", "✓ path copied"),
            ("Copy Relative Path", "src/lib.rs", "✓ rel copied"),
        ];
        for (entry, path, said) in cases {
            let mut screen = Screen::open(cx);
            screen.turn_to_files();
            screen.pick_on("file src/lib.rs", entry);
            assert_eq!(screen.clipboard().as_deref(), Some(path));
            assert_eq!(screen.toasts(), [said]);
        }
    }

    #[gpui::test]
    fn a_file_or_a_terminal_opens_from_the_menu(cx: &mut TestAppContext) {
        let cases = [
            ("file README.md", "Open", "README.md"),
            ("file src", "Open in Terminal", "src"),
        ];
        for (row, entry, tab) in cases {
            let mut screen = Screen::open(cx);
            screen.documents.holding("README.md", "# hello");
            screen.turn_to_files();
            screen.pick_on(row, entry);
            assert_eq!(screen.turned(), Some(stage::Page::Code), "{entry}");
            screen.turn_to_code();
            assert_eq!(screen.tabs(), [tab]);
        }
    }

    #[gpui::test]
    fn the_folder_itself_is_held_at_its_heading(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.pick_on("files heading", "New File");
        screen.answer_alert("Create", Some("new"));
        let path = owned("new");
        assert_eq!(screen.work.orders(), [Command::CreateFile { path }]);
    }
}
