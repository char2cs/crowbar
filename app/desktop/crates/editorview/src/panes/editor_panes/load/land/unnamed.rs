use protocol::PaneId;

use crate::panes::editor_panes::editor_target::EditorTarget;
use crate::panes::editor_panes::load::follow::document_key::DocumentKey;
use crate::panes::editor_panes::load::follow::followed::Followed;
use crate::panes::editor_panes::load::land::landed::Landed;
use crate::panes::editor_panes::load::land::pane_phase::PanePhase;
use crate::panes::editor_panes::{EditorPanes, Sweep};

impl EditorPanes {
    pub(crate) fn unnamed_key(
        &self,
        target: &EditorTarget,
    ) -> Option<DocumentKey> {
        let is_kept = self.sweep.get() == Sweep::Never;
        is_kept.then(|| DocumentKey {
            uri: format!("{}@{}", target.label, target.chat),
            workspace: None,
        })
    }

    pub(crate) fn restore_unnamed(
        &self,
        (pane, followed): (&PaneId, &mut Followed),
    ) {
        if followed.target.file.is_some() {
            return;
        }
        let key = self.unnamed_key(&followed.target);
        let draft = key.and_then(|key| self.drafts.borrow().get(&key.uri).cloned());
        let landed = Landed {
            draft,
            ..Landed::default()
        };
        landed.tell_dirty((pane, &self.requests));
        followed.phase = PanePhase::Read(landed);
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use serde_json::json;

    use super::*;
    use crate::panes::editor_panes::tests::{PANE, layout_with, panes_over};
    use crate::panes::fake::fake_documents::FakeDocuments;

    #[test]
    fn a_text_without_a_name_has_a_key_only_where_every_draft_is_kept() {
        let documents = Rc::new(FakeDocuments::default());
        let layout = layout_with(json!({"untitled": true, "name": "Untitled-1"}));
        let pane = PaneId::new(PANE).unwrap();
        let target = EditorTarget::of(layout.pane(&pane).unwrap()).unwrap();
        let (panes, _heard) = panes_over(&documents);
        assert_eq!(panes.uri_of(&target), None);
        panes.sweep.set(Sweep::Never);
        let uri = panes.uri_of(&target);
        assert_eq!(uri.as_deref(), Some("untitled:Untitled-1@c1"));
    }
}
