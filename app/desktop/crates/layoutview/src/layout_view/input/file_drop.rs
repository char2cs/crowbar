use gpui::{Context, ExternalPaths, Window};

use crate::layout_view::LayoutView;
use crate::layout_view::drag::drop::drop_target::contains;
use crate::layout_view::input::layout_event::LayoutEvent;

impl LayoutView {
    pub(crate) fn paths_dropped(
        &mut self,
        dropped: &ExternalPaths,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let point = self.local_point(window.mouse_position());
        let onto = self.native_pane_at(point);
        if let Some(onto) = onto {
            let paths = dropped.paths().to_vec();
            cx.emit(LayoutEvent::OpenHostFiles { paths, onto });
        }
    }

    fn native_pane_at(
        &self,
        point: (f32, f32),
    ) -> Option<protocol::PaneId> {
        let (local, tab) = (self.local(), self.tab.as_ref()?);
        let over = |rect: layout::Rect| contains(rect, point);
        let chat = |pane| tab.group_of(pane).and_then(|group| group.chat()) == Some(pane);
        let holes = self.holes(local);
        if holes.iter().any(|hole| over(hole.rect) && chat(&hole.pane)) {
            return None;
        }
        let slots = tab.layout(local);
        let slot = slots.into_iter().find(|slot| over(slot.rect))?;
        Some(slot.pane)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};
    use layout::Edge;

    use crate::test_support::{layout_of, open};

    fn desktop_drop(
        cx: &mut gpui::VisualTestContext,
        position: gpui::Point<gpui::Pixels>,
    ) -> Vec<std::path::PathBuf> {
        let files = vec![std::path::PathBuf::from("/Users/me/notes.md")];
        let paths = gpui::ExternalPaths(files.iter().cloned().collect());
        cx.simulate_event(gpui::FileDropEvent::Entered { position, paths });
        cx.simulate_event(gpui::FileDropEvent::Submit { position });
        files
    }

    #[gpui::test]
    fn files_dropped_from_the_desktop_on_an_ide_pane_or_its_strip_open_in_that_group(
        cx: &mut TestAppContext
    ) {
        let ide = ["b", "c"].map(crate::test_support::pane_id);
        let native = crate::test_support::FakeSource::starting_at_first_tab()
            .native(ide[0].clone())
            .native(ide[1].clone());
        let pageless = crate::test_support::FakeSource::starting_at_first_tab();
        let cases = [native, pageless];
        for source in cases {
            let layout = crate::test_support::stacked_layout();
            let harness = crate::test_support::open_with(cx, &layout, source);
            let (cx, opened) = (harness.cx, harness.opened);
            let expected = strip_and_body_drops(cx, &ide[1]);
            assert_eq!(opened.borrow().clone(), expected);
        }
    }

    fn strip_and_body_drops(
        cx: &mut gpui::VisualTestContext,
        onto: &protocol::PaneId,
    ) -> Vec<crate::LayoutEvent> {
        let strip = crate::test_support::in_tab_bar(cx, 69.0);
        let body = strip + point(px(0.0), px(120.0));
        let spots = [strip, body];
        spots
            .map(|spot| crate::LayoutEvent::OpenHostFiles {
                paths: desktop_drop(cx, spot),
                onto: onto.clone(),
            })
            .to_vec()
    }

    #[gpui::test]
    fn files_dropped_on_an_open_ide_with_no_tab_open_in_that_group(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        let pane = crate::test_support::pane_id("a");
        let view = layout::EditorView::Open;
        let open_ide = layout::Command::SetEditorView { pane, view };
        layout.apply(open_ide).expect("open the ide");
        let harness = open(cx, &layout);
        let (cx, opened) = (harness.cx, harness.opened);
        let empty = cx.debug_bounds("pane-part-empty-a").expect("empty ide");
        let paths = desktop_drop(cx, empty.center());
        let onto = crate::test_support::pane_id("a");
        let expected = [crate::LayoutEvent::OpenHostFiles { paths, onto }];
        assert_eq!(opened.borrow().clone(), expected);
    }

    #[gpui::test]
    fn files_dropped_from_the_desktop_over_a_chat_are_left_to_the_chat(cx: &mut TestAppContext) {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let harness = open(cx, &layout);
        let (view, cx, opened) = (harness.view, harness.cx, harness.opened);
        let size = view.read_with(cx, |view, _| view.bounds.size);
        desktop_drop(cx, point(size.width / 4.0, size.height / 2.0));
        assert!(opened.borrow().is_empty(), "{:?}", opened.borrow());
    }
}
