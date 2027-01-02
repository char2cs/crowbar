use editorview::{DiskTake, DocumentRequest, FileNotice};
use gpui::{Context, Window};
use protocol::PaneId;

use crate::workspace::Workspace;

impl Workspace {
    pub(crate) fn disk_asked(
        &mut self,
        request: DocumentRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            DocumentRequest::DiskRead { pane, text, since } => {
                self.disk_read((&pane, (&text, since)), cx);
            },
            DocumentRequest::Reloaded { pane, text, since } => {
                let took = self.editors.take_reloaded((&pane, (&text, since)), cx);
                self.disk_taken(&pane, took, cx);
            },
            DocumentRequest::DiskMissing {
                pane,
                failure,
                since,
            } => self.disk_missing((&pane, failure, since), cx),
            DocumentRequest::CompareFailed { pane } => self.editors.compare_failed(&pane),
            DocumentRequest::PageEdited { pane, text } => {
                self.page_edited((&pane, &text), window, cx);
            },
            other => self.save_asked(other, window, cx),
        }
    }

    fn disk_read(
        &mut self,
        read: (&PaneId, (&store::DocumentText, editorview::SaveMark)),
        cx: &mut Context<'_, Self>,
    ) {
        let pane = read.0;
        let was_comparing = self.editors.is_comparing(pane);
        let took = self.editors.take_disk(read, cx);
        self.disk_taken(pane, took, cx);
        if was_comparing {
            self.compared(pane, cx);
        }
    }

    pub(crate) fn disk_taken(
        &mut self,
        pane: &PaneId,
        took: DiskTake,
        cx: &mut Context<'_, Self>,
    ) {
        match took {
            DiskTake::Kept => {},
            DiskTake::Taken => {
                self.send_page_text(pane, cx);
                self.send_preview_texts(pane, cx);
            },
            DiskTake::Conflicted => {
                self.stop_waiting(pane, cx);
                self.tell_disk(pane, |name| FileNotice::ChangedOnDisk { name }, cx);
            },
            DiskTake::Crossed => {
                self.send_page_text(pane, cx);
                self.tell_disk(pane, |name| FileNotice::Crossed { name }, cx);
            },
        }
    }

    pub(crate) fn file_moved(
        &mut self,
        moved: &store::FileMove,
        cx: &mut Context<'_, Self>,
    ) {
        let (commands, kept) = self.editors.retarget(self.layout.layout(), moved, cx);
        let named = kept.into_iter().filter_map(|(pane, why)| {
            let name = self.editors.file_name(&pane)?;
            Some((pane, FileNotice::Renamed { name, why }))
        });
        for (pane, said) in named.collect::<Vec<_>>() {
            self.show_toast(&format!("kept:{pane}"), said.content(), cx);
        }
        if !commands.is_empty() {
            self.apply(commands, cx);
        }
    }

    fn disk_missing(
        &mut self,
        missing: (&PaneId, editor::OpenFailure, editorview::SaveMark),
        cx: &mut Context<'_, Self>,
    ) {
        let pane = missing.0;
        let was_comparing = self.editors.is_comparing(pane);
        let is_news = self.editors.disk_missing(missing, cx);
        if was_comparing {
            self.compared(pane, cx);
        }
        if !is_news {
            return;
        }
        let is_dirty = self.editors.is_dirty(pane, cx);
        if let Some(name) = self.editors.file_name(pane).filter(|_| is_dirty) {
            let said = FileNotice::Gone { name }.content();
            self.show_toast(&format!("gone:{pane}"), said, cx);
        }
        self.refresh(cx);
    }

    fn tell_disk(
        &self,
        pane: &PaneId,
        notice: fn(String) -> FileNotice,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(name) = self.editors.file_name(pane) {
            self.show_toast(&format!("disk:{pane}"), notice(name).content(), cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_file_without_changes_follows_the_computer(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.change_on_disk("a.rs", "newer");
        assert_eq!(screen.text_of("a.rs"), "newer");
        assert_eq!(screen.toasts(), [] as [String; 0]);
    }

    #[gpui::test]
    fn a_file_edited_here_and_changed_on_the_computer_warns_and_then_saves(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.type_into_file("x");
        screen.change_on_disk("a.rs", "newer");
        assert_eq!(screen.text_of("a.rs"), "xsaved", "nothing typed is lost");
        assert!(screen.is_marked("a.rs"));
        let said = screen.toasts();
        assert_eq!(said.len(), 1, "{said:?}");
        assert!(said[0].contains("on-disk version"), "{said:?}");
        screen.save();
        assert_eq!(screen.written().as_deref(), Some("xsaved"));
        assert!(!screen.is_marked("a.rs"));
    }
}
