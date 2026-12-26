use gpui::{
    App, InteractiveElement, IntoElement, ParentElement, StatefulInteractiveElement, Styled,
    Window, div, px,
};
use settings::Row;
use ui::{ClickTarget as _, Icon, IconName, Surface, Theme, Tooltip, radius};

use crate::frame::Frame;
use crate::frame::element_id;
use crate::interaction::Intent;

const BOX: f32 = 20.0;
const ICON: f32 = 16.0;

pub(crate) fn reset_button(
    frame: &Frame<'_>,
    row: &Row,
    window: &Window,
    cx: &App,
) -> impl IntoElement {
    let slot = div().flex_none().size(px(BOX));
    if !frame.state.resettable(row) {
        return slot.into_any_element();
    }
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let id = element_id("reset", row.key().as_str());
    let button = div()
        .id(id.clone())
        .flex()
        .items_center()
        .justify_center()
        .size(px(BOX))
        .rounded(radius::MD)
        .cursor_pointer()
        .hover(move |style| style.bg(palette.accent()))
        .click_target()
        .on_click(frame.sink.send(Intent::Reset(row.clone())))
        .child(
            Icon::new(IconName::ArrowCounterClockwise)
                .size(px(ICON))
                .color(palette.muted_foreground()),
        );
    slot.child(Tooltip::new(id, format!("Reset {}", row.label()), button))
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Key, Read as _, Value};

    use crate::interaction::Intent;
    use crate::test_support::{inspect, open, row, run};

    #[gpui::test]
    fn reset_writes_the_default_back_and_the_row_stops_being_resettable(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let target = row("sidebarFollowsFocus");
        assert!(!inspect(&harness, cx, |view| view
            .state
            .resettable(&target)));
        run(&harness, Intent::Toggle(target.clone()), cx);
        run(&harness, Intent::Reset(target.clone()), cx);
        assert_eq!(
            harness.backend.get(&Key::new("sidebarFollowsFocus")),
            Some(Value::Bool(true))
        );
        assert!(!inspect(&harness, cx, |view| view
            .state
            .resettable(&target)));
    }
}
