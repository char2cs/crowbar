use async_channel::bounded;
use gpui::Context;
use sheet::{PickedFile, Request};
use sidebar::{Command, Error, OpenAll, PendingFile};
use store::{FileDone, FileError, Overwrite, TemplateOutcome};
use ui::{ToastContent, ToastKind};

use crate::workspace::file::file_inquiry::FileInquiry;
use crate::workspace::file::folder_work::FolderWork;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;
use crate::workspace::question::inquiry::Inquiry;
use crate::workspace::{Workspace, tell};

pub(crate) const FAILED: &str = "file-failed";
const WORKING: &str = "working in the folder";

impl Workspace {
    pub(crate) fn order(
        &mut self,
        command: Command,
        cx: &mut Context<'_, Self>,
    ) {
        let done = self.work.dispatch(command);
        self.tell_refused(done, cx);
        cx.notify();
    }

    pub(crate) fn open_all(
        &mut self,
        folder: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.when_done(
            |work, done| work.list_files(folder, done),
            |this, files, cx| match OpenAll::of(files) {
                OpenAll::Nothing => {},
                OpenAll::Now(files) => this.open_files(&files, cx),
                OpenAll::Ask(files) => this.ask_first(PendingFile::OpenAll(files), cx),
            },
            cx,
        );
    }

    pub(crate) fn open_files(
        &mut self,
        files: &[String],
        cx: &mut Context<'_, Self>,
    ) {
        for file in files {
            self.open_file(file, cx);
        }
    }

    pub(crate) fn make_template(
        &mut self,
        (path, target): (String, String),
        overwrite: Overwrite,
        cx: &mut Context<'_, Self>,
    ) {
        let template = (path.clone(), target.clone());
        let pending = PendingFile::Overwrite { path, target };
        self.when_done(
            |work, done| work.create_env_template((&template.0, &template.1), overwrite, done),
            |this, made, cx| match made {
                TemplateOutcome::Exists(_) => this.ask_first(pending, cx),
                TemplateOutcome::Created(_) => {},
            },
            cx,
        );
    }

    pub(crate) fn change_upload(
        &mut self,
        added: Vec<PickedFile>,
        left_out: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((id, upload)) = self.questions.upload() else {
            return;
        };
        upload.files.extend(added);
        upload.leave_out(left_out);
        let (id, sheet) = (id.clone(), upload.sheet());
        cx.emit(Event::Ask(Box::new(Request::Change { id, sheet })));
    }

    pub(crate) fn upload(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let chosen = self.questions.upload();
        let Some(id) = chosen.map(|(id, _)| id.clone()) else {
            return;
        };
        let Some(Inquiry::Upload(upload)) = self.questions.take(&id) else {
            return;
        };
        cx.emit(Event::Ask(Box::new(Request::Close { id })));
        self.when_done(
            |work, done| work.upload_files(&upload.folder, upload.paths(), done),
            |_, _, _| {},
            cx,
        );
    }

    fn ask_first(
        &mut self,
        pending: PendingFile,
        cx: &mut Context<'_, Self>,
    ) {
        self.ask(Inquiry::File(FileInquiry::Pending(pending)), cx);
    }

    pub(crate) fn when_done<T: Send + 'static>(
        &mut self,
        ask: impl FnOnce(&dyn FolderWork, FileDone<T>) -> Result<(), Error>,
        then: impl FnOnce(&mut Self, T, &mut Context<'_, Self>) + 'static,
        cx: &mut Context<'_, Self>,
    ) {
        let (told, heard) = bounded::<Result<T, FileError>>(1);
        let asked = ask(&*self.work, Box::new(move |done| tell(&told, done)));
        self.tell_refused(asked, cx);
        cx.spawn(async move |this, cx| {
            let done = heard.recv().await.or_tell(WORKING);
            let shown = this.update(cx, |this, cx| this.show_done(done, then, cx));
            shown.or_tell(WORKING);
        })
        .detach();
    }

    fn show_done<T>(
        &mut self,
        done: Option<Result<T, FileError>>,
        then: impl FnOnce(&mut Self, T, &mut Context<'_, Self>),
        cx: &mut Context<'_, Self>,
    ) {
        match done {
            Some(Ok(done)) => then(self, done, cx),
            Some(Err(error)) => self.tell_failed(error.to_string(), cx),
            None => {},
        }
    }

    fn tell_refused(
        &self,
        done: Result<(), Error>,
        cx: &mut Context<'_, Self>,
    ) {
        let Err(error) = done else {
            return;
        };
        let reason = match error {
            Error::Refused { reason } | Error::Failed { reason, .. } => reason,
            other => other.to_string(),
        };
        self.tell_failed(reason, cx);
    }

    fn tell_failed(
        &self,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        self.show_toast(FAILED, ToastContent::new(ToastKind::Error, reason), cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::Command;

    use crate::test_support::screen::Screen;

    fn listed(count: usize) -> Vec<String> {
        (0..count).map(|nth| format!("src/{nth}.rs")).collect()
    }

    #[gpui::test]
    fn all_files_of_a_folder_open_and_many_are_asked_about(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for file in listed(101) {
            screen.documents.holding(&file, "");
        }
        screen.turn_to_files();
        screen.work.lists(listed(3));
        screen.pick_on("file src", "Open All Files");
        screen.turn_to_code();
        assert_eq!(screen.tabs(), ["0.rs", "1.rs", "2.rs"]);
        screen.turn_to_files();
        screen.work.lists(listed(101));
        screen.pick_on("file src", "Open All Files");
        let asked = "101 files will be opened in tabs. Continue?";
        assert_eq!(screen.alert().message.as_deref(), Some(asked));
        screen.answer_alert("Open", None);
        screen.turn_to_code();
        assert_eq!(screen.tabs().len(), 10, "the limit of the open tabs holds");
    }

    #[gpui::test]
    fn a_template_that_is_there_is_replaced_only_when_the_person_says_so(cx: &mut TestAppContext) {
        let mut screen = Screen::with_files(cx, vec![crate::test_support::folder::env_file()]);
        screen.turn_to_files();
        screen.pick_on("file .env", "Create .env.local");
        assert_eq!(screen.work.templates(), [".env > .env.local"]);
        assert_eq!(screen.alert().title, "Overwrite Env File");
        screen.answer_alert("Overwrite", None);
        let made = [".env > .env.local", ".env > .env.local, replaced"];
        assert_eq!(screen.work.templates(), made);
    }

    #[gpui::test]
    fn picked_files_are_uploaded_into_the_held_folder(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.pick_on("file src", "Upload File");
        assert_eq!(screen.files_to_upload(), [] as [String; 0]);
        screen.add_files(&["a.txt", "b.txt"]);
        screen.leave_out_file("a.txt");
        assert_eq!(screen.files_to_upload(), ["b.txt"]);
        screen.press_attach();
        assert_eq!(screen.work.uploads(), ["src < /tmp/b.txt"]);
        screen.press_attach();
        assert_eq!(screen.work.uploads().len(), 1, "it is sent once");
    }

    #[gpui::test]
    fn what_fails_later_is_said_too(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.pick_on("file src", "Open All Files");
        assert_eq!(screen.toasts(), ["src has no file name"]);
    }

    #[gpui::test]
    fn what_is_refused_is_said(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.work.refuses("The folder is locked.");
        for entry in ["Refresh", "Open All Files"] {
            screen.pick_on("file src", entry);
            assert_eq!(screen.toasts(), ["The folder is locked."], "{entry}");
        }
        let refresh = Command::RefreshDirectory {
            path: "src".to_owned(),
        };
        assert_eq!(screen.work.orders(), [refresh]);
    }
}
