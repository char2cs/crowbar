use gpui::{Modifiers, MouseButton, VisualTestContext};

pub(crate) fn press(
    cx: &mut VisualTestContext,
    selector: &'static str,
) {
    let target = cx.debug_bounds(selector).expect(selector);
    cx.simulate_click(target.center(), Modifiers::none());
    cx.run_until_parked();
}

pub(crate) fn hover(
    cx: &mut VisualTestContext,
    selector: &'static str,
) {
    cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    let at = cx.debug_bounds(selector).expect(selector).center();
    for nudge in [0.0, 1.0] {
        let to = gpui::point(at.x + gpui::px(nudge), at.y);
        cx.simulate_mouse_move(to, None, Modifiers::none());
        cx.run_until_parked();
    }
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
