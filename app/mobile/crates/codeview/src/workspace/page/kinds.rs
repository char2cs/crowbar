use panehost::{PaneKind, PaneKinds};
use protocol::PaneId;

#[derive(Debug)]
pub(crate) struct Kinds<'a>(pub(crate) &'a editorview::EditorPanes);

impl PaneKinds for Kinds<'_> {
    fn kind_of(
        &self,
        pane: &PaneId,
    ) -> Option<PaneKind> {
        self.0.kind_of(pane)
    }

    fn read_only_reason(
        &self,
        _: &layout::PaneInstance,
    ) -> Option<String> {
        None
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn only_what_a_page_draws_gets_a_page(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for (name, pages) in [("a.rs", 0), ("notes.md", 1)] {
            screen.open_file(name);
            assert_eq!(screen.seen_pages().len(), pages, "{name}");
        }
    }
}
