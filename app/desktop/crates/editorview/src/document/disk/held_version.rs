use gpui::Context;

use crate::document::Document;
use crate::{DiskTake, SaveMark};

impl Document {
    pub fn mark_saved_at(
        &mut self,
        (text, version): (&str, Option<&str>),
        cx: &mut Context<'_, Self>,
    ) {
        self.overtaken = None;
        self.mark_saved(text, cx);
        self.note_version((text, version));
    }

    pub fn take_disk_version(
        &mut self,
        (disk, version, since): (&str, Option<&str>, SaveMark),
        cx: &mut Context<'_, Self>,
    ) -> DiskTake {
        if since.same_save(self.save_mark) && self.takes_as_written((disk, version), cx) {
            return DiskTake::Kept;
        }
        let took = self.take_disk_text((disk, since), cx);
        let newer = self.note_version((disk, version));
        if newer {
            return DiskTake::Conflicted;
        }
        took
    }

    pub(crate) fn takes_as_written(
        &mut self,
        (disk, version): (&str, Option<&str>),
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let written = self.sent.holds(disk) || (self.is_dirty(cx) && self.text(cx) == disk);
        if written {
            self.mark_saved_at((disk, version), cx);
        }
        written
    }

    pub(crate) fn sends(
        &mut self,
        text: &str,
    ) {
        self.sent.add(text);
    }

    pub(crate) const fn sent(&self) -> &editor::SentTexts {
        &self.sent
    }

    pub fn note_version(
        &mut self,
        (disk, version): (&str, Option<&str>),
    ) -> bool {
        let held = self.overtaken.is_none() && self.saved_text() == disk;
        let newly_told = !held && self.disk_conflict && self.version.as_deref() != version;
        if held {
            self.disk_conflict = false;
        }
        if held || newly_told {
            self.version = version.map(str::to_owned);
        }
        newly_told
    }

    pub fn keep_version(
        &mut self,
        (kept, sent): (Option<&str>, editor::SentTexts),
    ) {
        self.sent = sent;
        self.version = kept.map(str::to_owned).or_else(|| self.version.take());
    }

    pub fn rebase(
        &mut self,
        version: Option<&str>,
    ) {
        self.version = version.map(str::to_owned);
        self.disk_conflict = false;
        self.overtaken = None;
    }

    #[must_use]
    pub const fn is_overtaken(&self) -> bool {
        self.overtaken.is_some()
    }

    pub(crate) fn overtake(&mut self) -> DiskTake {
        let newly = !self.disk_conflict;
        self.disk_conflict = true;
        self.overtaken = Some(self.disk_revision);
        self.version.clone_from(&self.replaced);
        if newly {
            return DiskTake::Conflicted;
        }
        DiskTake::Kept
    }

    #[must_use]
    pub fn base_version(&self) -> Option<&str> {
        self.version.as_deref()
    }

    #[must_use]
    pub const fn has_disk_conflict(&self) -> bool {
        self.disk_conflict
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
    fn the_base_is_the_newest_disk_state_the_person_was_told_of(cx: &mut TestAppContext) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        note(&document, ("a", "v1"), window);
        note(&document, ("other", "v9"), window);
        assert_eq!(base(&document, window).as_deref(), Some("v1"));
        window.simulate_input("x");
        disk_moves(&document, "b", window);
        note(&document, ("b", "v2"), window);
        assert_eq!(base(&document, window).as_deref(), Some("v2"), "told of b");
        note(&document, ("a", "v1"), window);
        let conflicted = document.read_with(window, |document, _| document.has_disk_conflict());
        assert!(!conflicted, "disk is back to what was saved");
    }

    #[gpui::test]
    fn disk_text_equal_to_the_typed_text_is_saved_at_its_version(cx: &mut TestAppContext) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        window.simulate_input("x");
        document.update(window, |document, cx| {
            let since = document.save_mark();
            document.take_disk_version(("xa", Some("v2"), since), cx);
        });
        let dirty = document.read_with(window, Document::is_dirty);
        assert!(!dirty, "nothing left to save");
        assert_eq!(base(&document, window).as_deref(), Some("v2"));
    }
}
