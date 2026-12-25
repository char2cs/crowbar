use gpui::{App, Context};
use gpui_kit::base::input::Rope;

use crate::document::{DiskFormat, Document};
use crate::{DiskTake, SaveMark};

impl Document {
    #[must_use]
    pub const fn save_mark(&self) -> SaveMark {
        self.save_mark
    }

    pub(crate) fn on_disk(
        &self,
        held: &str,
    ) -> String {
        self.format.restore(held)
    }

    pub(crate) fn held_as(
        &self,
        written: &str,
        cx: &App,
    ) -> Rope {
        let buffer = self.text.read(cx).text();
        if self.on_disk(&buffer.to_string()) == written {
            return buffer.clone();
        }
        Rope::from(self.format.hold(written))
    }

    #[must_use]
    pub fn saved_text(&self) -> String {
        self.on_disk(&self.saved.to_string())
    }

    pub fn take_disk_text(
        &mut self,
        (disk, since): (&str, SaveMark),
        cx: &mut Context<'_, Self>,
    ) -> DiskTake {
        if !since.same_save(self.save_mark) {
            return DiskTake::Kept;
        }
        if !self.is_dirty(cx) {
            return self.take_clean(disk, cx);
        }
        let moved = self.saved_text() != disk && self.text(cx) != disk;
        if !moved || self.disk_conflict {
            return DiskTake::Kept;
        }
        self.disk_conflict = true;
        DiskTake::Conflicted
    }

    pub fn take_reloaded_text(
        &mut self,
        (disk, since): (&str, SaveMark),
        cx: &mut Context<'_, Self>,
    ) -> DiskTake {
        if !since.same_save(self.save_mark) {
            return DiskTake::Kept;
        }
        self.adopt(disk, cx)
    }

    #[must_use]
    pub const fn disk_revision(&self) -> u64 {
        self.disk_revision
    }

    pub fn take_page_edit(
        &mut self,
        (text, revision): (&str, u64),
        cx: &mut Context<'_, Self>,
    ) -> DiskTake {
        self.take_page_text(text, cx);
        if revision >= self.disk_revision || !self.is_dirty(cx) {
            return DiskTake::Kept;
        }
        self.overtake()
    }

    pub fn take_page_text(
        &mut self,
        text: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if self.notice().is_some() {
            return;
        }
        let text = Rope::from(self.format.hold(text));
        self.text.update(cx, |shared, cx| shared.set(text, cx));
    }

    fn take_clean(
        &mut self,
        disk: &str,
        cx: &mut Context<'_, Self>,
    ) -> DiskTake {
        if self.saved_text() == disk {
            return DiskTake::Kept;
        }
        self.adopt(disk, cx)
    }

    fn adopt(
        &mut self,
        disk: &str,
        cx: &mut Context<'_, Self>,
    ) -> DiskTake {
        self.format = DiskFormat::of(disk);
        let disk = Rope::from(self.format.hold(disk));
        self.saved = disk.clone();
        self.save_mark = next_mark(self.save_mark);
        self.disk_conflict = false;
        self.overtaken = None;
        self.replaced.clone_from(&self.version);
        self.disk_revision = self.disk_revision.wrapping_add(1);
        self.text.update(cx, |shared, cx| shared.set(disk, cx));
        self.report_dirty(cx);
        DiskTake::Taken
    }
}

pub(crate) const fn next_mark(mark: SaveMark) -> SaveMark {
    SaveMark {
        saves: mark.saves.wrapping_add(1),
        autosave: false,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Entity, TestAppContext, VisualTestContext};

    use super::*;
    use crate::view::editor_view::test_support::{document_of, listened, opened, press};
    use crate::{Access, EditorEvent, EditorView};

    fn take(
        document: &Entity<Document>,
        (disk, since): (&str, SaveMark),
        window: &mut VisualTestContext,
    ) -> DiskTake {
        document.update(window, |document, cx| {
            document.take_disk_text((disk, since), cx)
        })
    }

    fn reload(
        document: &Entity<Document>,
        since: SaveMark,
        window: &mut VisualTestContext,
    ) -> DiskTake {
        document.update(window, |document, cx| {
            document.take_reloaded_text(("a", since), cx)
        })
    }

    fn mark(
        document: &Entity<Document>,
        window: &mut VisualTestContext,
    ) -> SaveMark {
        document.read_with(window, |document, _| document.save_mark())
    }

    fn dirty(
        document: &Entity<Document>,
        window: &mut VisualTestContext,
    ) -> bool {
        document.read_with(window, Document::is_dirty)
    }

    #[gpui::test]
    fn a_clean_document_takes_the_disk_text_in_one_undo_step_keeping_the_caret(
        cx: &mut TestAppContext
    ) {
        let (view, window) = opened(("a\nb\nc", Some(3)), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        let since = mark(&document, window);
        assert_eq!(
            take(&document, ("a\nB\nc\nd", since), window),
            DiskTake::Taken
        );
        assert_eq!(view.read_with(window, EditorView::text), "a\nB\nc\nd");
        assert!(!dirty(&document, window), "clean");
        assert_eq!(view.read_with(window, |view, cx| view.caret(cx).line), 3);
        press("@input::Undo", window);
        assert_eq!(
            view.read_with(window, EditorView::text),
            "a\nb\nc",
            "undone"
        );
        assert!(dirty(&document, window), "undo leaves disk");
    }

    #[gpui::test]
    fn a_dirty_document_keeps_its_edits_and_is_flagged_once_when_disk_moves(
        cx: &mut TestAppContext
    ) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        window.simulate_input("x");
        let since = mark(&document, window);
        let cases = [
            ("a", DiskTake::Kept),
            ("xa", DiskTake::Kept),
            ("b", DiskTake::Conflicted),
            ("c", DiskTake::Kept),
        ];
        for (disk, expected) in cases {
            assert_eq!(take(&document, (disk, since), window), expected, "{disk}");
            assert_eq!(view.read_with(window, EditorView::text), "xa", "{disk}");
        }
    }

    #[gpui::test]
    fn a_reload_drops_the_edits_for_the_disk_text_unless_a_save_landed_first(
        cx: &mut TestAppContext
    ) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        window.simulate_input("x");
        let since = mark(&document, window);
        let stale = next_mark(since);
        assert_eq!(reload(&document, stale, window), DiskTake::Kept, "stale");
        assert_eq!(reload(&document, since, window), DiskTake::Taken, "taken");
        assert_eq!(view.read_with(window, EditorView::text), "a");
        assert!(!dirty(&document, window), "clean");
    }

    #[gpui::test]
    fn a_read_begun_before_the_latest_save_never_lands(cx: &mut TestAppContext) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        let since = mark(&document, window);
        window.simulate_input("x");
        document.update(window, |document, cx| document.mark_saved("xa", cx));
        assert_eq!(take(&document, ("a", since), window), DiskTake::Kept);
        assert_eq!(view.read_with(window, EditorView::text), "xa");
    }

    #[gpui::test]
    fn the_rich_view_s_text_dirties_the_document_once_and_undoes_in_one_step(
        cx: &mut TestAppContext
    ) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        let heard = listened(&view, window);
        let document = document_of(&view, window);
        for _ in 0..2 {
            document.update(window, |document, cx| document.take_page_text("a b", cx));
        }
        assert_eq!(view.read_with(window, EditorView::text), "a b");
        assert_eq!(*heard.borrow(), [EditorEvent::DirtyChanged(true)]);
        press("@input::Undo", window);
        assert_eq!(
            view.read_with(window, EditorView::text),
            "a",
            "one undo step"
        );
    }
    fn page_edit(
        document: &Entity<Document>,
        (text, revision): (&str, u64),
        window: &mut VisualTestContext,
    ) -> DiskTake {
        document.update(window, |document, cx| {
            document.take_page_edit((text, revision), cx)
        })
    }

    #[gpui::test]
    fn a_page_edit_of_a_text_older_than_the_disk_s_is_held_on_the_older_version(
        cx: &mut TestAppContext
    ) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        document.update(window, |document, _| document.rebase(Some("v1")));
        let since = mark(&document, window);
        let disk = ("b", Some("v2"), since);
        document.update(window, |document, cx| document.take_disk_version(disk, cx));
        assert_eq!(
            page_edit(&document, ("ax", 0), window),
            DiskTake::Conflicted
        );
        assert_eq!(page_edit(&document, ("axy", 0), window), DiskTake::Kept);
        document.read_with(window, |document, _| {
            assert_eq!(document.base_version(), Some("v1"));
            assert!(document.has_disk_conflict() && document.is_overtaken());
        });
        let told = document.update(window, |document, _| {
            let first = document.note_version(("b", Some("v2")));
            (first, document.note_version(("b", Some("v2"))))
        });
        assert_eq!(
            told,
            (true, false),
            "warned once, then saving is the choice"
        );
    }

    #[gpui::test]
    fn a_page_edit_of_the_text_the_page_really_has_is_an_ordinary_edit(cx: &mut TestAppContext) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        let since = mark(&document, window);
        take(&document, ("b", since), window);
        assert_eq!(page_edit(&document, ("bx", 1), window), DiskTake::Kept);
        document.read_with(window, |document, _| {
            assert!(!document.has_disk_conflict());
        });
    }
}
