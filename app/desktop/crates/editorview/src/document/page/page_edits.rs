use gpui::{App, Context};
use gpui_kit::base::input::Rope;

use crate::DiskTake;
use crate::document::Document;
use crate::document::page::page_edit::PageEdit;
use crate::document::page::page_run::PageRun;

impl Document {
    #[must_use]
    pub fn revision(
        &self,
        cx: &App,
    ) -> u64 {
        self.text.read(cx).revision()
    }

    pub fn take_page_edit(
        &mut self,
        edit: PageEdit<'_>,
        cx: &mut Context<'_, Self>,
    ) -> DiskTake {
        let PageEdit {
            page,
            text,
            revision,
        } = edit;
        let since = self.changed_by_others(page, cx);
        if !self.take_page_text(text, cx) {
            return DiskTake::Kept;
        }
        self.page_run = Some(PageRun {
            page: page.to_owned(),
            since,
            until: self.revision(cx),
        });
        if revision < self.disk_revision && self.is_dirty(cx) {
            return self.overtake();
        }
        if revision < since && since > self.disk_revision {
            return DiskTake::Crossed;
        }
        DiskTake::Kept
    }

    pub fn take_page_text(
        &mut self,
        text: &str,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        if self.notice().is_some() {
            return false;
        }
        let text = Rope::from(self.format.hold(text));
        self.text.update(cx, |shared, cx| shared.set(text, cx))
    }

    fn changed_by_others(
        &self,
        page: &str,
        cx: &App,
    ) -> u64 {
        let revision = self.revision(cx);
        let own = self
            .page_run
            .as_ref()
            .filter(|run| run.page == page && run.until == revision);
        own.map_or(revision, |run| run.since)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Entity, TestAppContext, VisualTestContext};

    use super::*;
    use crate::view::editor_view::test_support::{document_of, listened, opened, press};
    use crate::{Access, EditorView};

    type Typed<'a> = (&'a str, &'a str, u64);
    type Case<'a> = (&'a str, &'a [Typed<'a>], DiskTake);

    fn page_edit(
        document: &Entity<Document>,
        typed: Typed<'_>,
        window: &mut VisualTestContext,
    ) -> DiskTake {
        let (page, text, revision) = typed;
        let edit = PageEdit {
            page,
            text,
            revision,
        };
        document.update(window, |document, cx| document.take_page_edit(edit, cx))
    }

    fn last_taken(
        edits: &[Typed<'_>],
        cx: &mut TestAppContext,
    ) -> (DiskTake, bool) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        let took = edits
            .iter()
            .map(|edit| page_edit(&document, *edit, window))
            .last();
        let conflicted = document.read_with(window, |document, _| document.has_disk_conflict());
        (took.expect("an edit"), conflicted)
    }

    fn disk_moves(
        document: &Entity<Document>,
        (disk, version): (&str, &str),
        window: &mut VisualTestContext,
    ) {
        document.update(window, |document, cx| {
            let since = document.save_mark();
            document.take_disk_version((disk, Some(version), since), cx);
        });
    }

    #[gpui::test]
    fn a_page_edit_of_a_text_older_than_the_disk_s_is_held_on_the_older_version(
        cx: &mut TestAppContext
    ) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        document.update(window, |document, _| document.rebase(Some("v1")));
        disk_moves(&document, ("b", "v2"), window);
        let first = page_edit(&document, ("p1", "ax", 0), window);
        assert_eq!(first, DiskTake::Conflicted);
        let second = page_edit(&document, ("p1", "axy", 0), window);
        assert_eq!(second, DiskTake::Kept);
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
    fn an_edit_over_words_its_page_never_showed_is_told_apart_from_an_ordinary_one(
        cx: &mut TestAppContext
    ) {
        let cases: [Case<'_>; 6] = [
            ("the first edit", &[("p1", "ax", 0)], DiskTake::Kept),
            (
                "a page typing on over its own words",
                &[("p1", "ax", 0), ("p1", "axy", 0), ("p1", "axyz", 0)],
                DiskTake::Kept,
            ),
            (
                "the other page, shown the words",
                &[("p1", "ax", 0), ("p2", "axy", 1)],
                DiskTake::Kept,
            ),
            (
                "the other page, not shown the words",
                &[("p1", "ax", 0), ("p2", "ay", 0)],
                DiskTake::Crossed,
            ),
            (
                "the other page, shown only the first of two edits",
                &[("p1", "ax", 0), ("p1", "axx", 0), ("p2", "axy", 1)],
                DiskTake::Crossed,
            ),
            (
                "the same words in both pages",
                &[("p1", "ax", 0), ("p2", "ax", 0)],
                DiskTake::Kept,
            ),
        ];
        for (name, edits, expected) in cases {
            assert_eq!(last_taken(edits, cx), (expected, false), "{name}");
        }
    }

    #[gpui::test]
    fn a_page_shown_the_disk_s_text_edits_it_as_an_ordinary_edit(cx: &mut TestAppContext) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        disk_moves(&document, ("b", "v2"), window);
        let shown = window.read(|cx| document.read(cx).revision(cx));
        let took = page_edit(&document, ("p1", "bx", shown), window);
        assert_eq!(took, DiskTake::Kept);
        let conflicted = document.read_with(window, |document, _| document.has_disk_conflict());
        assert!(!conflicted);
    }

    #[gpui::test]
    fn undo_brings_back_the_words_another_page_replaced(cx: &mut TestAppContext) {
        let (view, window) = opened(("a", None), Access::Editable, cx);
        listened(&view, window);
        let document = document_of(&view, window);
        page_edit(&document, ("p1", "ax", 0), window);
        page_edit(&document, ("p2", "ay", 0), window);
        press("@input::Undo", window);
        assert_eq!(view.read_with(window, EditorView::text), "ax");
    }
}
