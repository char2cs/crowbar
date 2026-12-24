use gpui::{Div, InteractiveElement as _, IntoElement as _, MouseButton};
use layout::{PaneGroup, Rect};
use protocol::WindowHeader;

use crate::geometry::pane_frame::PaneFrame;
use crate::layout_view::LayoutView;
use crate::layout_view::pane::cell::pane_ground::placed;
use crate::layout_view::swipe::laid_group::LaidGroup;

impl LayoutView {
    #[must_use]
    pub fn header_room(
        &self,
        header: Rect,
    ) -> WindowHeader {
        let Some(corner) = self.chrome.corner.filter(|corner| header.y < corner.height) else {
            return WindowHeader::default();
        };
        let inset = (corner.inset - header.x).max(0.0);
        WindowHeader {
            inset,
            height: corner.height - header.y,
            close: corner.close && inset > 0.0,
        }
    }

    #[must_use]
    pub fn title_corner(&self) -> (Option<WindowHeader>, bool) {
        let holes = self.holes(self.local());
        let paged = holes.iter().any(|hole| self.header_room(hole.rect).close);
        (self.chrome.corner, paged)
    }

    pub(crate) fn room_at(
        &self,
        bar: Rect,
        frame: &PaneFrame,
    ) -> WindowHeader {
        self.header_room(Rect {
            x: bar.x + frame.hole.x,
            y: bar.y + frame.hole.y,
            ..bar
        })
    }

    pub(crate) fn below_title(
        &self,
        mut laid: LaidGroup,
        (group, frame): (&PaneGroup, &PaneFrame),
    ) -> LaidGroup {
        let by = self.title_row(group, frame).map_or(0.0, |row| row.height);
        laid.shown.editor = laid.shown.editor.map(|at| Rect {
            y: at.y + by,
            height: (at.height - by).max(0.0),
            ..at
        });
        laid
    }

    pub(crate) fn title_grip(
        &self,
        group: &PaneGroup,
        frame: &PaneFrame,
    ) -> Option<Div> {
        let row = self.title_row(group, frame)?;
        let grip = placed(row, "title-grip", gpui::Empty.into_any_element());
        Some(grip.on_mouse_down(MouseButton::Left, |_, window, _| window.start_window_move()))
    }

    fn title_row(
        &self,
        group: &PaneGroup,
        frame: &PaneFrame,
    ) -> Option<Rect> {
        group.active_tab().filter(|_| group.chat().is_none())?;
        let area = frame.local();
        let room = self.room_at(area, frame);
        (room.inset > 0.0).then(|| Rect {
            x: room.inset,
            width: (area.width - room.inset).max(0.0),
            height: room.height,
            ..area
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, VisualTestContext};
    use layout::{Command, EditorView, Rect};
    use protocol::WindowHeader;

    use crate::geometry::chrome::chrome_context::ChromeContext;
    use crate::layout_view::LayoutView;
    use crate::test_support::{
        FakeSource, layout_of, open, open_tab, open_with, pane_id, settings_layout,
    };

    const CORNER: WindowHeader = WindowHeader {
        inset: 38.0,
        height: 42.0,
        close: true,
    };

    fn opened(
        view: Option<EditorView>,
        corner: Option<WindowHeader>,
        cx: &mut TestAppContext,
    ) -> crate::test_support::Harness<'_> {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let shown = view.map(|view| Command::SetEditorView {
            pane: pane_id("t1"),
            view,
        });
        if let Some(shown) = shown {
            layout.apply(shown).expect("the IDE shows");
        }
        let harness = open(cx, &layout);
        let chrome = ChromeContext {
            corner,
            ..ChromeContext::default()
        };
        harness
            .view
            .update(harness.cx, |view, cx| view.set_chrome(chrome, cx));
        harness.cx.run_until_parked();
        harness
    }

    #[gpui::test]
    fn only_a_header_along_the_window_top_makes_room_and_only_the_one_under_the_button_insets(
        cx: &mut TestAppContext
    ) {
        let at = |x, y| Rect {
            x,
            y,
            width: 200.0,
            height: 300.0,
        };
        let room = |inset, height, close| WindowHeader {
            inset,
            height,
            close,
        };
        let cases = [
            ("the top-left pane", at(0.0, 0.0), room(38.0, 42.0, true)),
            (
                "a top pane to its right",
                at(201.0, 0.0),
                room(0.0, 42.0, false),
            ),
            ("a pane below", at(0.0, 301.0), WindowHeader::default()),
            (
                "a pane one hairline down",
                at(0.0, 1.0),
                room(38.0, 41.0, true),
            ),
        ];
        let harness = opened(None, Some(CORNER), cx);
        for (what, header, expected) in cases {
            let found = harness
                .view
                .read_with(harness.cx, |view, _| view.header_room(header));
            assert_eq!(found, expected, "{what}");
        }
    }

    #[gpui::test]
    fn only_the_bar_under_the_window_button_leaves_it_room(cx: &mut TestAppContext) {
        let mut first_tab = |view, corner| {
            let cx: &mut VisualTestContext = opened(Some(view), corner, cx).cx;
            let tab = cx.debug_bounds("strip-tab-frame-t1").expect("a tab");
            f32::from(tab.left())
        };
        let plain = first_tab(EditorView::Cover, None);
        let covering = first_tab(EditorView::Cover, Some(CORNER));
        let beside = first_tab(EditorView::Open, None);
        let beside_under = first_tab(EditorView::Open, Some(CORNER));
        assert!(
            plain < CORNER.inset,
            "{plain} keeps the strip's own padding"
        );
        assert_eq!(
            covering, CORNER.inset,
            "the first tab starts past the button"
        );
        assert_eq!(
            beside_under, beside,
            "a bar right of the chat is not under it"
        );
    }

    #[gpui::test]
    fn a_page_under_the_corner_draws_the_button_and_a_native_strip_leaves_it_to_the_window(
        cx: &mut TestAppContext
    ) {
        let cases = [
            (None, Some(CORNER), true),
            (Some(EditorView::Cover), Some(CORNER), false),
            (None, None, false),
        ];
        for (view, corner, paged) in cases {
            let harness = opened(view, corner, cx);
            let found = harness
                .view
                .read_with(harness.cx, |view, _| view.title_corner());
            assert_eq!(found, (corner, paged), "{view:?}");
        }
    }

    fn alone(
        source: FakeSource,
        corner: Option<WindowHeader>,
        cx: &mut TestAppContext,
    ) -> crate::test_support::Harness<'_> {
        let harness = open_with(cx, &settings_layout(), source);
        let chrome = ChromeContext {
            corner,
            ..ChromeContext::default()
        };
        harness
            .view
            .update(harness.cx, |view, cx| view.set_chrome(chrome, cx));
        harness.cx.run_until_parked();
        harness
    }

    #[gpui::test]
    fn drawn_content_with_no_strip_starts_below_the_window_button_beside_a_grip(
        cx: &mut TestAppContext
    ) {
        let native = || FakeSource::starting_at_first_tab().native(pane_id("s"));
        let cases = [(None, 0.0, None), (Some(CORNER), 42.0, Some(38.0))];
        for (corner, top, grip) in cases {
            let cx = alone(native(), corner, cx).cx;
            let part = cx.debug_bounds("pane-part-s").expect("drawn");
            assert_eq!(f32::from(part.top()), top, "{corner:?}");
            let found = cx.debug_bounds("pane-part-title-grip");
            assert_eq!(found.map(|at| f32::from(at.left())), grip, "{corner:?}");
        }
    }

    fn tops_and_paged(
        view: &LayoutView,
        _: &gpui::App,
    ) -> (Vec<f32>, bool) {
        let holes = view.holes(view.local());
        let tops = holes.iter().map(|hole| hole.rect.y).collect();
        (tops, view.title_corner().1)
    }

    fn page_with_bar(chrome: f32) -> FakeSource {
        let source = FakeSource::starting_at_first_tab();
        if chrome > 0.0 {
            return source.with_chrome(pane_id("s"), chrome);
        }
        source
    }

    #[gpui::test]
    fn a_chatless_page_under_the_window_button_moves_down_and_leaves_the_button_to_the_window(
        cx: &mut TestAppContext
    ) {
        let cases = [(36.0, CORNER.height + 36.0), (0.0, CORNER.height)];
        for (chrome, top) in cases {
            let source = page_with_bar(chrome);
            let harness = alone(source, Some(CORNER), cx);
            let (tops, paged) = harness.view.read_with(harness.cx, tops_and_paged);
            assert_eq!(tops, [top], "bar and page both moved");
            assert!(!paged, "the page leaves the button to the window");
        }
    }
}
