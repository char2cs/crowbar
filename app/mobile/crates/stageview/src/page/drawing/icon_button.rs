use gpui::{
    App, Div, InteractiveElement as _, ParentElement as _, Stateful, Styled as _, Window, div, px,
};
use stage::Page;
use ui::{ClickTarget as _, Icon, PartRole, Readable as _, Surface, Theme, touch_wash};

use crate::page::header::header_button::HeaderButton;
use crate::page::part::part;

const REACH: f32 = 44.0;
const GLYPH: f32 = 22.0;

pub(crate) fn icon_button(
    page: Page,
    button: &HeaderButton,
    window: &Window,
    cx: &App,
) -> Stateful<Div> {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let id = part(button.id, page);
    let selector = id.clone();
    div()
        .id(id.clone())
        .debug_selector(move || selector.to_string())
        .relative()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(REACH))
        .rounded_full()
        .click_target()
        .child(touch_wash(palette.accent(), px(REACH / 2.0)))
        .child(Icon::new(button.icon).size(px(GLYPH)))
        .readable((id, button.label.clone(), PartRole::Button), cx)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::opened::open;

    #[gpui::test]
    fn a_button_is_large_enough_for_a_finger(cx: &mut TestAppContext) {
        for (page, button) in [(Page::Code, "back-code"), (Page::Thread, "back-thread")] {
            let mut opened = open(cx, (page, px(402.0)));
            let size = opened.bounds(button).size;
            assert_eq!([size.width, size.height], [px(REACH); 2], "{button}");
        }
    }
}
