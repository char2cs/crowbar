use gpui::{
    AnyElement, Context, ElementId, Entity, FontWeight, InteractiveElement, IntoElement,
    MouseButton, ParentElement, StatefulInteractiveElement, Styled, Window, div, px,
};
use ui::{ClickTarget as _, Icon, IconName, Surface, TextInput, Theme};

use crate::sidebar::{ICON_LARGE, ICON_SMALL, Sidebar};

const HEIGHT: f32 = 34.0;
const PADDING_LEFT: f32 = 8.0;
const PADDING_RIGHT: f32 = 6.0;
const RADIUS: f32 = 10.0;
const GAP: f32 = 6.0;
const CLEAR: f32 = 28.0;
const CLEAR_RADIUS: f32 = 8.0;

impl Sidebar {
    pub(crate) fn search_field(
        query: &Entity<TextInput>,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let clear = (!query.read(cx).text().is_empty()).then(|| Self::clear_button(window, cx));
        let focused = query.clone();
        let text = div()
            .flex_1()
            .min_w_0()
            .font_weight(FontWeight::MEDIUM)
            .child(query.clone());
        div()
            .id("space-search")
            .debug_selector(|| "space-search".into())
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(px(HEIGHT))
            .pl(px(PADDING_LEFT))
            .pr(px(PADDING_RIGHT))
            .rounded(px(RADIUS))
            .bg(palette.sidebar_element_hover())
            .on_mouse_down(MouseButton::Left, move |_, window, cx| {
                window.prevent_default();
                focused.update(cx, |query, cx| query.focus(window, cx));
            })
            .on_key_down(cx.listener(Self::walk_hits))
            .child(Icon::new(IconName::MagnifyingGlass).size(ICON_LARGE))
            .child(text)
            .children(clear)
            .click_target()
            .into_any_element()
    }

    fn clear_button(
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let soft = palette.sidebar_element_hover();
        div()
            .id(ElementId::from("space-search-clear"))
            .debug_selector(|| "space-search-clear".into())
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .size(px(CLEAR))
            .rounded(px(CLEAR_RADIUS))
            .cursor_pointer()
            .hover(move |style| style.bg(soft))
            .child(Icon::new(IconName::X).size(ICON_SMALL))
            .on_click(cx.listener(|this, _, _, cx| this.clear_query(cx)))
            .click_target()
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, VisualTestContext};

    use crate::test_support::prelude::*;
    use crate::test_support::press;

    fn search(
        cx: &mut VisualTestContext,
        query: &str,
    ) {
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input(query);
        cx.run_until_parked();
    }

    fn listed(cx: &mut VisualTestContext) -> (bool, bool) {
        let spaces = cx.debug_bounds("space-row-inv").is_some();
        (spaces, cx.debug_bounds("space-hit-chat").is_some())
    }

    #[gpui::test]
    fn clicking_the_magnifier_types_into_the_field(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        press(cx, "space-button");
        let field = cx.debug_bounds("space-search").expect("the field");
        let magnifier = point(field.left() + px(20.0), field.center().y);
        cx.simulate_click(magnifier, Modifiers::none());
        cx.run_until_parked();
        cx.simulate_input("chat");
        cx.run_until_parked();
        assert_eq!(listed(cx), (false, true));
    }

    #[gpui::test]
    fn the_clear_button_shows_with_a_query_and_empties_it(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        press(cx, "space-button");
        assert!(cx.debug_bounds("space-search-clear").is_none());
        press(cx, "space-search");
        cx.simulate_input("chat");
        cx.run_until_parked();
        press(cx, "space-search-clear");
        assert_eq!(listed(cx), (true, false));
        cx.simulate_input("chat");
        cx.run_until_parked();
        assert_eq!(listed(cx), (false, true), "the field keeps the keyboard");
    }

    #[gpui::test]
    fn opening_the_list_again_starts_with_an_empty_query(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        search(cx, "chat");
        press(cx, "space-button");
        press(cx, "space-button");
        assert_eq!(listed(cx), (true, false));
    }
}
