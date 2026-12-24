use editorview::DiskTake;
use gpui::App;
use protocol::PaneId;

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::document_source::NOT_FOUND;
use crate::panes::surface::editor::document::editor_panes::EditorPanes;
use crate::panes::surface::editor::document::save_answers::{reread_failed, reread_into};
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
use store::{DocumentText, FileDone};

impl EditorPanes {
    pub(crate) fn is_writing(
        &self,
        pane: &PaneId,
    ) -> bool {
        let writes = self.writes.borrow();
        writes.contains_key(pane) || writes.values().any(|write| write.waits(pane))
    }

    pub(super) fn waits_for_a_write(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> bool {
        let shown = self.document_of(pane, cx);
        let mut writes = self.writes.borrow_mut();
        let busy = writes.iter_mut().find(|(writer, write)| {
            *writer == pane || shown.as_ref().is_some_and(|shown| write.is_of(shown))
        });
        busy.map(|(_, write)| write.wait(pane)).is_some()
    }

    pub(super) fn is_writing_text(
        &self,
        (pane, disk): (&PaneId, &str),
        cx: &App,
    ) -> bool {
        let Some(shown) = self.document_of(pane, cx) else {
            return false;
        };
        let writes = self.writes.borrow();
        writes
            .values()
            .any(|write| write.holds(disk) && write.is_of(&shown))
    }

    pub(crate) fn reload(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        if self.unavailable_target(pane).is_some() {
            return self.retry(pane);
        }
        let panes = self.panes.borrow();
        let Some(followed) = panes.get(pane) else {
            return;
        };
        let (Some(document), Some(file)) = (followed.document(cx), &followed.target.file) else {
            return;
        };
        let since = document.read(cx).save_mark();
        let done = reloaded_into(self.requests.clone(), pane.clone(), since);
        if let Err(error) = self.documents.read(&followed.target.chat, file, done) {
            tracing::debug!(%error, %pane, "a reloaded file could not be read");
        }
    }

    pub(crate) fn write_conflicted(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        let waiting = self.waiting_on(pane);
        for other in waiting.iter().filter(|other| *other != pane) {
            send(&self.requests, ShellRequest::SaveAbandoned(other.clone()));
        }
        let reader = Some(pane).filter(|pane| self.contains(pane));
        let Some(pane) = reader.or_else(|| waiting.first()) else {
            return;
        };
        let failure = |path: &str| editor::OpenFailure::of(path, NOT_FOUND, None);
        self.reread(pane, cx, |pane, path, since| DocumentRequest::DiskMissing {
            pane,
            failure: failure(path),
            since,
        });
    }

    pub(crate) fn recreate(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        self.reread(pane, cx, |pane, _, _| DocumentRequest::StillGone { pane });
    }

    fn reread(
        &self,
        pane: &PaneId,
        cx: &App,
        gone: impl FnOnce(PaneId, &str, editorview::SaveMark) -> DocumentRequest,
    ) {
        let panes = self.panes.borrow();
        let Some(followed) = panes.get(pane) else {
            return;
        };
        let (Some(document), Some(file)) = (followed.document(cx), &followed.target.file) else {
            return;
        };
        let since = document.read(cx).save_mark();
        let gone = gone(pane.clone(), file.as_str(), since);
        let done = reread_into(self.requests.clone(), pane.clone(), (since, gone));
        if let Err(error) = self.documents.read(&followed.target.chat, file, done) {
            send(&self.requests, reread_failed(pane.clone(), &error));
        }
    }

    pub(crate) fn take_up_disk(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        let read = self.panes.borrow().get(pane).and_then(|followed| {
            let document = followed.document(cx)?;
            let document = document.read(cx);
            let file = followed.target.file.clone()?;
            let chat = followed.target.chat.clone();
            let told = document.has_disk_conflict();
            told.then(|| (pane.clone(), chat, file, document.save_mark()))
        });
        if let Some(read) = read {
            self.read_again(read);
        }
    }

    pub(crate) fn take_reloaded(
        &self,
        (pane, (disk, since)): (&PaneId, (&DocumentText, editorview::SaveMark)),
        cx: &mut App,
    ) -> DiskTake {
        let Some(document) = self.document_of(pane, cx) else {
            return DiskTake::Kept;
        };
        document.update(cx, |document, cx| {
            let took = document.take_reloaded_text((&disk.text, since), cx);
            document.note_version((&disk.text, disk.version.as_deref()));
            took
        })
    }

    pub(crate) fn document_of(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> Option<gpui::Entity<editorview::Document>> {
        self.panes
            .borrow()
            .get(pane)
            .and_then(|followed| followed.document(cx))
    }

    pub(crate) fn is_dirty(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> bool {
        self.panes
            .borrow()
            .get(pane)
            .and_then(|followed| followed.document(cx))
            .is_some_and(|document| document.read(cx).is_dirty(cx))
    }
}

fn reloaded_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    since: editorview::SaveMark,
) -> FileDone<DocumentText> {
    Box::new(move |result| match result {
        Ok(text) => send(
            &requests,
            ShellRequest::Document(DocumentRequest::Reloaded { pane, text, since }),
        ),
        Err(error) => tracing::debug!(%error, %pane, "a reloaded file did not read"),
    })
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Focusable as _, TestAppContext};
    use serde_json::json;

    use super::*;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        PANE, PATH, TEXT, landed, layout_with, panes_over, shown_in,
    };
    use crate::shell::inbox::request::shell_request::ShellRequest;
    use crate::system::test_support::FakeDocuments;

    #[gpui::test]
    fn a_reload_reads_the_file_again_and_shows_it_as_saved_over_the_edits(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (view, window) = shown_in(&panes, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input("x");
        while heard.try_recv().is_ok() {}
        documents.holding(PATH, "changed\n");
        let pane = PaneId::new(PANE).unwrap();
        window.update(|_, cx| panes.reload(&pane, cx));
        let Ok(ShellRequest::Document(DocumentRequest::Reloaded { pane, text, since })) =
            heard.try_recv()
        else {
            panic!("the file reads again");
        };
        let taken = window.update(|_, cx| panes.take_reloaded((&pane, (&text, since)), cx));
        assert_eq!(taken, DiskTake::Taken);
        let shown = view.read_with(window, editorview::EditorView::text);
        assert_eq!(shown, "changed\n");
        assert!(!window.update(|_, cx| panes.is_dirty(&pane, cx)), "clean");
    }

    #[gpui::test]
    fn a_told_tab_undone_to_its_saved_text_takes_the_disk_text(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (view, window) = shown_in(&panes, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input("x");
        let pane = PaneId::new(PANE).unwrap();
        let document = window.update(|_, cx| panes.document_of(&pane, cx));
        let document = document.expect("shown");
        document.update(window, |document, cx| {
            let since = document.save_mark();
            document.take_disk_text(("changed\n", since), cx);
        });
        window.simulate_keystrokes("backspace");
        while heard.try_recv().is_ok() {}
        documents.holding(PATH, "changed\n");
        window.update(|_, cx| panes.take_up_disk(&pane, cx));
        let Ok(ShellRequest::Document(DocumentRequest::DiskRead { text, since, .. })) =
            heard.try_recv()
        else {
            panic!("read as any outside change is");
        };
        window.simulate_input("y");
        let took = window.update(|_, cx| panes.take_disk((&pane, (&text, since)), cx));
        assert_eq!(took, DiskTake::Conflicted, "typed since, so told");
        let shown = view.read_with(window, editorview::EditorView::text);
        assert!(shown.contains('y'), "the typing is kept: {shown:?}");
    }
}
