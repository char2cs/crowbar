use editorview::SaveMark;
use gpui::App;
use protocol::{DocumentPath, PaneId};

use crate::panes::surface::editor::document::editor_panes::load::follow::compare::Compare;
use crate::panes::surface::editor::document::editor_panes::load::follow::document_key::DocumentKey;
use crate::panes::surface::editor::document::editor_panes::load::follow::followed::Followed;
use crate::panes::surface::editor::document::editor_panes::load::land::landed::Landed;
use crate::panes::surface::editor::document::editor_panes::load::land::pane_phase::PanePhase;
use crate::panes::surface::editor::document::editor_panes::save::draft::keying::host_key;
use crate::panes::surface::editor::document::editor_panes::view::show::pane_view::PaneView;
use crate::panes::surface::editor::document::editor_panes::{EditorPanes, EditorTarget};
use crate::shell::inbox::request::shell_request::ShellRequest;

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
        followed.key = Some(key);
        followed.phase = PanePhase::Read(landed);
        followed.compare = Compare::Due;
    }

    pub(crate) fn read_returned(
        &self,
        cx: &App,
    ) {
        let due: Vec<Due> = self
            .panes
            .borrow_mut()
            .iter_mut()
            .filter(|(_, followed)| followed.compare == Compare::Due)
            .filter_map(|(pane, followed)| self.ask(pane, followed, cx))
            .collect();
        for read in due {
            self.read_again(read);
        }
    }

    fn ask(
        &self,
        pane: &PaneId,
        followed: &mut Followed,
        cx: &App,
    ) -> Option<Due> {
        let chat = followed.target.chat.clone();
        (self.chats.workspaces)(&chat)?;
        let file = followed.target.file.clone()?;
        let document = followed.document(cx);
        let since = document.map(|document| document.read(cx).save_mark());
        followed.compare = Compare::Asked;
        Some((pane.clone(), chat, file, since.unwrap_or_default()))
    }

    pub(crate) fn waits_for_compare(
        &self,
        pane: &PaneId,
    ) -> bool {
        let panes = self.panes.borrow();
        let Some(followed) = panes.get(pane) else {
            return false;
        };
        if (self.chats.workspaces)(&followed.target.chat).is_none() {
            return false;
        }
        let uri = self.document_uri(&followed.target);
        panes
            .values()
            .any(|other| other.compare != Compare::Done && self.document_uri(&other.target) == uri)
    }
}

pub(crate) fn not_compared() -> ShellRequest {
    let title = "File not saved".to_owned();
    let reason = "The file on disk has not been compared yet. Your changes are kept.".to_owned();
    ShellRequest::Outcome(store::Outcome::Refused { title, reason })
}

pub(crate) fn orphan_key(target: &EditorTarget) -> Option<DocumentKey> {
    let file = target.file.as_ref().filter(|_| target.preview.is_none())?;
    if file.is_host() {
        return Some(host_key(file.as_str()));
    }
    Some(DocumentKey {
        uri: editor::workspace_uri(&target.chat, file.as_str()),
        workspace: Some(target.chat.clone()),
    })
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{App, TestAppContext, VisualTestContext};
    use serde_json::json;

    use super::*;
    use crate::panes::surface::editor::document::document_request::DocumentRequest;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        PANE, PATH, TEXT, layout_in, panes_over, shown_in,
    };
    use crate::system::test_support::FakeDocuments;

    const SECOND: &str = "f2";

    struct Gone<'cx> {
        documents: Rc<FakeDocuments>,
        panes: Rc<EditorPanes>,
        heard: async_channel::Receiver<ShellRequest>,
        window: &'cx mut VisualTestContext,
    }

    fn pane(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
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
        let draft = editor::Draft {
            uri: editor::workspace_uri("c1", PATH),
            text: "typed".to_owned(),
            saved_text: TEXT.to_owned(),
            detached: false,
            version,
        };
        panes.write_draft(draft).unwrap();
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
        let document = panes.document_of(&pane(PANE), cx).unwrap();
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
    fn a_file_deleted_meanwhile_is_not_made_again(cx: &mut TestAppContext) {
        let mut gone = gone(cx, None);
        gone.documents.refusing(PATH, 404);
        gone.thread_returns();
        gone.disk_answers();
        gone.save();
        assert_eq!(gone.documents.writes(), []);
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
}
