use gpui::App;
use layout::ScrollFacts;
use protocol::PaneId;

use crate::panes::surface::editor::document::editor_panes::EditorPanes;
use crate::panes::surface::editor::document::editor_panes::load::follow::followed::Followed;

impl EditorPanes {
    pub(crate) fn scroll_facts(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> ScrollFacts {
        let panes = self.panes.borrow();
        let view = panes.get(pane).and_then(Followed::view);
        view.map_or(ScrollFacts::STILL, |view| view.read(cx).scroll_facts(cx))
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{TestAppContext, VisualTestContext};
    use layout::Reach;

    use super::*;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        Opened, PANE, PATH, opened,
    };
    use crate::system::test_support::FakeDocuments;

    fn facts(
        panes: &EditorPanes,
        name: &str,
        window: &mut VisualTestContext,
    ) -> ScrollFacts {
        let pane = PaneId::new(name).unwrap();
        window.update(|_, cx| panes.scroll_facts(&pane, cx))
    }

    #[gpui::test]
    fn a_shown_file_says_how_it_scrolls_and_one_not_shown_has_nothing_to(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, &"wide ".repeat(2_000));
        let Opened { panes, window, .. } = opened(&documents, cx);
        window.run_until_parked();
        let across = Reach::Scrolls {
            back: false,
            ahead: true,
        };
        assert_eq!(facts(&panes, PANE, window).x, across);
        assert_eq!(facts(&panes, "nobody", window), ScrollFacts::STILL);
    }
}
