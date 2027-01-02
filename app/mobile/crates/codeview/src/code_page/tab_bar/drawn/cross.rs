use gpui::{
    AnyElement, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    SharedString, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ui::{
    ClickTarget as _, Icon, IconName, PartRole, ReadPart, Readable as _, Surface, Theme, touch_wash,
};

use crate::code_page::CodePage;
use crate::workspace::tab::bar_tab::BarTab;
use crate::workspace::tab::shown::Shown;

const CROSS: f32 = 14.0;
const REACH: f32 = 44.0;
const EDGE: f32 = 14.0;

pub(super) fn cross(
    (id, tab): (SharedString, &BarTab),
    window: &Window,
    cx: &Context<'_, CodePage>,
) -> AnyElement {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let words = format!("Close {}", tab.look.label);
    let what = tab.what.clone();
    cross_look()
        .id(id.clone())
        .rounded_full()
        .click_target()
        .child(touch_wash(palette.accent(), px(REACH / 2.0)))
        .readable(ReadPart::new(id, words, PartRole::Button))
        .on_click(cx.listener(move |page, _, _, cx| {
            cx.stop_propagation();
            close(page, &what, cx);
        }))
        .into_any_element()
}

pub(super) fn cross_look() -> Div {
    div()
        .relative()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(REACH))
        .mr(px(-EDGE))
        .child(Icon::new(IconName::X).size(px(CROSS)))
}

fn close(
    page: &CodePage,
    what: &Shown,
    cx: &mut Context<'_, CodePage>,
) {
    page.tell(cx, |workspace, cx| match what {
        Shown::Tab(pane) => workspace.close(pane, cx),
        Shown::NewTab => workspace.close_new_tab(cx),
    });
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, point};

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn only_the_shown_tab_has_a_cross(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for name in ["a.rs", "b.rs"] {
            screen.open_file(name);
        }
        assert!(screen.is_seen("close b.rs"));
        assert!(!screen.is_seen("close a.rs"));
    }

    #[gpui::test]
    fn a_finger_has_room_for_the_cross_beside_the_name(cx: &mut TestAppContext) {
        const WIDEST: f32 = 175.0;
        const SPACE: f32 = 9.0;
        let mut screen = Screen::open(cx);
        for nth in 0..9 {
            screen.open_file(&format!("file-{nth}.rs"));
        }
        screen.show_tab("file-4.rs");
        screen.come_to_rest();
        let tab = screen.frame_of("tab file-4.rs");
        let cross = screen.frame_of("close file-4.rs");
        assert!(tab.width <= WIDEST, "{tab:?}");
        assert!(cross.width >= 44.0 && cross.height >= 44.0, "{cross:?}");
        assert!(cross.x + cross.width <= tab.x + tab.width, "{cross:?}");
        let click = |x: f32, screen: &mut Screen<'_>| {
            let at = point(px(x), px(cross.y + cross.height / 2.0));
            screen.cx.simulate_click(at, Modifiers::none());
            screen.come_to_rest();
        };
        click(cross.x - SPACE, &mut screen);
        assert!(screen.is_seen("tab file-4.rs"));
        click(cross.x + 1.0, &mut screen);
        assert!(!screen.is_seen("tab file-4.rs"));
    }
}
