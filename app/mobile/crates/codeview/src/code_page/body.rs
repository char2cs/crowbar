use gpui::{
    AnyElement, App, Context, Div, FontWeight, IntoElement as _, ParentElement as _, Styled as _,
    Window, div, px,
};
use protocol::PaneId;
use ui::{
    Button, ButtonSize, ButtonVariant, PartRole, ReadPart, Readable as _, Surface, Theme, text_size,
};

use crate::code_page::CodePage;

const BAR: f32 = 60.0;
const BAR_ROOM: f32 = 16.0;
const NOT_LOADED: &str = "This file can't be loaded now";
const NOT_OPENED: &str = "This page can't be opened";
const AGAIN: &str = "Try again";
const BUTTON_GAP: f32 = 12.0;
const MESSAGE_TEXT: f32 = 15.0;
const MESSAGE_PADDING: f32 = 32.0;
const LINES_GAP: f32 = 4.0;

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
        if self.workspace.read(cx).cannot_load(&pane) {
            return self.out_of_reach(window, cx);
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

    fn out_of_reach(
        &self,
        window: &Window,
        cx: &App,
    ) -> AnyElement {
        let then = format!("It opens when {} is back.", self.workspace.read(cx).host());
        notice((NOT_LOADED, then), window, cx).into_any_element()
    }

    fn unreached(
        &self,
        (pane, why): (&PaneId, String),
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let (again, of) = (self.workspace.clone(), pane.clone());
        let button = Button::new(AGAIN, AGAIN)
            .variant(ButtonVariant::Outline)
            .size(ButtonSize::Xl)
            .on(Surface::Window)
            .on_click(move |_, _, cx| {
                again.update(cx, |workspace, cx| workspace.try_again(&of, cx));
            });
        let button = div()
            .relative()
            .mt(px(BUTTON_GAP))
            .child(button)
            .readable(ReadPart::button(AGAIN, AGAIN));
        notice((NOT_OPENED, why), window, cx)
            .child(button)
            .into_any_element()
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
        let why = self.workspace.read(cx).failure_of(pane);
        let failed = why.map(|why| self.unreached((pane, why), window, cx));
        let bar = self
            .workspace
            .update(cx, |workspace, cx| workspace.bar_of(pane, cx));
        div()
            .flex()
            .flex_col()
            .size_full()
            .child(div().flex_none().h(height).child(bar))
            .child(
                div()
                    .relative()
                    .flex_1()
                    .min_h_0()
                    .child(self.place())
                    .children(failed),
            )
            .into_any_element()
    }
}

fn notice(
    (title, then): (&'static str, String),
    window: &Window,
    cx: &App,
) -> Div {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let told = ReadPart::new("not loaded", format!("{title}, {then}"), PartRole::Text);
    let title = div()
        .font_weight(FontWeight::MEDIUM)
        .text_color(palette.foreground())
        .child(title);
    let words = div()
        .relative()
        .flex()
        .flex_col()
        .gap(px(LINES_GAP))
        .child(title)
        .child(then)
        .readable(told);
    div()
        .size_full()
        .flex()
        .flex_col()
        .items_center()
        .justify_center()
        .text_center()
        .p(px(MESSAGE_PADDING))
        .text_size(text_size::of(MESSAGE_TEXT))
        .text_color(palette.muted_foreground())
        .child(words)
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
