use std::collections::BTreeSet;

use editor::Draft;
use gpui::App;
use layout::PaneInstance;
use protocol::PaneId;

use crate::panes::editor_panes::editor_target::EditorTarget;
use crate::panes::editor_panes::load::follow::followed::Followed;
use crate::panes::editor_panes::{EditorPanes, PanePhase};

impl EditorPanes {
    pub fn keep_drafts(
        &self,
        panes: &[PaneId],
        cx: &App,
    ) {
        for pane in panes {
            self.keep_draft(pane, cx);
        }
    }

    pub fn rescue(
        &self,
        panes: &[PaneId],
        cx: &App,
    ) -> BTreeSet<PaneId> {
        let written = panes.iter().filter(|pane| self.rescued(pane, cx));
        written.cloned().collect()
    }

    fn rescued(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> bool {
        let Some(draft) = self.detached_draft(pane, cx) else {
            return false;
        };
        let written = self.write_draft(draft);
        if let Err(error) = &written {
            tracing::warn!(%error, %pane, "an unsaved draft was not written; its pane stays");
        }
        written.is_ok()
    }

    fn detached_draft(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> Option<Draft> {
        let panes = self.panes.borrow();
        let followed = panes.get(pane).filter(|followed| self.reopens(followed))?;
        let draft = match &followed.phase {
            PanePhase::Read(landed) => landed.draft.clone(),
            _ => self.draft_of(followed, cx),
        };
        draft.map(|draft| Draft {
            detached: true,
            ..draft
        })
    }

    fn reopens(
        &self,
        followed: &Followed,
    ) -> bool {
        let workspace = self.key_at(followed).and_then(|key| key.workspace);
        workspace.is_none_or(|workspace| (self.chats.listed)(&workspace))
    }

    pub fn let_go(
        &self,
        panes: &[PaneId],
    ) {
        let mut followed = self.panes.borrow_mut();
        followed.retain(|pane, _| !panes.contains(pane));
    }

    pub fn spare_drafts(
        &self,
        dropped: &[PaneInstance],
    ) {
        if dropped.iter().any(|pane| EditorTarget::of(pane).is_some()) {
            self.spare_every_draft();
        }
    }

    pub fn spare_every_draft(&self) {
        if let Err(error) = self.drafts.borrow_mut().detach_all() {
            tracing::warn!(%error, "the drafts of dropped editors were not marked to be kept");
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Focusable as _, TestAppContext, VisualTestContext};
    use protocol::DocumentPath;
    use serde_json::json;

    use super::*;
    use crate::panes::editor_panes::tests::{
        Opened, PANE, PATH, TEXT, kept, landed, layout_in, layout_with, opened, panes_over,
        shown_in, shown_text, typed_and_kept,
    };
    use crate::panes::fake::fake_documents::FakeDocuments;
    use crate::panes::fake::memory_draft_file::memory_drafts;
    use crate::panes::saved_file::SavedFile;

    fn dropped(kind: &str) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new("lone").unwrap(),
            type_id: protocol::PaneTypeId::new(kind).unwrap(),
            params: protocol::Params::default().with("threadId", "c1").unwrap(),
            state: protocol::PaneState::new(json!({"path": PATH})).unwrap(),
        }
    }

    fn started_without_tabs(
        documents: &Rc<FakeDocuments>,
        lost: &[PaneInstance],
    ) {
        let (panes, _heard) = panes_over(documents);
        panes.spare_drafts(lost);
        panes.follow(&layout::Layout::default(), None);
    }

    #[gpui::test]
    fn a_draft_whose_editor_was_dropped_on_load_waits_for_its_file_to_reopen(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        started_without_tabs(&documents, &[dropped("core.editor")]);
        assert!(kept(&documents), "the start that dropped its editor");
        started_without_tabs(&documents, &[]);
        assert!(kept(&documents), "and a later one");
        let Opened { view, window, .. } = opened(&documents, cx);
        assert_eq!(
            window.read(|cx| shown_text(view.read(cx), cx)),
            format!("x{TEXT}")
        );
    }

    #[gpui::test]
    fn dropping_no_editor_on_load_spares_no_draft(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        started_without_tabs(&documents, &[dropped("core.terminal")]);
        assert!(!kept(&documents), "no tab holds it");
    }

    #[gpui::test]
    fn every_draft_of_a_layout_that_was_not_read_waits_for_its_file_to_reopen(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        let (panes, _heard) = panes_over(&documents);
        panes.spare_every_draft();
        panes.follow(&layout::Layout::default(), None);
        assert!(kept(&documents), "the start that could not read the layout");
        started_without_tabs(&documents, &[]);
        assert!(kept(&documents), "and a later one");
    }

    #[derive(Clone, Copy, Debug)]
    enum Departing {
        KeptAsTyped,
        TypedSinceTheLastKeep,
        RestoredAndNotYetDrawn,
        SavedAsThisSession,
        Untitled,
        DraftsRefused,
        WorkspaceRemoved,
        Discarded,
    }

    type Kept = Option<(&'static str, &'static str)>;

    const DEPARTING_CASES: [(Departing, Kept); 8] = [
        (Departing::KeptAsTyped, Some(("x", TEXT))),
        (Departing::TypedSinceTheLastKeep, Some(("xy", TEXT))),
        (Departing::RestoredAndNotYetDrawn, Some(("x", TEXT))),
        (Departing::SavedAsThisSession, Some(("hi", "!"))),
        (Departing::Untitled, None),
        (Departing::DraftsRefused, None),
        (Departing::WorkspaceRemoved, None),
        (Departing::Discarded, None),
    ];

    fn departing(
        documents: &Rc<FakeDocuments>,
        way: Departing,
        cx: &mut TestAppContext,
    ) -> (Rc<EditorPanes>, PaneId) {
        let pane = PaneId::new(PANE).unwrap();
        match way {
            Departing::SavedAsThisSession => return saved_as_then_typed(documents, cx),
            Departing::Untitled => return (typed_untitled(documents, cx).0, pane),
            Departing::DraftsRefused => {
                let Opened { panes, window, .. } = opened(documents, cx);
                window.simulate_input("x");
                documents.drafts().refuse_writes();
                return (panes, pane);
            },
            Departing::WorkspaceRemoved => {
                let Opened { panes, window, .. } = opened(documents, cx);
                window.simulate_input("x");
                documents.remove_workspace("w1");
                return (panes, pane);
            },
            _ => {},
        }
        if matches!(way, Departing::RestoredAndNotYetDrawn) {
            drop(typed_and_kept(documents, cx));
            let (panes, heard) = panes_over(documents);
            panes.follow(&layout_in("c1", json!({"path": PATH})), None);
            landed(&panes, &heard);
            return (panes, pane);
        }
        let Opened { panes, window, .. } = opened(documents, cx);
        window.simulate_input("x");
        window.update(|_, cx| panes.keep_draft(&PaneId::new(PANE).unwrap(), cx));
        if matches!(way, Departing::TypedSinceTheLastKeep) {
            window.simulate_input("y");
        }
        (panes, pane)
    }

    fn typed_untitled<'cx>(
        documents: &Rc<FakeDocuments>,
        cx: &'cx mut TestAppContext,
    ) -> (Rc<EditorPanes>, &'cx mut VisualTestContext) {
        let (panes, _heard) = panes_over(documents);
        panes.follow(&layout_with(json!({"untitled": true})), None);
        let (view, window) = shown_in(&panes, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input("hi");
        (panes, window)
    }

    fn saved_as_then_typed(
        documents: &Rc<FakeDocuments>,
        cx: &mut TestAppContext,
    ) -> (Rc<EditorPanes>, PaneId) {
        let (panes, window) = typed_untitled(documents, cx);
        let (pane, file_pane) = (PaneId::new(PANE).unwrap(), PaneId::new("f2").unwrap());
        let saved = SavedFile {
            path: DocumentPath::new(PATH).unwrap(),
            text: "hi".to_owned(),
            version: None,
        };
        window.simulate_input("!");
        window.update(|_, cx| panes.rebind((&pane, file_pane.clone()), &saved, cx));
        (panes, file_pane)
    }

    fn closed_as_the_shell_does(
        panes: &EditorPanes,
        (way, pane): (Departing, &PaneId),
        cx: &mut TestAppContext,
    ) -> bool {
        if matches!(way, Departing::Discarded) {
            panes.follow(&layout::Layout::default(), None);
            return false;
        }
        let leaving = std::slice::from_ref(pane);
        let rescued = cx.update(|cx| panes.rescue(leaving, cx));
        if !rescued.contains(pane) {
            return false;
        }
        panes.let_go(leaving);
        panes.follow(&layout::Layout::default(), None);
        true
    }

    #[gpui::test]
    fn a_departed_chat_leaves_only_the_unsaved_text_it_was_told_to_keep(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let uri = editor::workspace_uri("w1", PATH);
        for (way, typed) in DEPARTING_CASES {
            let documents = Rc::new(FakeDocuments::default());
            documents.loading("c1");
            documents.holding(PATH, TEXT);
            let (panes, pane) = departing(&documents, way, cx);
            documents.depart("c1");
            let closed = closed_as_the_shell_does(&panes, (way, &pane), cx);
            assert_eq!(closed, typed.is_some(), "{way:?}");
            let stored = memory_drafts(&documents.drafts()).get(&uri).cloned();
            let seen = stored.map(|draft| (draft.text, draft.detached));
            let expected = typed.map(|(typed, rest)| (format!("{typed}{rest}"), true));
            assert_eq!(seen, expected, "{way:?}");
        }
    }
}
