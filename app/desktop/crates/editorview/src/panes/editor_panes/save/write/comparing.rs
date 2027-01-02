use gpui::App;
use protocol::PaneId;

use crate::panes::editor_panes::EditorPanes;
use crate::panes::editor_panes::load::follow::compare::Compare;

impl EditorPanes {
    pub fn is_comparing(
        &self,
        pane: &PaneId,
    ) -> bool {
        let uri = self.uri_shown(pane);
        uri.is_some_and(|uri| self.compares.borrow().contains_key(&uri))
    }

    pub fn compare(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        if let Some(uri) = self.uri_shown(pane).filter(|_| self.is_comparing(pane)) {
            self.ask(&uri, Compare::Again, cx);
        }
    }

    pub fn compared(
        &self,
        pane: &PaneId,
    ) {
        if let Some(uri) = self.uri_shown(pane) {
            self.compares.borrow_mut().remove(&uri);
        }
    }

    pub fn waits_for_compare(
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
            .is_some_and(|followed| (self.chats.workspaces)(&followed.target.chat).is_some());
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

    use gpui::TestAppContext;
    use serde_json::json;

    use super::*;
    use crate::panes::editor_panes::tests::{PANE, layout_in, panes_over};
    use crate::panes::fake::fake_documents::FakeDocuments;

    const PATH: &str = "src/pricing.ts";

    #[gpui::test]
    fn a_kept_draft_is_compared_when_it_is_asked_for(cx: &mut TestAppContext) {
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, "newer");
        let (panes, _heard) = panes_over(&documents);
        let pane = PaneId::new(PANE).unwrap();
        let draft = editor::Draft {
            uri: editor::workspace_uri("c1", PATH),
            text: "typed".to_owned(),
            saved_text: "old".to_owned(),
            detached: false,
            version: None,
            sent: editor::SentTexts::default(),
        };
        panes.write_draft(draft).unwrap();
        documents.depart("c1");
        documents.unloading("c1");
        panes.follow(&layout_in("c1", json!({"path": PATH})), None);
        assert!(panes.is_unread(&pane) && !panes.is_comparing(&pane));
        panes.show_kept_draft(&pane);
        assert!(!panes.is_unread(&pane) && panes.is_comparing(&pane));
        documents.bring_back("c1");
        documents.loading("c1");
        cx.update(|cx| panes.compare(&pane, cx));
        assert_eq!(documents.reads(), [PATH]);
        panes.compared(&pane);
        assert!(!panes.is_comparing(&pane));
    }
}
