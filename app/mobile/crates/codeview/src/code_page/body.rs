use gpui::{
    AnyElement, Context, IntoElement as _, ParentElement as _, Styled as _, Window, div, px,
};
use protocol::PaneId;
use ui::text_size;

use crate::code_page::CodePage;

const BAR: f32 = 60.0;
const BAR_ROOM: f32 = 16.0;

impl CodePage {
    pub(super) fn body(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let Some(pane) = self.workspace.read(cx).shown_pane() else {
            let menu = self.new_tab(window, cx);
            return self.around(menu);
        };
        if self.workspace.read(cx).is_browser(&pane) {
            return self.browser(&pane, window, cx);
        }
        let terminal = self.workspace.update(cx, |workspace, cx| {
            workspace.terminal_page(&pane, window, cx)
        });
        if let Some(terminal) = terminal {
            return self.around(terminal.into_any_element());
        }
        let file = self.workspace.update(cx, |workspace, cx| {
            workspace.editors.content(&pane, window, cx)
        });
        let handles = self.handles(&pane, cx);
        self.around(
            div()
                .size_full()
                .children(file)
                .children(handles)
                .into_any_element(),
        )
    }

    fn around(
        &self,
        content: AnyElement,
    ) -> AnyElement {
        div()
            .relative()
            .size_full()
            .child(self.place())
            .child(content)
            .into_any_element()
    }

    fn browser(
        &self,
        pane: &PaneId,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let line = text_size::LINE_HEIGHT.to_pixels(window.rem_size());
        let height = px(BAR).max(line + px(BAR_ROOM));
        let bar = self
            .workspace
            .update(cx, |workspace, cx| workspace.bar_of(pane, cx));
        div()
            .flex()
            .flex_col()
            .size_full()
            .child(div().flex_none().h(height).child(bar))
            .child(div().relative().flex_1().min_h_0().child(self.place()))
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn scrolling_a_file_never_calls_the_keyboard_and_a_tap_does(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("long.txt", &"line\n".repeat(400));
        screen.open_path("long.txt");
        screen.scroll_code((0.0, -200.0));
        assert!(!screen.is_typing(), "reading comes first");
        screen.tap_in_code();
        assert!(screen.is_typing());
    }

    #[gpui::test]
    fn a_browser_has_its_address_above_the_page(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        let whole = screen.place_of_code();
        screen.press("new tab");
        screen.press("open browser");
        let below = screen.place_of_code();
        assert!(below.y - whole.y > 40.0, "{below:?} below {whole:?}");
    }

    #[gpui::test]
    fn a_page_lies_exactly_where_its_place_is_drawn(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("notes.md");
        let place = screen.place_of_code();
        let bar = screen.frame_of("new tab");
        assert!((place.width - 402.0).abs() < 0.5, "{place:?}");
        assert!(place.y + place.height <= bar.y, "above the tabs: {place:?}");
    }

    #[gpui::test]
    fn the_address_has_room_for_its_line_in_large_text(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        let whole = screen.place_of_code();
        screen.press("new tab");
        screen.press("open browser");
        for (scale, bar) in [(1.0, 60.0), (3.0, 76.0)] {
            screen.scale_text(scale);
            let below = screen.place_of_code();
            let tall = below.y - whole.y;
            assert!((tall - bar).abs() < 0.5, "at {scale}: {tall}");
        }
    }
}
