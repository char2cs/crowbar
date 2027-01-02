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
const CROSS_REACH: f32 = 28.0;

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
        .child(touch_wash(palette.accent(), px(CROSS_REACH / 2.0)))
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
        .size(px(CROSS_REACH))
        .mr(px((CROSS - CROSS_REACH) / 2.0))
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
    use gpui::TestAppContext;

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
}
