use gpui::{Entity, WeakEntity};
use protocol::PaneId;

use crate::Document;

pub(crate) struct PendingWrites {
    shown: Option<WeakEntity<Document>>,
    sent: String,
    waiting: Vec<PaneId>,
}

impl PendingWrites {
    pub(super) fn new(
        shown: Option<&Entity<Document>>,
        text: &str,
    ) -> Self {
        Self {
            shown: shown.map(Entity::downgrade),
            sent: text.to_owned(),
            waiting: Vec::new(),
        }
    }

    pub(super) fn is_of(
        &self,
        document: &Entity<Document>,
    ) -> bool {
        let shown = self.shown.as_ref();
        shown.is_some_and(|shown| shown.entity_id() == document.entity_id())
    }

    pub(super) fn document(&self) -> Option<Entity<Document>> {
        self.shown.as_ref()?.upgrade()
    }

    pub(super) fn holds(
        &self,
        disk: &str,
    ) -> bool {
        self.sent == disk
    }

    pub(super) fn wait(
        &mut self,
        pane: &PaneId,
    ) {
        if !self.waits(pane) {
            self.waiting.push(pane.clone());
        }
    }

    pub(super) fn wait_all(
        &mut self,
        panes: &[PaneId],
    ) {
        for pane in panes {
            self.wait(pane);
        }
    }

    pub(super) fn waits(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.waiting.contains(pane)
    }

    pub(super) fn into_waiting(self) -> Vec<PaneId> {
        self.waiting
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use serde_json::json;

    use super::*;
    use crate::DiskTake;
    use crate::panes::documents::document_request::DocumentRequest;
    use crate::panes::editor_panes::tests::{
        Opened, PANE, PATH, TEXT, landed, layout_with, opened, panes_over,
    };
    use crate::panes::fake::fake_documents::FakeDocuments;

    type Lose = fn(&FakeDocuments);

    fn answered(
        shown: &mut Opened<'_>,
        request: DocumentRequest,
    ) -> Option<DiskTake> {
        let panes = &shown.panes;
        shown.window.update(|_, cx| match request {
            DocumentRequest::DiskRead { pane, text, since } => {
                Some(panes.take_disk((&pane, (&text, since)), cx))
            },
            DocumentRequest::Saved { pane, text } => {
                panes.saved(&pane, &text, cx);
                panes.write_ended(&pane, cx);
                None
            },
            DocumentRequest::SaveFailed { pane, .. } => {
                panes.write_ended(&pane, cx);
                None
            },
            DocumentRequest::SaveConflicted { pane } => {
                panes.write_conflicted(&pane, cx);
                None
            },
            _ => None,
        })
    }

    struct Editing<'cx> {
        documents: Rc<FakeDocuments>,
        shown: Opened<'cx>,
        told: Vec<DiskTake>,
    }

    impl Editing<'_> {
        fn of(cx: &mut TestAppContext) -> Editing<'_> {
            cx.update(|cx| ui::init(cx).unwrap());
            cx.update(crate::init);
            let documents = Rc::new(FakeDocuments::default());
            documents.loading("c1");
            documents.holding(PATH, TEXT);
            let shown = opened(&documents, cx);
            Editing {
                documents,
                shown,
                told: Vec::new(),
            }
        }

        fn pane() -> PaneId {
            PaneId::new(PANE).unwrap()
        }

        fn hear(&mut self) {
            let heard = self.shown.heard.clone();
            let requests = std::iter::from_fn(|| heard.try_recv().ok());
            let took = requests.filter_map(|request| answered(&mut self.shown, request));
            self.told.extend(took);
        }

        fn save(&mut self) {
            let panes = &self.shown.panes;
            let pane = Self::pane();
            self.shown
                .window
                .update(|window, cx| panes.save(&pane, window, cx));
            self.hear();
        }

        fn lose_the_answer(
            &mut self,
            lose: Lose,
        ) {
            self.documents.hold_writes();
            self.save();
            lose(&self.documents);
            self.documents.answer_writes();
        }

        fn watcher_tells(&mut self) {
            let panes = &self.shown.panes;
            let heard = ("c1", Some(PATH));
            self.shown
                .window
                .update(|_, cx| panes.disk_changed(heard, cx));
            self.hear();
        }

        fn is_dirty(&mut self) -> bool {
            let panes = &self.shown.panes;
            self.shown
                .window
                .update(|_, cx| panes.is_dirty(&Self::pane(), cx))
        }

        fn on_disk(&self) -> String {
            self.documents.text_of(PATH)
        }

        fn is_told_of_a_change(&self) -> bool {
            self.told.contains(&DiskTake::Conflicted)
        }
    }

    #[test]
    fn each_pane_waits_once_for_the_text_on_its_way() {
        let pane = PaneId::new("f2").unwrap();
        let mut write = PendingWrites::new(None, "a");
        write.wait(&pane);
        write.wait(&pane);
        assert!(write.holds("a") && write.waits(&pane) && write.document().is_none());
        assert_eq!(write.into_waiting(), [pane]);
    }

    #[gpui::test]
    fn an_untouched_file_is_clean_once_the_watcher_tells_of_its_own_write(cx: &mut TestAppContext) {
        let cases: [(Lose, bool); 2] = [
            (FakeDocuments::lose_answer, false),
            (FakeDocuments::lose_write, true),
        ];
        for (lose, dirty) in cases {
            let mut editing = Editing::of(cx);
            editing.shown.window.simulate_input("x");
            editing.lose_the_answer(lose);
            editing.watcher_tells();
            assert_eq!(editing.is_dirty(), dirty);
            assert!(!editing.is_told_of_a_change());
        }
    }

    #[gpui::test]
    fn saving_again_after_a_lost_answer_meets_its_own_write_as_its_own(cx: &mut TestAppContext) {
        for more in ["", "y"] {
            let mut editing = Editing::of(cx);
            editing.shown.window.simulate_input("x");
            editing.lose_the_answer(FakeDocuments::lose_answer);
            editing.shown.window.simulate_input(more);
            editing.save();
            let wanted = format!("x{more}{TEXT}");
            assert_eq!(editing.on_disk(), wanted, "typed {more:?}");
            assert!(!editing.is_dirty(), "typed {more:?}");
            assert!(!editing.is_told_of_a_change(), "typed {more:?}");
        }
    }

    #[gpui::test]
    fn the_watchers_news_of_an_own_write_is_no_change_by_others(cx: &mut TestAppContext) {
        let mut editing = Editing::of(cx);
        editing.shown.window.simulate_input("x");
        editing.lose_the_answer(FakeDocuments::lose_answer);
        editing.shown.window.simulate_input("y");
        editing.watcher_tells();
        assert!(!editing.is_told_of_a_change());
        assert!(editing.is_dirty(), "the later typing is still to save");
        editing.shown.window.simulate_keystrokes("backspace");
        assert!(!editing.is_dirty(), "back at what was written");
    }

    #[gpui::test]
    fn typing_taken_back_after_an_own_write_is_not_replaced_by_it(cx: &mut TestAppContext) {
        let mut editing = Editing::of(cx);
        editing.shown.window.simulate_input("x");
        editing.lose_the_answer(FakeDocuments::lose_answer);
        editing.shown.window.simulate_keystrokes("backspace");
        editing.hear();
        editing.watcher_tells();
        assert!(editing.is_dirty(), "the shown text is not on the disk");
        editing.save();
        assert_eq!(editing.on_disk(), TEXT);
    }

    #[gpui::test]
    fn a_change_by_others_after_a_lost_answer_is_still_a_conflict(cx: &mut TestAppContext) {
        let mut editing = Editing::of(cx);
        editing.shown.window.simulate_input("x");
        editing.lose_the_answer(FakeDocuments::lose_answer);
        editing.documents.holding(PATH, "theirs\n");
        editing.shown.window.simulate_input("y");
        editing.save();
        assert!(editing.is_told_of_a_change());
        assert_eq!(editing.on_disk(), "theirs\n", "not written over untold");
        assert!(editing.is_dirty(), "the typing is kept");
    }

    #[gpui::test]
    fn a_draft_knows_the_write_it_never_heard_of_when_it_is_opened_again(cx: &mut TestAppContext) {
        let mut editing = Editing::of(cx);
        editing.shown.window.simulate_input("x");
        editing.lose_the_answer(FakeDocuments::lose_answer);
        editing.shown.window.simulate_input("y");
        let panes = &editing.shown.panes;
        editing
            .shown
            .window
            .update(|_, cx| panes.keep_draft(&Editing::pane(), cx));
        let (again, heard) = panes_over(&editing.documents);
        again.follow(&layout_with(json!({"path": PATH})), None);
        landed(&again, &heard);
        editing.shown.panes = again;
        editing.shown.heard = heard;
        editing.save();
        assert!(!editing.is_told_of_a_change());
        assert_eq!(editing.on_disk(), format!("xy{TEXT}"));
    }
}
