use std::path::Path;

use gpui::Context;
use protocol::DocumentPath;
use sheet::{Frame, Request};
use store::FileError;
use ui::{ToastContent, ToastKind};

use crate::look::frame::frame_of;
use crate::workspace::Workspace;
use crate::workspace::file::carried::shared::Shared;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;

pub(crate) const AWAY: &str = "share-offline";
pub(crate) const SHARING: &str = "share-file";

impl Workspace {
    pub(crate) fn share_file(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(row) = self.frame_of_row(path) else {
            return;
        };
        self.end_message(cx);
        self.sharing.ask(path, row);
        if let Some(text) = self.unsaved_text(path, cx) {
            return self.keep_copy(path, text.into_bytes(), cx);
        }
        if !self.is_reachable() {
            let text = format!(
                "{} is offline. Share this file when it is back.",
                self.host()
            );
            let said = ToastContent::new(ToastKind::Info, text);
            self.sharing.forget();
            return self.show_toast(AWAY, said, cx);
        }
        self.fetch_to_share(path, cx);
    }

    pub fn message_dismissed(
        &mut self,
        key: &str,
    ) {
        if key == SHARING {
            self.sharing.forget();
        }
    }

    fn fetch_to_share(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let (wanted, mut fetching) = (path.to_owned(), None);
        self.when_heard(
            |work, done| {
                fetching = Some(work.read_file(path, done)?);
                Ok(())
            },
            move |this, bytes, cx| this.fetched(&wanted, bytes, cx),
            cx,
        );
        let Some(fetching) = fetching else {
            return self.sharing.forget();
        };
        self.sharing.fetch(fetching);
        let name = Shared::name_of(path);
        let text = format!("Fetching {name}… Swipe away to cancel.");
        self.show_toast(SHARING, ToastContent::new(ToastKind::Loading, text), cx);
    }

    fn fetched(
        &mut self,
        path: &str,
        bytes: Result<Vec<u8>, FileError>,
        cx: &mut Context<'_, Self>,
    ) {
        match bytes {
            Ok(bytes) => self.keep_copy(path, bytes, cx),
            Err(error) => self.not_shared(path, &error, cx),
        }
    }

    fn keep_copy(
        &mut self,
        path: &str,
        bytes: Vec<u8>,
        cx: &mut Context<'_, Self>,
    ) {
        let copy = self.sharing.copy_of(path);
        let Some(copy) = copy.filter(|_| self.sharing.wants(path)) else {
            return;
        };
        let wanted = path.to_owned();
        self.when_heard(
            |work, done| {
                work.keep_alone(copy, bytes, done);
                Ok(())
            },
            move |this, copy, cx| match copy {
                Ok(copy) => this.share_copy(&wanted, &copy, cx),
                Err(error) => this.not_shared(&wanted, &error, cx),
            },
            cx,
        );
    }

    fn share_copy(
        &mut self,
        path: &str,
        copy: &Path,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(anchor) = self.sharing.take(path) else {
            return;
        };
        self.end_message(cx);
        let path = copy.to_string_lossy().into_owned();
        cx.emit(Event::Ask(Box::new(Request::Share { path, anchor })));
    }

    fn not_shared(
        &mut self,
        path: &str,
        error: &FileError,
        cx: &mut Context<'_, Self>,
    ) {
        if self.sharing.take(path).is_none() {
            return;
        }
        let title = format!("{} was not shared", Shared::name_of(path));
        let said = ToastContent::new(ToastKind::Error, error.to_string()).titled(title);
        self.show_toast(SHARING, said, cx);
    }

    fn end_message(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        self.toasts
            .update(cx, |toasts, cx| toasts.clear(SHARING, cx));
    }

    fn frame_of_row(
        &self,
        path: &str,
    ) -> Option<Frame> {
        let rows = self.rows.borrow();
        let row = rows.iter().find(|(row, ..)| row == path)?;
        Some(frame_of(row.2))
    }

    fn unsaved_text(
        &self,
        path: &str,
        cx: &Context<'_, Self>,
    ) -> Option<String> {
        let chat = &self.thread.as_ref()?.id;
        let file = DocumentPath::new(path).or_tell("finding a file to share")?;
        let pane = self.file_pane((chat, &file))?;
        let document = self.editors.document_of(&pane, cx)?;
        let document = document.read(cx);
        document.is_dirty(cx).then(|| document.text(cx))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    const README: &str = "file README.md";
    const FETCHING: &str = "Fetching README.md… Swipe away to cancel.";

    fn sharing(cx: &mut TestAppContext) -> Screen<'_> {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.pick_on(README, "Share…");
        screen
    }

    #[gpui::test]
    fn a_file_is_fetched_and_shared_from_where_its_row_stands(cx: &mut TestAppContext) {
        let mut screen = sharing(cx);
        assert_eq!(screen.shared(), None, "it is not here yet");
        assert_eq!(screen.toasts(), [FETCHING]);
        screen.work.brings("README.md", Ok(&[0, 255]));
        screen.settle();
        let anchor = screen.frame_of(README);
        let copy = "/shared/README.md".to_owned();
        assert_eq!(screen.shared(), Some((copy, anchor)));
        assert_eq!(screen.toasts(), [] as [String; 0]);
        assert_eq!(screen.work.kept(), ["/shared/README.md = [0, 255]"]);
    }

    #[gpui::test]
    fn a_fetch_ends_when_its_message_is_dismissed(cx: &mut TestAppContext) {
        let mut screen = sharing(cx);
        assert_eq!(screen.work.stopped(), 0);
        for (key, stopped) in [("another", 0), ("share-file", 1)] {
            screen.dismiss_message(key);
            assert_eq!(screen.work.stopped(), stopped, "{key}");
        }
        screen.work.brings("README.md", Ok(&[1]));
        screen.settle();
        assert_eq!(screen.shared(), None);
        assert_eq!(screen.work.kept(), [] as [String; 0]);
    }

    #[gpui::test]
    fn an_unsaved_file_is_shared_as_it_stands_on_the_screen(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("src/lib.rs");
        screen.type_into_file("un");
        screen.go_offline();
        screen.turn_to_files();
        screen.pick_on("file src/lib.rs", "Share…");
        let shown = format!("/shared/lib.rs = {:?}", b"unsaved");
        assert_eq!(screen.work.kept(), [shown]);
        assert!(screen.shared().is_some());
    }

    #[gpui::test]
    fn a_file_that_cannot_be_fetched_is_not_shared_and_the_reason_is_said(cx: &mut TestAppContext) {
        let mut screen = sharing(cx);
        screen.work.brings("README.md", Err("file too large"));
        screen.settle();
        assert_eq!(screen.shared(), None);
        assert_eq!(screen.toasts(), ["file too large has no file name"]);
    }

    #[gpui::test]
    fn without_a_connection_nothing_is_fetched(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.go_offline();
        screen.pick_on(README, "Share…");
        assert_eq!(
            screen.toasts(),
            ["Studio is offline. Share this file when it is back."]
        );
        assert_eq!(screen.work.fetches(), 0);
    }

    #[gpui::test]
    fn nothing_is_fetched_any_more_when_the_next_file_cannot_be(cx: &mut TestAppContext) {
        let mut screen = sharing(cx);
        screen.go_offline();
        screen.pick_on("file src/lib.rs", "Share…");
        let said = "Studio is offline. Share this file when it is back.";
        assert_eq!(screen.toasts(), [said]);
        assert_eq!(screen.work.stopped(), 1);
    }

    #[gpui::test]
    fn only_the_file_picked_last_is_shared(cx: &mut TestAppContext) {
        let mut screen = sharing(cx);
        screen.pick_on("file src/lib.rs", "Share…");
        screen.work.brings("src/lib.rs", Ok(&[1]));
        screen.settle();
        assert_eq!(screen.work.stopped(), 2, "the first by the second");
        screen.work.brings("README.md", Ok(&[2]));
        screen.settle();
        assert_eq!(screen.work.kept(), ["/shared/lib.rs = [1]"]);
    }

    #[gpui::test]
    fn a_folder_cannot_be_shared(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        let share = "Share…".to_owned();
        assert!(!screen.offered_on("file src").contains(&share));
        let offered = screen.offered_on(README);
        let first = offered.split(|title| title == "|").next();
        assert_eq!(first.and_then(<[_]>::last), Some(&share));
    }
}
