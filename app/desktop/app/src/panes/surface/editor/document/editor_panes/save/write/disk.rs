use editorview::{DiskTake, SaveMark};
use gpui::App;
use protocol::{DocumentPath, PaneId};
use store::DocumentText;

use crate::panes::surface::editor::document::document_source::disk_into;
use crate::panes::surface::editor::document::editor_panes::load::follow::followed::Followed;
use crate::panes::surface::editor::document::editor_panes::{EditorPanes, EditorTarget, PanePhase};
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;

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
        self.compare_again(|followed| Self::touches(followed, (thread, path)), cx);
        self.retry_unavailable((thread, path));
    }

    fn retry_unavailable(
        &self,
        (thread, path): (&str, Option<&str>),
    ) {
        let failed: Vec<(PaneId, EditorTarget)> = self
            .panes
            .borrow()
            .iter()
            .filter(|(_, followed)| matches!(followed.phase, PanePhase::Unavailable(_)))
            .filter(|(_, followed)| Self::touches(followed, (thread, path)))
            .map(|(pane, followed)| (pane.clone(), followed.target.clone()))
            .collect();
        for (pane, target) in failed {
            self.start_read(&pane, &target);
        }
    }

    pub(super) fn read_before_writing(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        let read = self.panes.borrow().get(pane).and_then(|followed| {
            let file = followed.target.file.clone()?;
            let since = followed.document(cx)?.read(cx).save_mark();
            let chat = followed.target.chat.clone();
            Some((pane.clone(), chat, file, since.for_autosave()))
        });
        if let Some(read) = read {
            self.read_again(read);
        }
    }

    pub(crate) fn disk_missing(
        &self,
        (pane, failure, since): (&PaneId, editor::OpenFailure, SaveMark),
        cx: &App,
    ) -> bool {
        self.heard_of_the_disk(pane, (&failure, cx));
        let mut panes = self.panes.borrow_mut();
        let Some(followed) = panes.get_mut(pane) else {
            return false;
        };
        let Some(document) = followed.document(cx) else {
            return false;
        };
        let document = document.read(cx);
        if !document.save_mark().same_save(since) {
            return false;
        }
        let dirty = document.is_dirty(cx);
        if dirty && followed.target.is_named_absent_by(&failure) {
            return !std::mem::replace(&mut followed.told_gone, true);
        }
        if dirty {
            self.say_unreadable(&failure, since);
        }
        if dirty || since.asks_autosave() {
            return false;
        }
        followed.phase = PanePhase::Unavailable(failure);
        true
    }

    fn say_unreadable(
        &self,
        failure: &editor::OpenFailure,
        since: SaveMark,
    ) {
        if since.asks_autosave() {
            return self.say_not_autosaved(since);
        }
        let said = store::Outcome::Refused {
            title: failure.title().to_owned(),
            reason: "Your changes are kept.".to_owned(),
        };
        send(&self.requests, ShellRequest::Outcome(said));
    }

    fn say_not_autosaved(
        &self,
        since: SaveMark,
    ) {
        if since.asks_autosave() {
            send(&self.requests, not_on_disk());
        }
    }

    pub(super) fn read_again(
        &self,
        (pane, chat, file, since): (PaneId, String, DocumentPath, SaveMark),
    ) {
        let done = disk_into(self.requests.clone(), pane.clone(), (file.clone(), since));
        if let Err(error) = self.documents.read(&chat, &file, done) {
            tracing::debug!(%error, %pane, "a changed file could not be read again");
            self.say_not_autosaved(since);
        }
    }

    pub(crate) fn take_disk(
        &self,
        (pane, read): (&PaneId, (&DocumentText, SaveMark)),
        cx: &mut App,
    ) -> DiskTake {
        self.found(pane);
        let Some(document) = self.document_of(pane, cx) else {
            self.keep_for_draw(pane, read.0);
            return DiskTake::Kept;
        };
        let (disk, since) = read;
        if since.asks_autosave() && self.autosaved_over((pane, disk), since, cx) {
            return DiskTake::Kept;
        }
        let read = (disk.text.as_str(), disk.version.as_deref(), since);
        document.update(cx, |document, cx| document.take_disk_version(read, cx))
    }

    fn autosaved_over(
        &self,
        (pane, disk): (&PaneId, &DocumentText),
        since: SaveMark,
        cx: &mut App,
    ) -> bool {
        let Some(document) = self.document_of(pane, cx) else {
            return false;
        };
        let held = document.read(cx);
        if !since.same_save(held.save_mark()) {
            self.autosave(pane, cx);
            return true;
        }
        let kept = !held.is_overtaken() && held.saved_text() == disk.text;
        let ours = kept || held.text(cx) == disk.text;
        let writing = self.is_writing_text((pane, &disk.text), cx);
        let dirty = held.is_dirty(cx);
        if ours && !writing {
            document.update(cx, |document, _| document.rebase(disk.version.as_deref()));
        }
        let untouched = ours || writing;
        if untouched && dirty {
            self.write(pane, cx);
        }
        untouched
    }

    fn keep_for_draw(
        &self,
        pane: &PaneId,
        disk: &DocumentText,
    ) {
        let mut panes = self.panes.borrow_mut();
        let phase = panes.get_mut(pane).map(|followed| &mut followed.phase);
        if let Some(PanePhase::Read(landed)) = phase {
            landed.disk = Some(disk.text.clone());
            landed.version.clone_from(&disk.version);
        }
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

fn not_on_disk() -> ShellRequest {
    ShellRequest::Outcome(store::Outcome::Refused {
        title: "File not saved".to_owned(),
        reason: "The file on disk could not be read as text. Your changes are kept.".to_owned(),
    })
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
        window.update(|_, cx| panes.autosave(&pane, cx));
        assert_eq!(documents.writes(), [], "nothing recreates it unasked");
        while heard.try_recv().is_ok() {}
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert_eq!(documents.writes(), [], "a save asks before it creates");
        assert!(matches!(
            heard.try_recv(),
            Ok(ShellRequest::Document(DocumentRequest::SaveGone { .. }))
        ));
        window.update(|_, cx| panes.recreate(&pane, cx));
        assert_eq!(documents.writes(), [], "looked at the disk first");
        let Ok(ShellRequest::Document(DocumentRequest::StillGone { pane })) = heard.try_recv()
        else {
            panic!("still gone");
        };
        window.update(|_, cx| panes.write_new(&pane, cx));
        assert_eq!(documents.writes().len(), 1, "once agreed to");
    }

    fn save_refused_as_changed(
        documents: &FakeDocuments,
        (panes, heard): (&EditorPanes, &async_channel::Receiver<ShellRequest>),
        window: &mut gpui::VisualTestContext,
    ) -> ShellRequest {
        let pane = PaneId::new(PANE).unwrap();
        while heard.try_recv().is_ok() {}
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert_eq!(documents.writes(), [], "nothing overwritten");
        assert!(matches!(
            heard.try_recv(),
            Ok(ShellRequest::Document(
                DocumentRequest::SaveConflicted { .. }
            ))
        ));
        window.update(|_, cx| panes.write_conflicted(&pane, cx));
        heard.try_recv().expect("the file is read again")
    }

    #[gpui::test]
    fn a_save_over_a_file_changed_unheard_is_refused_then_overwrites_once_told(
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
        window.simulate_input("x");
        documents.holding(PATH, "theirs\n");
        let told = save_refused_as_changed(&documents, (&panes, &heard), window);
        let ShellRequest::Document(DocumentRequest::DiskRead { pane, text, since }) = told else {
            panic!("its new text: {told:?}");
        };
        let took = window.update(|_, cx| panes.take_disk((&pane, (&text, since)), cx));
        assert_eq!(took, DiskTake::Conflicted, "the question already asked");
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert_eq!(documents.writes().len(), 1, "asked for again");
        let told = FakeDocuments::version_of("theirs\n");
        assert_eq!(
            documents.bases().last(),
            Some(&Some(told)),
            "over what was told"
        );
    }

    fn told_of_a_change(
        (panes, heard): (&EditorPanes, &async_channel::Receiver<ShellRequest>),
        window: &mut gpui::VisualTestContext,
    ) -> DiskTake {
        while heard.try_recv().is_ok() {}
        window.update(|_, cx| panes.disk_changed(("c1", None), cx));
        let Ok(ShellRequest::Document(DocumentRequest::DiskRead { pane, text, since })) =
            heard.try_recv()
        else {
            panic!("it reads again");
        };
        window.update(|_, cx| panes.take_disk((&pane, (&text, since)), cx))
    }

    #[gpui::test]
    fn a_second_outside_change_is_told_again_and_never_overwritten_unheard(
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
        window.simulate_input("x");
        let rig = (&*panes, &heard);
        documents.holding(PATH, "one\n");
        let first = told_of_a_change(rig, window);
        documents.holding(PATH, "two\n");
        let second = told_of_a_change(rig, window);
        assert_eq!(
            (first, second),
            (DiskTake::Conflicted, DiskTake::Conflicted)
        );
        documents.holding(PATH, "three\n");
        save_refused_as_changed(&documents, (&panes, &heard), window);
    }

    #[gpui::test]
    fn a_file_gone_between_the_read_and_the_save_is_not_made_again_unasked(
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
        window.simulate_input("x");
        documents.refusing(PATH, 404);
        let told = save_refused_as_changed(&documents, (&panes, &heard), window);
        let ShellRequest::Document(DocumentRequest::DiskMissing {
            pane,
            failure,
            since,
        }) = told
        else {
            panic!("it is gone: {told:?}");
        };
        assert!(window.update(|_, cx| panes.disk_missing((&pane, failure, since), cx)));
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert_eq!(documents.writes(), []);
        assert!(matches!(
            heard.try_recv(),
            Ok(ShellRequest::Document(DocumentRequest::SaveGone { .. }))
        ));
    }

    #[gpui::test]
    fn a_file_back_by_the_time_it_is_agreed_to_is_not_written_over(cx: &mut TestAppContext) {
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
        documents.holding(PATH, "back\n");
        while heard.try_recv().is_ok() {}
        let pane = PaneId::new(PANE).unwrap();
        window.update(|_, cx| panes.recreate(&pane, cx));
        assert!(matches!(
            heard.try_recv(),
            Ok(ShellRequest::Document(DocumentRequest::DiskRead { .. }))
        ));
        assert_eq!(documents.writes(), []);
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
    fn an_edited_file_that_is_no_longer_text_is_reported(cx: &mut TestAppContext) {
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
        documents.refusing(PATH, 404);
        window.update(|_, cx| panes.disk_changed(("c1", Some(PATH)), cx));
        let Ok(ShellRequest::Document(DocumentRequest::DiskMissing { pane, since, .. })) =
            heard.try_recv()
        else {
            panic!("the file reads again");
        };
        let failure = editor::OpenFailure::not_utf8(PATH, "shown");
        window.update(|_, cx| panes.disk_missing((&pane, failure, since), cx));
        assert!(
            matches!(heard.try_recv(), Ok(ShellRequest::Outcome(_))),
            "said"
        );
    }

    fn autosaved_over_nothing(
        (panes, heard): (&EditorPanes, &async_channel::Receiver<ShellRequest>),
        pane: &PaneId,
        window: &mut gpui::VisualTestContext,
    ) -> bool {
        while heard.try_recv().is_ok() {}
        window.update(|_, cx| panes.autosave(pane, cx));
        let Ok(ShellRequest::Document(DocumentRequest::DiskMissing {
            pane,
            failure,
            since,
        })) = heard.try_recv()
        else {
            panic!("the autosave looks at the disk first");
        };
        let told = window.update(|_, cx| panes.disk_missing((&pane, failure, since), cx));
        assert!(heard.try_recv().is_err(), "nothing else is said");
        told
    }

    #[gpui::test]
    fn autosaving_a_deleted_file_names_it_missing_only_once(cx: &mut TestAppContext) {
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
        documents.refusing(PATH, 404);
        let pane = PaneId::new(PANE).unwrap();
        let first = autosaved_over_nothing((&panes, &heard), &pane, window);
        let second = autosaved_over_nothing((&panes, &heard), &pane, window);
        assert_eq!([first, second], [true, false]);
        assert_eq!(documents.writes(), []);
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

    #[gpui::test]
    fn a_file_that_comes_back_reads_again_on_its_change(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        documents.holding(PATH, TEXT);
        cx.update(|cx| panes.disk_changed(("c1", Some(PATH)), cx));
        assert_eq!(landed(&panes, &heard), Landing::Shown);
    }

    #[gpui::test]
    fn a_draft_over_a_file_no_longer_utf_8_is_shown_and_kept(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, _heard) = panes_over(&documents);
        let draft = editor::Draft {
            uri: editor::workspace_uri("w1", PATH),
            text: "typed".to_owned(),
            saved_text: TEXT.to_owned(),
            detached: false,
            version: None,
        };
        panes.write_draft(draft).unwrap();
        panes.follow(&layout_with(json!({"path": PATH})), None);
        let pane = PaneId::new(PANE).unwrap();
        let unread = editor::OpenFailure::not_utf8(PATH, "caf");
        panes.land(&pane, Err(unread));
        let (view, window) = shown_in(&panes, cx);
        let shown = view.read_with(window, editorview::EditorView::text);
        assert_eq!(shown, "typed");
    }
}
