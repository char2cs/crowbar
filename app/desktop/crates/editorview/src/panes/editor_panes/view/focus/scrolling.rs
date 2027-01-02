use gpui::{App, Entity, Window};
use layout::ScrollFacts;
use protocol::PaneId;

use crate::EditorView;
use crate::panes::editor_panes::EditorPanes;
use crate::panes::editor_panes::load::follow::followed::Followed;
use crate::panes::editor_panes::view::show::pane_view::PaneView;

impl EditorPanes {
    pub fn scroll_facts(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> ScrollFacts {
        let panes = self.panes.borrow();
        let view = panes.get(pane).and_then(Followed::view);
        view.map_or(ScrollFacts::STILL, |view| view.read(cx).scroll_facts(cx))
    }

    pub fn scroll_to_top(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) {
        let Some(view) = self.view(pane) else {
            return;
        };
        let state = view.read(cx).state().clone();
        state.update(cx, |state, cx| state.set_scroll_y_f64(0.0, cx));
    }

    pub fn view(
        &self,
        pane: &PaneId,
    ) -> Option<Entity<EditorView>> {
        self.panes.borrow().get(pane)?.view().cloned()
    }

    pub fn has_source(
        &self,
        pane: &PaneId,
    ) -> bool {
        let panes = self.panes.borrow();
        let followed = panes.get(pane);
        followed.is_some_and(|followed| {
            self.view_of(followed) == PaneView::Source && followed.phase.has_text()
        })
    }

    pub fn source(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) -> Option<Entity<EditorView>> {
        if !self.has_source(pane) {
            return None;
        }
        self.join(pane, window, cx);
        let mut panes = self.panes.borrow_mut();
        let followed = panes.get_mut(pane)?;
        followed.materialize((pane, &self.requests), window, cx);
        followed.view().cloned()
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{TestAppContext, VisualTestContext};
    use layout::Reach;

    use super::*;
    use crate::panes::editor_panes::tests::{Opened, PANE, PATH, opened};
    use crate::panes::fake::fake_documents::FakeDocuments;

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
        cx.update(crate::init);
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
        let shown = panes.view(&PaneId::new(PANE).unwrap()).unwrap();
        let text = shown.read_with(window, |view, cx| view.state().read(cx).text().to_string());
        assert_eq!(text, "wide ".repeat(2_000), "what the file's view shows");
        assert!(panes.view(&PaneId::new("nobody").unwrap()).is_none());
    }
}
