use std::collections::HashMap;

use gpui::{App, Bounds, Canvas, ElementId, Global, Pixels, Point, Styled as _, Window, canvas};

#[derive(Debug, Default)]
pub struct ClickTargets {
    bounds: HashMap<String, Bounds<Pixels>>,
}

impl Global for ClickTargets {}

impl ClickTargets {
    pub fn find(
        target: &str,
        window: &mut Window,
        cx: &mut App,
    ) -> Option<Point<Pixels>> {
        Self::drawn(window, cx);
        let found = cx.global::<Self>().bounds.get(target)?;
        Some(found.center())
    }

    pub fn listed(
        window: &mut Window,
        cx: &mut App,
    ) -> Vec<String> {
        Self::drawn(window, cx);
        let mut ids: Vec<String> = cx.global::<Self>().bounds.keys().cloned().collect();
        ids.sort();
        ids
    }

    fn drawn(
        window: &mut Window,
        cx: &mut App,
    ) {
        cx.default_global::<Self>().bounds.clear();
        window.refresh();
        window.draw(cx).clear(cx);
    }

    pub(crate) fn tracker(id: &ElementId) -> Canvas<()> {
        let id = id.to_string();
        canvas(
            move |bounds, _, cx| {
                cx.default_global::<Self>()
                    .bounds
                    .insert(id.clone(), bounds);
            },
            |_, (), _, _| {},
        )
        .absolute()
        .top_0()
        .left_0()
        .size_full()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        InteractiveElement as _, Modifiers, ParentElement as _, TestAppContext, div, point, px,
    };

    use super::*;
    use crate::control::{Button, IconButton, Switch};
    use crate::foundation::{ClickTarget as _, IconName};
    use crate::testing::test_support::probe::open;

    #[gpui::test]
    fn a_button_is_found_by_its_id_at_the_centre_of_its_bounds(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| Button::new("go", "Go"));
        let found = cx.update(|window, cx| ClickTargets::find("go", window, cx));
        let at = found.expect("rendered");
        assert!(at.x > px(0.0) && at.y > px(0.0), "{at:?}");
        let missing = cx.update(|window, cx| ClickTargets::find("missing", window, cx));
        assert_eq!(missing, None);
    }

    #[gpui::test]
    fn the_rendered_ids_are_listed_in_order(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| {
            div()
                .flex()
                .child(Button::new("go", "Go"))
                .child(IconButton::new("close", IconName::X))
        });
        let listed = cx.update(ClickTargets::listed);
        assert_eq!(listed, ["close", "go"]);
    }

    #[gpui::test]
    fn the_found_point_presses_the_button(cx: &mut TestAppContext) {
        let pressed = std::rc::Rc::new(std::cell::Cell::new(false));
        let sink = std::rc::Rc::clone(&pressed);
        let cx = open(cx, move |_, _| {
            let sink = std::rc::Rc::clone(&sink);
            Button::new("go", "Go").on_click(move |_, _, _| sink.set(true))
        });
        let at = cx
            .update(|window, cx| ClickTargets::find("go", window, cx))
            .expect("rendered");
        cx.simulate_click(point(at.x, at.y), Modifiers::none());
        assert!(pressed.get());
    }

    #[gpui::test]
    fn every_interactive_element_with_an_id_is_found_by_it(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| {
            div()
                .flex()
                .child(IconButton::new("close", IconName::X))
                .child(Switch::new("flag", false))
                .child(div().id("row").size(px(20.0)).click_target())
                .child(div().size(px(20.0)).click_target())
        });
        for target in ["close", "flag", "row"] {
            let found = cx.update(|window, cx| ClickTargets::find(target, window, cx));
            assert!(found.is_some(), "{target}");
        }
    }

    #[gpui::test]
    fn a_target_with_padding_and_a_child_is_found_at_its_own_centre(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| {
            let child = div().size(px(40.0));
            let row = div().id("row").w(px(100.0)).h(px(80.0)).p(px(20.0));
            div().child(row.child(child).click_target())
        });
        let found = cx.update(|window, cx| ClickTargets::find("row", window, cx));
        assert_eq!(found, Some(point(px(50.0), px(40.0))));
    }
}
