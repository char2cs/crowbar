use editorview::Document;
use gpui::{App, Entity, WeakEntity};
use protocol::PaneId;

use crate::panes::surface::editor::document::editor_panes::EditorPanes;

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

impl EditorPanes {
    pub(super) fn waits_for_a_write(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> bool {
        let shown = self.document_of(pane, cx);
        let mut writes = self.writes.borrow_mut();
        let busy = writes.iter_mut().find(|(writer, write)| {
            *writer == pane || shown.as_ref().is_some_and(|shown| write.is_of(shown))
        });
        busy.map(|(_, write)| write.wait(pane)).is_some()
    }

    pub(super) fn waiting_on(
        &self,
        writer: &PaneId,
    ) -> Vec<PaneId> {
        let ended = self.writes.borrow_mut().remove(writer);
        let mut waiting = ended.map_or_default(PendingWrites::into_waiting);
        waiting.retain(|pane| self.contains(pane));
        waiting
    }

    pub(crate) fn is_writing(
        &self,
        pane: &PaneId,
    ) -> bool {
        let writes = self.writes.borrow();
        writes.contains_key(pane) || writes.values().any(|write| write.waits(pane))
    }

    pub(super) fn is_writing_text(
        &self,
        (pane, disk): (&PaneId, &str),
        cx: &App,
    ) -> bool {
        let Some(shown) = self.document_of(pane, cx) else {
            return false;
        };
        let writes = self.writes.borrow();
        writes
            .values()
            .any(|write| write.holds(disk) && write.is_of(&shown))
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
