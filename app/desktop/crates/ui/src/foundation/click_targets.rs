use std::collections::HashMap;

use gpui::{
    App, Bounds, Canvas, ElementId, Global, Pixels, Point, SharedString, Styled as _, Window,
    canvas,
};

#[derive(Debug, Default)]
pub struct ClickTargets {
    bounds: HashMap<ElementId, Bounds<Pixels>>,
}

impl Global for ClickTargets {}

impl ClickTargets {
    pub fn find(
        target: &str,
        window: &mut Window,
        cx: &mut App,
    ) -> Option<Point<Pixels>> {
        cx.default_global::<Self>().bounds.clear();
        window.refresh();
        window.draw(cx).clear(cx);
        let id = ElementId::Name(SharedString::from(target.to_owned()));
        let found = cx.global::<Self>().bounds.get(&id)?;
        Some(found.center())
    }

    pub(crate) fn tracker(id: &ElementId) -> Canvas<()> {
        let id = id.clone();
        canvas(
            move |bounds, _, cx| {
                cx.default_global::<Self>().bounds.insert(id, bounds);
            },
            |_, (), _, _| {},
        )
        .absolute()
        .size_full()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, point, px};

    use super::*;
    use crate::control::Button;
    use crate::test_support::probe::open;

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
}
