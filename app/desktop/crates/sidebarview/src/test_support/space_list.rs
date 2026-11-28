use gpui::{Modifiers, MouseButton, VisualTestContext};

pub(crate) fn press(
    cx: &mut VisualTestContext,
    selector: &'static str,
) {
    let target = cx.debug_bounds(selector).expect(selector);
    cx.simulate_click(target.center(), Modifiers::none());
    cx.run_until_parked();
}

pub(crate) fn context_press(
    cx: &mut VisualTestContext,
    selector: &'static str,
) {
    let at = cx.debug_bounds(selector).expect(selector).center();
    cx.simulate_mouse_down(at, MouseButton::Right, Modifiers::none());
    cx.simulate_mouse_up(at, MouseButton::Right, Modifiers::none());
    cx.run_until_parked();
}

pub(crate) fn shown(cx: &mut VisualTestContext) -> (bool, bool) {
    let list = cx.debug_bounds("space-list").is_some();
    (list, cx.debug_bounds("sidebar-tree").is_some())
}
