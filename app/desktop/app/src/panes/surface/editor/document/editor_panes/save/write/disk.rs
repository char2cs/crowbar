use editorview::{DiskTake, SaveMark};
use gpui::App;
use protocol::{DocumentPath, PaneId};

use crate::panes::surface::editor::document::document_source::disk_into;
use crate::panes::surface::editor::document::editor_panes::load::follow::followed::Followed;
use crate::panes::surface::editor::document::editor_panes::{EditorPanes, EditorTarget, PanePhase};

impl EditorPanes {
    pub(crate) fn disk_changed(
        &self,
        (thread, path): (&str, Option<&str>),
        cx: &App,
    ) {
        let reads: Vec<(PaneId, String, DocumentPath, SaveMark)> = self
            .panes
            .borrow()
            .iter()
            .filter(|(_, followed)| Self::touches(followed, (thread, path)))
            .filter(|(pane, followed)| followed.awaits_draw() || self.leads(pane, cx))
            .filter_map(|(pane, followed)| {
                let file = followed.target.file.clone()?;
                let document = followed.document(cx);
                let since = document.map(|document| document.read(cx).save_mark());
                let since = since.unwrap_or_default();
                Some((pane.clone(), followed.target.chat.clone(), file, since))
            })
            .collect();
        for read in reads {
            self.read_again(read);
        }
        if path.is_none() {
            self.retry_unavailable(thread);
        }
    }

    fn retry_unavailable(
        &self,
        thread: &str,
    ) {
        let failed: Vec<(PaneId, EditorTarget)> = self
            .panes
            .borrow()
            .iter()
            .filter(|(_, followed)| matches!(followed.phase, PanePhase::Unavailable(_)))
            .filter(|(_, followed)| Self::touches(followed, (thread, None)))
            .map(|(pane, followed)| (pane.clone(), followed.target.clone()))
            .collect();
        for (pane, target) in failed {
            self.start_read(&pane, &target);
        }
    }

    pub(crate) fn disk_missing(
        &self,
        (pane, failure, since): (&PaneId, editor::OpenFailure, SaveMark),
        cx: &App,
    ) -> bool {
        let mut panes = self.panes.borrow_mut();
        let Some(followed) = panes.get_mut(pane) else {
            return false;
        };
        let unmoved = followed.document(cx).filter(|document| {
            let document = document.read(cx);
            document.save_mark() == since
        });
        let Some(document) = unmoved else {
            return false;
        };
        if document.read(cx).is_dirty(cx) {
            return !std::mem::replace(&mut followed.gone, true);
        }
        followed.phase = PanePhase::Unavailable(failure);
        true
    }

    fn read_again(
        &self,
        (pane, chat, file, since): (PaneId, String, DocumentPath, SaveMark),
    ) {
        let done = disk_into(self.requests.clone(), pane.clone(), (file.clone(), since));
        if let Err(error) = self.documents.read(&chat, &file, done) {
            tracing::debug!(%error, %pane, "a changed file could not be read again");
        }
    }

    pub(crate) fn take_disk(
        &self,
        (pane, read): (&PaneId, (&str, SaveMark)),
        cx: &mut App,
    ) -> DiskTake {
        self.found(pane);
        let Some(document) = self.document_of(pane, cx) else {
            self.keep_for_draw(pane, read.0);
            return DiskTake::Kept;
        };
        document.update(cx, |document, cx| document.take_disk_text(read, cx))
    }

    pub(crate) fn is_gone(
        &self,
        pane: &PaneId,
    ) -> bool {
        let panes = self.panes.borrow();
        panes.get(pane).is_some_and(|followed| followed.gone)
    }

    pub(super) fn found(
        &self,
        pane: &PaneId,
    ) {
        if let Some(followed) = self.panes.borrow_mut().get_mut(pane) {
            followed.gone = false;
        }
    }

    fn keep_for_draw(
        &self,
        pane: &PaneId,
        disk: &str,
    ) {
        let mut panes = self.panes.borrow_mut();
        let phase = panes.get_mut(pane).map(|followed| &mut followed.phase);
        if let Some(PanePhase::Read(landed)) = phase {
            landed.disk = Some(disk.to_owned());
        }
    }

    pub(crate) fn file_name(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let panes = self.panes.borrow();
        let file = panes.get(pane)?.target.file.as_ref()?.as_str();
        Some(file.rsplit('/').next().unwrap_or(file).to_owned())
    }

    fn touches(
        followed: &Followed,
        (thread, path): (&str, Option<&str>),
    ) -> bool {
        let Some(file) = &followed.target.file else {
            return false;
        };
        let named = path.is_none_or(|path| {
            let below = file.as_str().strip_prefix(path);
            below.is_some_and(|below| below.is_empty() || below.starts_with('/'))
        });
        named && !file.is_host() && followed.target.chat == thread
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use serde_json::json;

    use super::*;
    use crate::panes::surface::editor::document::document_request::DocumentRequest;
    use crate::panes::surface::editor::document::editor_panes::Landing;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        Opened, PANE, PATH, TEXT, landed, layout_with, opened, panes_over, shown_in,
    };
    use crate::shell::inbox::request::shell_request::ShellRequest;
    use crate::system::test_support::FakeDocuments;

    #[gpui::test]
    fn a_file_changed_in_its_thread_reads_again_and_a_clean_view_shows_disk(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (view, window) = shown_in(&panes, cx);
        documents.holding(PATH, "changed\n");
        let changes = [
            ("c2", Some(PATH)),
            ("c1", Some("src/other.ts")),
            ("c1", Some(PATH)),
        ];
        for change in changes {
            window.update(|_, cx| panes.disk_changed(change, cx));
        }
        let Ok(ShellRequest::Document(DocumentRequest::DiskRead { pane, text, since })) =
            heard.try_recv()
        else {
            panic!("the changed file reads again");
        };
        assert!(
            heard.try_recv().is_err(),
            "only its own file in its own thread"
        );
        assert_eq!(pane, PaneId::new(PANE).unwrap());
        let taken = window.update(|_, cx| panes.take_disk((&pane, (&text, since)), cx));
        assert_eq!(taken, DiskTake::Taken);
        assert_eq!(
            view.read_with(window, editorview::EditorView::text),
            "changed\n"
        );
    }

    #[gpui::test]
    fn a_file_changed_before_its_tab_is_first_drawn_opens_with_the_new_text(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        documents.holding(PATH, "changed\n");
        cx.update(|cx| panes.disk_changed(("c1", Some(PATH)), cx));
        let Ok(ShellRequest::Document(DocumentRequest::DiskRead { pane, text, since })) =
            heard.try_recv()
        else {
            panic!("the file not yet drawn reads again");
        };
        cx.update(|cx| panes.take_disk((&pane, (&text, since)), cx));
        let (view, window) = shown_in(&panes, cx);
        let shown = view.read_with(window, editorview::EditorView::text);
        assert_eq!(shown, "changed\n");
    }

    fn gone_and_heard(
        documents: &FakeDocuments,
        (panes, heard): (&EditorPanes, &async_channel::Receiver<ShellRequest>),
        window: &mut gpui::VisualTestContext,
    ) -> bool {
        documents.refusing(PATH, 404);
        window.update(|_, cx| panes.disk_changed(("c1", None), cx));
        let Ok(ShellRequest::Document(DocumentRequest::DiskMissing {
            pane,
            failure,
            since,
        })) = heard.try_recv()
        else {
            return false;
        };
        window.update(|_, cx| panes.disk_missing((&pane, failure, since), cx))
    }

    #[gpui::test]
    fn an_edited_file_gone_from_disk_says_so_and_is_not_saved_on_its_own(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let Opened {
            panes,
            heard,
            window,
            ..
        } = opened(&documents, cx);
        window.simulate_input("x");
        window.run_until_parked();
        while heard.try_recv().is_ok() {}
        assert!(gone_and_heard(&documents, (&panes, &heard), window), "told");
        let pane = PaneId::new(PANE).unwrap();
        assert!(panes.is_gone(&pane));
        window.update(|_, cx| panes.autosave(&pane, cx));
        assert_eq!(documents.writes(), [], "nothing recreates it unasked");
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert_eq!(documents.writes().len(), 1, "an asked save does");
    }

    #[gpui::test]
    fn a_folder_gone_from_disk_is_heard_by_the_files_open_under_it(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        documents.refusing(PATH, 404);
        let folder = PATH.split('/').next().unwrap();
        cx.update(|cx| panes.disk_changed(("c1", Some(folder)), cx));
        assert!(matches!(
            heard.try_recv(),
            Ok(ShellRequest::Document(DocumentRequest::DiskMissing { .. }))
        ));
    }

    #[gpui::test]
    fn a_clean_file_gone_from_disk_is_unavailable_until_a_sync_finds_it_again(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let Opened {
            panes,
            heard,
            window,
            ..
        } = opened(&documents, cx);
        assert!(gone_and_heard(&documents, (&panes, &heard), window));
        let pane = PaneId::new(PANE).unwrap();
        let unavailable = |panes: &EditorPanes| {
            let panes = panes.panes.borrow();
            matches!(
                panes.get(&pane).map(|f| &f.phase),
                Some(PanePhase::Unavailable(_))
            )
        };
        assert!(unavailable(&panes), "the tab says the file is gone");
        documents.holding(PATH, TEXT);
        window.update(|_, cx| panes.disk_changed(("c1", None), cx));
        assert_eq!(
            landed(&panes, &heard),
            Landing::Shown,
            "back on the next sync"
        );
    }

    #[gpui::test]
    fn a_dirty_file_gone_from_disk_keeps_its_edits(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let Opened {
            panes,
            heard,
            window,
            ..
        } = opened(&documents, cx);
        window.simulate_input("x");
        assert!(!gone_and_heard(&documents, (&panes, &heard), window));
    }
}
