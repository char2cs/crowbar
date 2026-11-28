use editor::Draft;
use gpui::App;
use layout::PaneInstance;
use protocol::PaneId;

use crate::panes::editor::editor_panes::{EditorPanes, EditorTarget, PanePhase};

impl EditorPanes {
    pub(crate) fn unsaved_drafts(
        &self,
        panes: &[PaneId],
        cx: &App,
    ) -> Vec<Draft> {
        let followed = self.panes.borrow();
        let leaving = panes.iter().filter_map(|pane| followed.get(pane));
        let unsaved = leaving.filter_map(|followed| match &followed.phase {
            PanePhase::Read(landed) => landed.draft.clone(),
            _ => self.draft_of(followed, cx),
        });
        unsaved
            .map(|draft| Draft {
                detached: true,
                ..draft
            })
            .collect()
    }

    pub(crate) fn keep_detached(
        &self,
        unsaved: Vec<Draft>,
    ) {
        for draft in unsaved {
            self.write_draft(draft);
        }
    }

    pub(crate) fn spare_drafts(
        &self,
        dropped: &[PaneInstance],
    ) {
        if !dropped.iter().any(|pane| EditorTarget::of(pane).is_some()) {
            return;
        }
        if let Err(error) = self.drafts.borrow_mut().detach_all() {
            tracing::warn!(%error, "the drafts of dropped editors were not marked to be kept");
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use serde_json::json;

    use super::*;
    use crate::panes::editor::editor_panes::tests::{
        Opened, PANE, PATH, TEXT, kept, landed, layout_in, opened, panes_over, typed_and_kept,
    };
    use crate::test_support::{FakeDocuments, memory_drafts};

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
        panes.follow(&layout::Layout::default(), "");
    }

    #[gpui::test]
    fn a_draft_whose_editor_was_dropped_on_load_waits_for_its_file_to_reopen(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        started_without_tabs(&documents, &[dropped("core.editor")]);
        assert!(kept(&documents), "the start that dropped its editor");
        started_without_tabs(&documents, &[]);
        assert!(kept(&documents), "and a later one");
        let Opened { view, window, .. } = opened(&documents, cx);
        assert_eq!(window.read(|cx| view.read(cx).text(cx)), format!("x{TEXT}"));
    }

    #[gpui::test]
    fn dropping_no_editor_on_load_spares_no_draft(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        started_without_tabs(&documents, &[dropped("core.terminal")]);
        assert!(!kept(&documents), "no tab holds it");
    }

    #[derive(Clone, Copy, Debug)]
    enum Departing {
        KeptAsTyped,
        TypedSinceTheLastKeep,
        RestoredAndNotYetDrawn,
        Discarded,
    }

    const DEPARTING_CASES: [(Departing, Option<&str>); 4] = [
        (Departing::KeptAsTyped, Some("x")),
        (Departing::TypedSinceTheLastKeep, Some("xy")),
        (Departing::RestoredAndNotYetDrawn, Some("x")),
        (Departing::Discarded, None),
    ];

    fn departing(
        documents: &Rc<FakeDocuments>,
        way: Departing,
        cx: &mut TestAppContext,
    ) -> Rc<EditorPanes> {
        if matches!(way, Departing::RestoredAndNotYetDrawn) {
            drop(typed_and_kept(documents, cx));
            let (panes, heard) = panes_over(documents);
            panes.follow(&layout_in("c1", json!({"path": PATH})), "");
            landed(&panes, &heard);
            return panes;
        }
        let Opened { panes, window, .. } = opened(documents, cx);
        window.simulate_input("x");
        window.update(|_, cx| panes.keep_draft(&PaneId::new(PANE).unwrap(), cx));
        if matches!(way, Departing::TypedSinceTheLastKeep) {
            window.simulate_input("y");
        }
        panes
    }

    #[gpui::test]
    fn a_departed_chat_leaves_only_the_unsaved_text_it_was_told_to_keep(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let uri = editor::workspace_uri("w1", PATH);
        for (way, typed) in DEPARTING_CASES {
            let documents = Rc::new(FakeDocuments::default());
            documents.loading("c1");
            documents.holding(PATH, TEXT);
            let panes = departing(&documents, way, cx);
            documents.depart("c1");
            let leaving = [PaneId::new(PANE).unwrap()];
            let rescued = match way {
                Departing::Discarded => Vec::new(),
                _ => cx.update(|cx| panes.unsaved_drafts(&leaving, cx)),
            };
            panes.follow(&layout::Layout::default(), "");
            panes.keep_detached(rescued);
            let stored = memory_drafts(&documents.drafts()).get(&uri).cloned();
            let seen = stored.map(|draft| (draft.text, draft.detached));
            let expected = typed.map(|typed| (format!("{typed}{TEXT}"), true));
            assert_eq!(seen, expected, "{way:?}");
        }
    }
}
