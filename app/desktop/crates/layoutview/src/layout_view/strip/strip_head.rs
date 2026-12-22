use std::rc::Rc;

use gpui::Context;
use ideshell::TabAction;
use layout::{Command, EditorView, PaneGroup};
use protocol::PaneId;

use crate::layout_view::LayoutView;
use crate::layout_view::input::layout_event::LayoutEvent;

impl LayoutView {
    pub(crate) fn split_action(
        group: &PaneGroup,
        anchor: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> TabAction {
        let view = EditorView::of(group).spread_flipped();
        Self::view_action((anchor, view), cx)
    }

    pub(crate) fn close_ide_action(
        anchor: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> TabAction {
        Self::view_action((anchor, EditorView::Closed), cx)
    }

    fn view_action(
        (pane, view): (&PaneId, EditorView),
        cx: &mut Context<'_, Self>,
    ) -> TabAction {
        let apply = LayoutEvent::Apply(Command::SetEditorView {
            pane: pane.clone(),
            view,
        });
        let emitter = cx.entity();
        Rc::new(move |_, cx| emitter.update(cx, |_, cx| cx.emit(apply.clone())))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::{layout_of, open, open_tab, pane_id, strip_of};

    #[gpui::test]
    fn the_strip_buttons_spread_and_close_the_ide(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        let strip = view.update(cx, |view, cx| strip_of(view, &pane_id("a"), cx));
        let strip = strip.expect("a strip");
        cx.update(|window, cx| {
            (strip.split)(window, cx);
            (strip.close)(window, cx);
        });
        let set = |view| Command::SetEditorView {
            pane: pane_id("t1"),
            view,
        };
        let expected = [set(EditorView::Cover), set(EditorView::Closed)];
        assert_eq!(commands.borrow().as_slice(), &expected);
    }
}
