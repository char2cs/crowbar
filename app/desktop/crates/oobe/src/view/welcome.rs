use gpui::{Context, Div, ParentElement as _, Pixels, Styled as _, div, px};
use ui::{StageAction, Theme, Wordmark};

use super::View;
use crate::look::{HEADING_LINES, WELCOME_LABEL, mark_color};

const GAP: Pixels = px(30.0);
const MARK_WIDTH: Pixels = px(132.0);
const HEADING_SIZE: Pixels = px(64.0);
const HEADING_LINE: Pixels = px(69.12);

fn heading(family: &'static str) -> Div {
    let line = |text: &'static str| div().whitespace_nowrap().child(text);
    div()
        .flex()
        .flex_col()
        .items_center()
        .font_family(family)
        .text_size(HEADING_SIZE)
        .line_height(HEADING_LINE)
        .children(HEADING_LINES.map(line))
}

impl View {
    pub(super) fn welcome(cx: &mut Context<'_, Self>) -> Div {
        let me = cx.entity();
        let start = StageAction::primary("oobe-start", WELCOME_LABEL)
            .on_press(move |_, cx| me.update(cx, View::advance));
        let theme = Theme::of(cx);
        div()
            .flex()
            .flex_col()
            .items_center()
            .gap(GAP)
            .child(Wordmark::new(MARK_WIDTH).color(mark_color(theme.appearance())))
            .child(heading(theme.heading_family()))
            .child(start)
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;

    use crate::screen::Screen;
    use crate::test_support::FakeCheck;
    use crate::view::tests::{open, press, screen_of};

    #[gpui::test]
    fn the_welcome_button_leads_to_the_system_check(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open(cx, Screen::Welcome, &check);
        press(cx, "oobe-start");
        assert_eq!(screen_of(&view, cx), Screen::SystemCheck);
        assert_eq!(cx.debug_bounds("stage-back"), None, "no way back");
    }
}
