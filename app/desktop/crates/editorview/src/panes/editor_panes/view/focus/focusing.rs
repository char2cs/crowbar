use gpui::{App, Focusable as _, Window};
use protocol::PaneId;

use crate::panes::editor_panes::EditorPanes;
use crate::panes::editor_panes::view::focus::keyboard::Keyboard;
use crate::panes::editor_panes::view::show::pane_view::PaneView;

impl EditorPanes {
    pub fn holds_keyboard(
        &self,
        pane: &PaneId,
        window: &Window,
        cx: &App,
    ) -> bool {
        let panes = self.panes.borrow();
        let view = panes.get(pane).and_then(|followed| followed.view());
        view.is_some_and(|view| view.focus_handle(cx).is_focused(window))
    }

    pub fn focus(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) {
        let mut panes = self.panes.borrow_mut();
        let Some(followed) = panes
            .get_mut(pane)
            .filter(|f| self.view_of(f) == PaneView::Source)
        else {
            return;
        };
        match followed.view() {
            Some(view) => window.focus(&view.focus_handle(cx), cx),
            None => followed.keyboard = Keyboard::Take,
        }
    }
}

impl EditorPanes {
    pub fn reveal(
        &self,
        (pane, at): (&PaneId, (u32, u32)),
        window: &mut Window,
        cx: &mut App,
    ) {
        let view = self
            .panes
            .borrow()
            .get(pane)
            .and_then(|f| f.view().cloned());
        let Some(view) = view else {
            return;
        };
        view.update(cx, |view, cx| view.reveal_lsp_position(at, window, cx));
    }
}

#[cfg(all(test, feature = "fake"))]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use serde_json::json;

    use super::*;
    use crate::panes::editor_panes::Landing;
    use crate::panes::editor_panes::tests::{
        PANE, PATH, TEXT, landed, layout_with, panes_over, shown_in,
    };
    use crate::panes::fake::fake_documents::FakeDocuments;

    #[gpui::test]
    fn a_file_pane_focused_as_it_opens_or_pressed_later_takes_the_keyboard(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        let focused = PaneId::new(PANE).unwrap();
        panes.follow(&layout_with(json!({"path": PATH})), Some(&focused));
        assert_eq!(landed(&panes, &heard), Landing::Shown);
        let (view, window) = shown_in(&panes, cx);
        let has_keys = |window: &mut gpui::VisualTestContext| {
            window.update(|window, cx| view.focus_handle(cx).is_focused(window))
        };
        assert!(has_keys(window), "focused as it opened");
        window.update(Window::blur);
        assert!(!has_keys(window), "the keyboard went elsewhere");
        let pane = PaneId::new(PANE).unwrap();
        window.update(|window, cx| panes.focus(&pane, window, cx));
        assert!(has_keys(window), "its tab was pressed");
    }
}
