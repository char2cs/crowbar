use gpui::Context;
use protocol::DocumentPath;
use sheet::{Frame, Request};
use ui::{ToastContent, ToastKind};

use crate::look::frame::frame_of;
use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;

pub(crate) const AWAY: &str = "share-offline";

impl Workspace {
    pub(crate) fn share_file(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.sharing.asked = self
            .frame_of_row(path)
            .map(|frame| (path.to_owned(), frame));
        if let Some(text) = self.unsaved_text(path, cx) {
            return self.keep_copy(path, text.into_bytes(), cx);
        }
        if !self.is_reachable() {
            let text = format!(
                "{} is offline. Share this file when it is back.",
                self.host()
            );
            let said = ToastContent::new(ToastKind::Info, text);
            return self.show_toast(AWAY, said, cx);
        }
        let wanted = path.to_owned();
        self.when_done(
            |work, done| work.read_file(path, done),
            move |this, bytes, cx| this.keep_copy(&wanted, bytes, cx),
            cx,
        );
    }

    fn keep_copy(
        &mut self,
        path: &str,
        bytes: Vec<u8>,
        cx: &mut Context<'_, Self>,
    ) {
        let copy = self.sharing.copy_of(path);
        let Some((anchor, copy)) = self.sharing.take(path).zip(copy) else {
            return;
        };
        self.when_done(
            |work, done| {
                work.keep_alone(copy, bytes, done);
                Ok(())
            },
            move |_, copy, cx| {
                let path = copy.to_string_lossy().into_owned();
                cx.emit(Event::Ask(Box::new(Request::Share { path, anchor })));
            },
            cx,
        );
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
        screen.work.brings("README.md", Ok(&[0, 255]));
        screen.settle();
        let anchor = screen.frame_of(README);
        let copy = "/shared/README.md".to_owned();
        assert_eq!(screen.shared(), Some((copy, anchor)));
        assert_eq!(screen.work.kept(), ["/shared/README.md = [0, 255]"]);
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
    fn only_the_file_picked_last_is_shared(cx: &mut TestAppContext) {
        let mut screen = sharing(cx);
        screen.pick_on("file src/lib.rs", "Share…");
        screen.work.brings("src/lib.rs", Ok(&[1]));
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
        assert!(
            screen
                .offered_on(README)
                .ends_with(&["|".to_owned(), share])
        );
    }
}
