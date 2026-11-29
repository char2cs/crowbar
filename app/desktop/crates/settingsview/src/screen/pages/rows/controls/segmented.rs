mod segment;

use gpui::{IntoElement, ParentElement as _, Pixels, Styled as _, div, px};
use settings::Row;
use ui::{Pose, Surface, Theme};

use crate::frame::Frame;
use crate::intent::Intent;
use crate::screen::pages::rows::controls::segmented::segment::Segment;

const INSET: Pixels = px(2.0);
const CORNER: Pixels = px(9.0);
const GAP: Pixels = px(1.0);

pub(super) fn segmented_control(
    frame: &Frame<'_>,
    row: &Row,
    theme: &Theme,
) -> impl IntoElement {
    let selected = frame.state.selected_index(row);
    let segments = frame
        .state
        .choices(row)
        .into_iter()
        .enumerate()
        .map(|(index, choice)| {
            let name = format!("segment-{}-{}", row.key().as_str(), choice.label());
            let choose = frame.sink.send(Intent::Choose(row.clone(), index));
            Segment::new(name, choice.label(), choose).posed(Pose::from(selected == Some(index)))
        });
    div()
        .flex()
        .flex_wrap()
        .max_w_full()
        .gap(GAP)
        .p(INSET)
        .rounded(CORNER)
        .bg(theme.palette(Surface::Window).muted())
        .children(segments)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Key, Read as _, Value};

    use crate::test_support::open;

    #[gpui::test]
    fn sidebar_position_is_chosen_from_two_segments(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "general");
        assert!(cx.debug_bounds("segment-sidebarPosition-Left").is_some());
        let right = cx.debug_bounds("segment-sidebarPosition-Right").unwrap();
        cx.simulate_click(right.center(), gpui::Modifiers::none());
        cx.run_until_parked();
        assert_eq!(
            harness.backend.get(&Key::new("sidebarPosition")),
            Some(Value::Text("right".to_owned()))
        );
    }
}
