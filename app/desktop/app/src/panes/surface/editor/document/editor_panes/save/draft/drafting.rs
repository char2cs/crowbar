use std::collections::BTreeSet;

use editor::Draft;
use gpui::App;
use protocol::PaneId;

use crate::panes::surface::editor::document::editor_panes::load::follow::document_key::DocumentKey;
use crate::panes::surface::editor::document::editor_panes::load::follow::followed::Followed;
use crate::panes::surface::editor::document::editor_panes::load::land::landed::Landed;
use crate::panes::surface::editor::document::editor_panes::load::land::pane_phase::PanePhase;
use crate::panes::surface::editor::document::editor_panes::{
    EditorPanes, EditorTarget, PaneView, Sweep,
};

impl EditorPanes {
    pub(crate) fn keep_draft(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        let draft = self
            .panes
            .borrow()
            .get(pane)
            .and_then(|followed| self.draft_of(followed, cx));
        let Some(draft) = draft else {
            return;
        };
        if let Err(error) = self.write_draft(draft) {
            tracing::warn!(%error, %pane, "an unsaved draft was not written");
        }
    }

    pub(crate) fn adopt_drafts(
        &self,
        gone: &[String],
    ) -> Vec<PaneId> {
        let mut panes = self.panes.borrow_mut();
        let waiting = panes.iter_mut().filter(|(_, followed)| {
            matches!(followed.phase, PanePhase::Waiting) && gone.contains(&followed.target.chat)
        });
        waiting
            .filter_map(|(pane, followed)| self.adopt_draft(followed).then(|| pane.clone()))
            .collect()
    }

    fn adopt_draft(
        &self,
        followed: &mut Followed,
    ) -> bool {
        let Some(key) = orphan_key(&followed.target) else {
            return false;
        };
        let Some(draft) = self.drafts.borrow().get(&key.uri).cloned() else {
            return false;
        };
        self.source_shown.show(key.uri.clone(), PaneView::Source);
        followed.key = Some(key);
        followed.phase = PanePhase::Read(Landed {
            draft: Some(draft),
            ..Landed::default()
        });
        true
    }

    pub(crate) fn keep_drafts(
        &self,
        panes: &[PaneId],
        cx: &App,
    ) {
        for pane in panes {
            self.keep_draft(pane, cx);
        }
    }

    pub(crate) fn write_draft(
        &self,
        draft: Draft,
    ) -> std::io::Result<()> {
        self.drafts.borrow_mut().keep(draft)
    }

    pub(super) fn draft_of(
        &self,
        followed: &Followed,
        cx: &App,
    ) -> Option<Draft> {
        let document = followed.document(cx)?;
        let document = document.read(cx);
        let uri = self.uri_at(followed)?;
        let text = document.text(cx);
        let saved_text = document.saved_text();
        let version = document.base_version().map(str::to_owned);
        (text != saved_text).then_some(Draft {
            uri,
            text,
            saved_text,
            detached: false,
            version,
        })
    }

    pub(crate) fn discard_draft(
        &self,
        pane: &PaneId,
    ) {
        let panes = self.panes.borrow();
        let uri = panes.get(pane).and_then(|followed| self.uri_at(followed));
        self.forget_drafts(uri);
    }

    pub(super) fn forget_drafts(
        &self,
        uris: impl IntoIterator<Item = String>,
    ) {
        let mut drafts = self.drafts.borrow_mut();
        let uris = uris.into_iter();
        let failed = uris.filter_map(|uri| drafts.discard(&uri).err().map(|error| (uri, error)));
        for (uri, error) in failed.collect::<Vec<_>>() {
            tracing::warn!(%error, %uri, "a discarded draft stayed on disk");
        }
    }

    pub(crate) fn landed(
        &self,
        target: &EditorTarget,
        read: Result<store::DocumentText, editor::OpenFailure>,
    ) -> Result<Landed, editor::OpenFailure> {
        let shown = read.as_ref().err().and_then(|f| f.read_only_text());
        if let Some(shown) = shown {
            return Ok(self.landed_unwritable(target, shown));
        }
        let on_disk = read.as_ref().ok().map(|disk| disk.text.as_str());
        let draft = self.draft_over(target, on_disk);
        match (read, draft) {
            (Ok(disk), draft) => Ok(Landed {
                disk: Some(disk.text),
                version: disk.version,
                draft,
                sealed: false,
            }),
            (Err(failure), None) => Err(failure),
            (Err(_), draft) => Ok(Landed {
                disk: None,
                version: None,
                draft,
                sealed: false,
            }),
        }
    }

    fn landed_unwritable(
        &self,
        target: &EditorTarget,
        shown: &str,
    ) -> Landed {
        let draft = self.draft_over(target, Some(shown));
        Landed {
            disk: Some(shown.to_owned()),
            version: None,
            sealed: draft.is_none(),
            draft,
        }
    }

    pub(crate) fn forget_released(
        &self,
        gone: Vec<String>,
    ) {
        let held = self.held_uris();
        let released: Vec<String> = gone.into_iter().filter(|uri| !held.contains(uri)).collect();
        for uri in &released {
            self.source_shown.forget(uri);
        }
        self.forget_drafts(released);
    }

    fn held_uris(&self) -> BTreeSet<String> {
        self.panes
            .borrow()
            .values()
            .filter(|followed| followed.target.preview.is_none())
            .filter_map(|followed| self.uri_at(followed))
            .collect()
    }

    fn draft_over(
        &self,
        target: &EditorTarget,
        disk: Option<&str>,
    ) -> Option<Draft> {
        let uri = self.uri_of(target).filter(|_| target.preview.is_none())?;
        let draft = self.drafts.borrow().get(&uri).cloned();
        let draft = draft.filter(|draft| draft.unsaved(disk));
        if draft.is_none() {
            self.forget_drafts([uri]);
        }
        draft
    }

    pub(crate) fn sweep_drafts(&self) {
        if self.sweep.get() == Sweep::Done {
            return;
        }
        let held: Option<BTreeSet<String>> = self
            .panes
            .borrow()
            .values()
            .filter(|followed| followed.target.file.is_some() && followed.target.preview.is_none())
            .map(|followed| self.uri_of(&followed.target))
            .collect();
        let Some(held) = held else {
            return;
        };
        self.sweep.set(Sweep::Done);
        if let Err(error) = self.drafts.borrow_mut().keep_only(&held) {
            tracing::warn!(%error, "the drafts of tabs not restored stayed on disk");
        }
    }
}

fn orphan_key(target: &EditorTarget) -> Option<DocumentKey> {
    let file = target.file.as_ref().filter(|_| target.preview.is_none())?;
    if file.is_host() {
        return Some(DocumentKey {
            uri: editor::host_uri(file.as_str()),
            workspace: None,
        });
    }
    Some(DocumentKey {
        uri: editor::workspace_uri(&target.chat, file.as_str()),
        workspace: Some(target.chat.clone()),
    })
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;

    use serde_json::json;

    use super::*;
    use crate::panes::surface::editor::document::editor_panes::Landing;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        Opened, PANE, PATH, TEXT, kept, landed, layout_in, opened, panes_over, shown_in,
        two_panes_on, typed_and_kept,
    };
    use crate::system::test_support::FakeDocuments;

    type Ending<'a> = dyn Fn(&EditorPanes) + 'a;

    #[gpui::test]
    fn a_draft_goes_once_its_file_is_saved_or_its_tab_closes(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let pane = PaneId::new(PANE).unwrap();
        let saved = |panes: &EditorPanes| panes.discard_draft(&pane);
        let closed = |panes: &EditorPanes| panes.follow(&layout::Layout::default(), None);
        let ends: [(&str, &Ending<'_>); 2] = [("saved", &saved), ("closed", &closed)];
        for (end, close) in ends {
            let documents = Rc::new(FakeDocuments::default());
            documents.loading("c1");
            documents.holding(PATH, TEXT);
            let panes = typed_and_kept(&documents, cx);
            close(&panes);
            drop(panes);
            let Opened { view, window, .. } = opened(&documents, cx);
            assert_eq!(window.read(|cx| view.read(cx).text(cx)), TEXT, "{end}");
        }
    }

    #[gpui::test]
    fn a_draft_goes_at_startup_once_no_restored_tab_holds_it(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        let (panes, _heard) = panes_over(&documents);
        panes.follow(&layout_in("c2", json!({"path": PATH})), None);
        assert!(kept(&documents), "its tab's workspace is not known yet");
        documents.loading("c2");
        cx.update(|cx| panes.data_changed(cx));
        drop(panes);
        assert!(
            kept(&documents),
            "a tab of another chat on its workspace holds it"
        );
        let (panes, _heard) = panes_over(&documents);
        panes.follow(&layout::Layout::default(), None);
        assert!(!kept(&documents), "no tab holds it");
    }

    #[gpui::test]
    fn closing_one_of_two_panes_on_a_file_keeps_its_draft(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.loading("c2");
        documents.holding(PATH, TEXT);
        let panes = typed_and_kept(&documents, cx);
        assert!(kept(&documents), "typed");
        panes.follow(&two_panes_on(PATH), None);
        assert!(kept(&documents), "a second pane opens on it");
        panes.follow(&layout_in("c1", json!({"path": PATH})), None);
        assert!(kept(&documents), "the other pane still shows the file");
        panes.follow(&layout::Layout::default(), None);
        assert!(!kept(&documents), "no pane shows it");
    }

    #[gpui::test]
    fn a_draft_opens_when_its_file_cannot_be_read(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        documents.refusing(PATH, 404);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_in("c1", json!({"path": PATH})), None);
        assert_eq!(landed(&panes, &heard), Landing::Shown, "the draft opens");
        let (view, window) = shown_in(&panes, cx);
        assert_eq!(window.read(|cx| view.read(cx).text(cx)), format!("x{TEXT}"));
        assert!(window.read(|cx| view.read(cx).document().read(cx).is_dirty(cx)));
    }

    #[gpui::test]
    fn a_pane_whose_thread_is_gone_shows_its_stored_draft(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.depart("c1");
        let (panes, _heard) = panes_over(&documents);
        let draft = Draft {
            uri: editor::workspace_uri("c1", "notes.md"),
            text: "typed".to_owned(),
            saved_text: String::new(),
            detached: false,
            version: None,
        };
        panes.write_draft(draft).unwrap();
        panes.follow(&layout_in("c1", json!({"path": "notes.md"})), None);
        let pane = PaneId::new(PANE).unwrap();
        let gone = ["c1".to_owned()];
        assert_eq!(panes.adopt_drafts(&gone), std::slice::from_ref(&pane));
        assert!(panes.draws(&pane), "drawn from the draft, not by a page");
        assert!(panes.adopt_drafts(&gone).is_empty(), "once");
    }
}
