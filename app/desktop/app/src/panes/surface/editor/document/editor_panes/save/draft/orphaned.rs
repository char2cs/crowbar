use editorview::SaveMark;
use gpui::App;
use protocol::{DocumentPath, PaneId};

use crate::panes::surface::editor::document::document_source::compared_into;
use crate::panes::surface::editor::document::editor_panes::EditorPanes;
use crate::panes::surface::editor::document::editor_panes::load::follow::compare::Compare;
use crate::panes::surface::editor::document::editor_panes::load::follow::followed::Followed;
use crate::panes::surface::editor::document::editor_panes::load::land::landed::Landed;
use crate::panes::surface::editor::document::editor_panes::load::land::pane_phase::PanePhase;
use crate::panes::surface::editor::document::editor_panes::save::draft::keying::{
    not_compared, orphan_key,
};
use crate::panes::surface::editor::document::editor_panes::view::show::pane_view::PaneView;
use crate::shell::inbox::signal::request_queue::send;

type Due = (PaneId, String, DocumentPath, SaveMark);

impl EditorPanes {
    pub(crate) fn show_kept_draft(
        &self,
        pane: &PaneId,
    ) {
        let mut panes = self.panes.borrow_mut();
        let Some(followed) = panes.get_mut(pane) else {
            return;
        };
        let Some(key) = orphan_key(&followed.target) else {
            return;
        };
        let Some(draft) = self.drafts.borrow().get(&key.uri).cloned() else {
            return;
        };
        let landed = Landed {
            draft: Some(draft),
            ..Landed::default()
        };
        landed.tell_dirty((pane, &self.requests));
        self.source_shown.show(key.uri.clone(), PaneView::Source);
        self.compares
            .borrow_mut()
            .entry(key.uri.clone())
            .or_insert(Compare::Due);
        followed.key = Some(key);
        followed.phase = PanePhase::Read(landed);
    }

    pub(crate) fn read_returned(
        &self,
        cx: &App,
    ) {
        let due: Vec<String> = self
            .compares
            .borrow()
            .iter()
            .filter(|(_, compare)| **compare == Compare::Due)
            .map(|(uri, _)| uri.clone())
            .collect();
        for uri in due {
            self.ask(&uri, Compare::Asked, cx);
        }
    }

    pub(crate) fn compare_again(
        &self,
        changed: impl Fn(&Followed) -> bool,
        cx: &App,
    ) {
        let panes = self.panes.borrow();
        let touched = panes.values().filter(|followed| changed(followed));
        let failed = |uri: &String| self.compares.borrow().get(uri) == Some(&Compare::Failed);
        let uris: Vec<String> = touched
            .filter_map(|followed| self.held_as(followed))
            .filter(failed)
            .collect();
        drop(panes);
        for uri in uris {
            self.ask(&uri, Compare::Again, cx);
        }
    }

    fn ask(
        &self,
        uri: &str,
        state: Compare,
        cx: &App,
    ) {
        let found = self.panes.borrow().iter().find_map(|(pane, followed)| {
            (self.held_as(followed).as_deref() == Some(uri))
                .then(|| self.read_of(pane, followed, cx))?
        });
        let Some((pane, chat, file, since)) = found else {
            return;
        };
        self.compares.borrow_mut().insert(uri.to_owned(), state);
        let done = compared_into(self.requests.clone(), pane.clone(), (file.clone(), since));
        if let Err(error) = self.documents.read(&chat, &file, done) {
            tracing::debug!(%error, %pane, "a kept draft could not be compared yet");
            self.compare_failed(&pane);
        }
    }

    fn read_of(
        &self,
        pane: &PaneId,
        followed: &Followed,
        cx: &App,
    ) -> Option<Due> {
        let chat = followed.target.owner.clone();
        (self.chats.workspaces)(&chat)?;
        let file = followed.target.file.clone()?;
        let document = followed.document(cx);
        let since = document.map(|document| document.read(cx).save_mark());
        Some((pane.clone(), chat, file, since.unwrap_or_default()))
    }

    fn uri_shown(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let panes = self.panes.borrow();
        self.held_as(panes.get(pane)?)
    }

    pub(crate) fn held_as(
        &self,
        followed: &Followed,
    ) -> Option<String> {
        let kept = followed.key.as_ref().map(|key| key.uri.clone());
        kept.or_else(|| self.document_uri(&followed.target))
    }

    pub(crate) fn compared(
        &self,
        pane: &PaneId,
    ) {
        if let Some(uri) = self.uri_shown(pane) {
            self.compares.borrow_mut().remove(&uri);
        }
    }

    pub(crate) fn heard_of_the_disk(
        &self,
        pane: &PaneId,
        (failure, cx): (&editor::OpenFailure, &App),
    ) {
        let absent = self
            .panes
            .borrow()
            .get(pane)
            .is_some_and(|followed| followed.target.is_named_absent_by(failure));
        if !absent {
            self.put_off(pane);
            return;
        }
        if self.document_of(pane, cx).is_some() {
            self.compared(pane);
        }
    }

    pub(crate) fn compare_failed(
        &self,
        pane: &PaneId,
    ) {
        if self.put_off(pane) == Some(Compare::Asked) {
            send(&self.requests, not_compared());
        }
    }

    fn put_off(
        &self,
        pane: &PaneId,
    ) -> Option<Compare> {
        let uri = self.uri_shown(pane)?;
        let mut compares = self.compares.borrow_mut();
        let compare = compares.get_mut(&uri)?;
        Some(std::mem::replace(compare, Compare::Failed))
    }

    pub(crate) fn waits_for_compare(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> bool {
        let Some(uri) = self.uri_shown(pane) else {
            return false;
        };
        let resolves = self
            .panes
            .borrow()
            .get(pane)
            .is_some_and(|followed| (self.chats.workspaces)(&followed.target.owner).is_some());
        let held = self.compares.borrow().get(&uri).copied();
        let Some(held) = held.filter(|_| resolves) else {
            return false;
        };
        let next = match held {
            Compare::Failed | Compare::Again => Compare::Again,
            Compare::Due | Compare::Asked => Compare::Asked,
        };
        self.ask(&uri, next, cx);
        true
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{App, TestAppContext, VisualTestContext};
    use serde_json::json;

    use super::*;
    use crate::panes::surface::editor::document::document_request::DocumentRequest;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        PANE, PATH, TEXT, layout_in, panes_over, shown_in, with_pane,
    };
    use crate::shell::inbox::request::shell_request::ShellRequest;
    use crate::system::test_support::FakeDocuments;

    const SECOND: &str = "f2";
    const HOSTS: &str = "/etc/hosts";

    struct Gone<'cx> {
        documents: Rc<FakeDocuments>,
        panes: Rc<EditorPanes>,
        heard: async_channel::Receiver<ShellRequest>,
        window: &'cx mut VisualTestContext,
    }

    fn pane(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
    }

    fn kept_draft(version: Option<String>) -> editor::Draft {
        editor::Draft {
            uri: editor::workspace_uri("c1", PATH),
            text: "typed".to_owned(),
            saved_text: TEXT.to_owned(),
            detached: false,
            version,
        }
    }

    fn gone(
        cx: &mut TestAppContext,
        version: Option<String>,
    ) -> Gone<'_> {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.depart("c1");
        let (panes, heard) = panes_over(&documents);
        panes.write_draft(kept_draft(version)).unwrap();
        panes.follow(&layout_in("c1", json!({"path": PATH})), None);
        panes.show_kept_draft(&pane(PANE));
        let (_, window) = shown_in(&panes, cx);
        Gone {
            documents,
            panes,
            heard,
            window,
        }
    }

    fn taken(
        panes: &EditorPanes,
        heard: ShellRequest,
        cx: &mut App,
    ) {
        let ShellRequest::Document(request) = heard else {
            return;
        };
        match request {
            DocumentRequest::DiskRead { pane, text, since } => {
                panes.take_disk((&pane, (&text, since)), cx);
            },
            DocumentRequest::DiskMissing {
                pane,
                failure,
                since,
            } => _ = panes.disk_missing((&pane, failure, since), cx),
            DocumentRequest::CompareFailed { pane } => panes.compare_failed(&pane),
            _ => {},
        }
    }

    impl Gone<'_> {
        fn save(&mut self) {
            let panes = Rc::clone(&self.panes);
            self.window.update(|_, cx| panes.write(&pane(PANE), cx));
        }

        fn thread_returns(&mut self) {
            self.documents.bring_back("c1");
            let panes = Rc::clone(&self.panes);
            self.window.update(|_, cx| panes.data_changed(cx));
        }

        fn disk_answers(&mut self) {
            let heard: Vec<ShellRequest> =
                std::iter::from_fn(|| self.heard.try_recv().ok()).collect();
            let panes = Rc::clone(&self.panes);
            self.window.update(|_, cx| delivered(&panes, heard, cx));
        }

        fn conflicted(&mut self) -> bool {
            let panes = Rc::clone(&self.panes);
            self.window.update(|_, cx| has_conflict(&panes, cx))
        }
    }

    fn delivered(
        panes: &EditorPanes,
        heard: Vec<ShellRequest>,
        cx: &mut App,
    ) {
        for request in heard {
            taken(panes, request, cx);
        }
    }

    fn has_conflict(
        panes: &EditorPanes,
        cx: &App,
    ) -> bool {
        conflict_of(panes, PANE, cx)
    }

    fn conflict_of(
        panes: &EditorPanes,
        name: &str,
        cx: &App,
    ) -> bool {
        let document = panes.document_of(&pane(name), cx).unwrap();
        document.read(cx).has_disk_conflict()
    }

    #[gpui::test]
    fn nothing_is_written_before_the_returned_file_was_read(cx: &mut TestAppContext) {
        let mut gone = gone(cx, None);
        gone.documents.holding(PATH, "newer\n");
        gone.thread_returns();
        gone.save();
        assert_eq!(gone.documents.writes(), []);
        gone.disk_answers();
        assert!(gone.conflicted(), "told the file moved");
    }

    #[gpui::test]
    fn a_deleted_file_is_made_again_only_by_a_save_after_the_answer(cx: &mut TestAppContext) {
        let mut gone = gone(cx, None);
        gone.documents.refusing(PATH, 404);
        gone.thread_returns();
        gone.save();
        assert_eq!(gone.documents.writes(), [], "nothing before the answer");
        gone.disk_answers();
        gone.save();
        assert_eq!(gone.documents.writes().len(), 1);
    }

    #[gpui::test]
    fn a_newer_file_conflicts_with_a_draft_that_knew_its_version(cx: &mut TestAppContext) {
        let mut gone = gone(cx, Some(FakeDocuments::version_of(TEXT)));
        gone.documents.holding(PATH, "newer\n");
        gone.thread_returns();
        gone.disk_answers();
        assert!(gone.conflicted());
    }

    #[gpui::test]
    fn an_unchanged_file_saves_as_usual_once_read(cx: &mut TestAppContext) {
        let mut gone = gone(cx, None);
        gone.documents.holding(PATH, TEXT);
        gone.thread_returns();
        gone.disk_answers();
        assert!(!gone.conflicted());
        gone.save();
        assert_eq!(gone.documents.writes().len(), 1);
        assert_eq!(
            gone.documents.bases(),
            [Some(FakeDocuments::version_of(TEXT))]
        );
    }

    const TWO_TABS: &str = r#"{"version":4,"shown":{"":1},"tabs":[{"id":1,"title":"","space":"","panes":{"h1":{"paneId":"h1","type":"core.chat","params":{"threadId":"c1"},"state":null},"f1":{"paneId":"f1","type":"core.editor","params":{"threadId":"c1"},"state":{"path":"src/pricing.ts"}}},"tree":{"node":"leaf","chat":"h1","tabs":["f1"],"active":"f1","pinned":0,"editorOpen":true,"chatSelected":false},"focused":"f1"},{"id":2,"title":"","space":"","panes":{"h2":{"paneId":"h2","type":"core.chat","params":{"threadId":"c2"},"state":null},"f2":{"paneId":"f2","type":"core.editor","params":{"threadId":"c1","slot":"2"},"state":{"path":"src/pricing.ts"}}},"tree":{"node":"leaf","chat":"h2","tabs":["f2"],"active":"f2","pinned":0,"editorOpen":true,"chatSelected":false},"focused":"f2"}]}"#;

    fn two_on_one_file(cx: &mut TestAppContext) -> (Rc<EditorPanes>, &mut VisualTestContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.depart("c1");
        let (panes, _heard) = panes_over(&documents);
        let draft = editor::Draft {
            uri: editor::workspace_uri("c1", PATH),
            text: "typed".to_owned(),
            saved_text: TEXT.to_owned(),
            detached: false,
            version: None,
        };
        panes.write_draft(draft).unwrap();
        let (layout, _) = layout::load(TWO_TABS.as_bytes()).unwrap().into_parts();
        panes.follow(&layout, None);
        panes.show_kept_draft(&pane(PANE));
        panes.show_kept_draft(&pane(SECOND));
        let (_, window) = shown_in(&panes, cx);
        window.update(|window, cx| panes.content(&pane(SECOND), window, cx));
        (panes, window)
    }

    #[gpui::test]
    fn two_panes_on_a_gone_file_hold_one_document(cx: &mut TestAppContext) {
        let (panes, window) = two_on_one_file(cx);
        let (first, second) = window.update(|_, cx| {
            let held = |name| panes.document_of(&pane(name), cx);
            (held(PANE), held(SECOND))
        });
        assert!(first.is_some());
        assert_eq!(first, second);
    }

    fn layout_of_both() -> layout::Layout {
        let state = json!({"path": HOSTS, "absolute": true});
        let gone = layout_in("c1", state.clone());
        with_pane(gone, (SECOND, "c2"), state)
    }

    fn beside_a_gone_pane<'a>(
        cx: &'a mut TestAppContext,
        on_disk: &str,
    ) -> Gone<'a> {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.depart("c1");
        documents.loading("c2");
        documents.holding(HOSTS, on_disk);
        let (panes, heard) = panes_over(&documents);
        let draft = editor::Draft {
            uri: editor::host_uri(HOSTS),
            text: "typed".to_owned(),
            saved_text: TEXT.to_owned(),
            detached: false,
            version: None,
        };
        panes.write_draft(draft).unwrap();
        let state = json!({"path": HOSTS, "absolute": true});
        panes.follow(&layout_in("c1", state), None);
        panes.show_kept_draft(&pane(PANE));
        let (_, window) = shown_in(&panes, cx);
        panes.follow(&layout_of_both(), None);
        window.update(|window, cx| panes.content(&pane(SECOND), window, cx));
        Gone {
            documents,
            panes,
            heard,
            window,
        }
    }

    impl Gone<'_> {
        fn live_saves(&mut self) {
            let panes = Rc::clone(&self.panes);
            self.window.update(|_, cx| panes.write(&pane(SECOND), cx));
        }

        fn live_is_compared(&mut self) -> bool {
            let panes = Rc::clone(&self.panes);
            self.window.update(|_, cx| panes.data_changed(cx));
            self.disk_answers();
            self.window.update(|_, cx| conflict_of(&panes, SECOND, cx))
        }
    }

    fn close_the_gone_pane(gone: &mut Gone<'_>) {
        let mut layout = layout_of_both();
        let close = layout::Command::ClosePane { pane: pane(PANE) };
        layout.apply(close).unwrap();
        gone.panes.follow(&layout, None);
    }

    fn moved_beside(
        cx: &mut TestAppContext,
        arrange: fn(&mut Gone<'_>),
    ) -> bool {
        let mut gone = beside_a_gone_pane(cx, "newer\n");
        arrange(&mut gone);
        gone.live_saves();
        assert_eq!(gone.documents.writes(), [], "not before the read");
        gone.live_is_compared()
    }

    #[gpui::test]
    fn a_live_pane_is_told_the_file_moved_beside_a_gone_pane(cx: &mut TestAppContext) {
        assert!(moved_beside(cx, |_| {}));
    }

    #[gpui::test]
    fn a_live_pane_is_told_the_file_moved_after_the_gone_pane_closed(cx: &mut TestAppContext) {
        assert!(moved_beside(cx, close_the_gone_pane));
    }

    #[gpui::test]
    fn a_live_pane_saves_as_usual_once_an_unchanged_file_was_read(cx: &mut TestAppContext) {
        let mut gone = beside_a_gone_pane(cx, TEXT);
        close_the_gone_pane(&mut gone);
        assert!(!gone.live_is_compared());
        gone.live_saves();
        assert_eq!(gone.documents.writes().len(), 1);
    }

    fn refused_once(cx: &mut TestAppContext) -> Gone<'_> {
        let mut gone = gone(cx, None);
        gone.documents.refusing(PATH, 503);
        gone.thread_returns();
        gone.disk_answers();
        gone.documents.holding(PATH, "newer\n");
        gone
    }

    #[gpui::test]
    fn a_failed_read_is_not_asked_again_by_other_changes(cx: &mut TestAppContext) {
        let mut gone = refused_once(cx);
        let asked = gone.documents.reads().len();
        gone.thread_returns();
        assert_eq!(gone.documents.reads().len(), asked);
    }

    #[gpui::test]
    fn a_failed_read_is_asked_again_by_the_next_save(cx: &mut TestAppContext) {
        let mut gone = refused_once(cx);
        gone.save();
        gone.disk_answers();
        assert_eq!(gone.documents.writes(), []);
        assert!(gone.conflicted());
    }

    #[gpui::test]
    fn a_failed_read_is_asked_again_when_its_file_changes(cx: &mut TestAppContext) {
        let mut gone = refused_once(cx);
        let panes = Rc::clone(&gone.panes);
        gone.window
            .update(|_, cx| panes.disk_changed(("c1", Some(PATH)), cx));
        gone.disk_answers();
        assert!(gone.conflicted());
    }

    #[gpui::test]
    fn a_deleted_file_of_an_undrawn_pane_is_told_before_a_save_makes_it(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let (mut gone, told) = undrawn_and_deleted(cx);
        assert!(!told, "nobody could be told yet");
        gone.save();
        assert_eq!(gone.documents.writes(), [], "not without a word");
        gone.disk_answers();
        gone.save();
        assert_eq!(gone.documents.writes().len(), 1);
    }

    fn undrawn_and_deleted(cx: &mut TestAppContext) -> (Gone<'_>, bool) {
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.depart("c1");
        documents.refusing(PATH, 404);
        let (panes, heard) = panes_over(&documents);
        panes.write_draft(kept_draft(None)).unwrap();
        panes.follow(&layout_in("c1", json!({"path": PATH})), None);
        panes.show_kept_draft(&pane(PANE));
        documents.bring_back("c1");
        cx.update(|cx| panes.data_changed(cx));
        let answer: Vec<ShellRequest> = std::iter::from_fn(|| heard.try_recv().ok()).collect();
        let told = cx.update(|cx| {
            answer
                .into_iter()
                .any(|request| missing(&panes, request, cx))
        });
        let (_, window) = shown_in(&panes, cx);
        let gone = Gone {
            documents,
            panes,
            heard,
            window,
        };
        (gone, told)
    }

    fn missing(
        panes: &EditorPanes,
        heard: ShellRequest,
        cx: &mut App,
    ) -> bool {
        let ShellRequest::Document(DocumentRequest::DiskMissing {
            pane,
            failure,
            since,
        }) = heard
        else {
            return false;
        };
        panes.disk_missing((&pane, failure, since), cx)
    }

    #[gpui::test]
    fn what_was_owed_to_a_file_is_forgotten_with_its_last_pane(cx: &mut TestAppContext) {
        let gone = gone(cx, None);
        assert_eq!(gone.panes.compares.borrow().len(), 1);
        gone.panes.follow(&layout::Layout::default(), None);
        assert_eq!(gone.panes.compares.borrow().len(), 0);
    }
}
