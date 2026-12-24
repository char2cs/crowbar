use gpui::Context;

use crate::document::Document;

impl Document {
    pub fn mark_saved_at(
        &mut self,
        (text, version): (&str, Option<&str>),
        cx: &mut Context<'_, Self>,
    ) {
        self.mark_saved(text, cx);
        self.note_version((text, version));
    }

    pub fn note_version(
        &mut self,
        (disk, version): (&str, Option<&str>),
    ) {
        if self.saved_text() == disk {
            self.version = version.map(str::to_owned);
        }
    }

    pub fn rebase(
        &mut self,
        version: Option<&str>,
    ) {
        self.version = version.map(str::to_owned);
        self.disk_conflict = false;
    }

    #[must_use]
    pub fn base_version(&self) -> Option<&str> {
        self.version.as_deref().filter(|_| !self.disk_conflict)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Entity, TestAppContext, VisualTestContext};

    use super::*;
    use crate::Access;
    use crate::view::editor_view::test_support::{document_of, listened, opened};

    fn base(
        document: &Entity<Document>,
        window: &mut VisualTestContext,
    ) -> Option<String> {
        document.read_with(window, |document, _| {
            document.base_version().map(str::to_owned)
        })
    }

    fn note(
        document: &Entity<Document>,
        (disk, version): (&str, &str),
        window: &mut VisualTestContext,
    ) {
        document.update(window, |document, _| {
            document.note_version((disk, Some(version)));
        });
    }

    fn disk_moves(
        document: &Entity<Document>,
        disk: &str,
        window: &mut VisualTestContext,
    ) {
        document.update(window, |document, cx| {
            let since = document.save_mark();
            document.take_disk_text((disk, since), cx);
        });
    }

    #[gpui::test]
    fn the_version_is_that_of_the_text_held_as_saved_and_none_under_a_conflict(
        cx: &mut TestAppContext
    ) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        note(&document, ("a", "v1"), window);
        note(&document, ("other", "v9"), window);
        assert_eq!(base(&document, window).as_deref(), Some("v1"));
        window.simulate_input("x");
        disk_moves(&document, "b", window);
        assert_eq!(base(&document, window), None, "told, so a save overwrites");
    }
}
