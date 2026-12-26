use editorview::Document;
use gpui::{Entity, WeakEntity};
use protocol::PaneId;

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
    use super::*;

    #[test]
    fn each_pane_waits_once_for_the_text_on_its_way() {
        let pane = PaneId::new("f2").unwrap();
        let mut write = PendingWrites::new(None, "a");
        write.wait(&pane);
        write.wait(&pane);
        assert!(write.holds("a") && write.waits(&pane) && write.document().is_none());
        assert_eq!(write.into_waiting(), [pane]);
    }
}
