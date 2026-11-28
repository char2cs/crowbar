use gpui::{Div, InteractiveElement as _, KeyBinding, actions};

use crate::screen::pages::shortcuts::capture;

actions!(settings_view, [FocusNext, FocusPrevious]);

const CONTEXT: &str = "SettingsView";

#[must_use]
pub fn bindings() -> Vec<KeyBinding> {
    let mut bindings = vec![
        KeyBinding::new("tab", FocusNext, Some(CONTEXT)),
        KeyBinding::new("shift-tab", FocusPrevious, Some(CONTEXT)),
    ];
    bindings.extend(capture::bindings());
    bindings
}

pub(crate) fn walking(view: Div) -> Div {
    view.key_context(CONTEXT)
        .on_action(|_: &FocusNext, window, cx| window.focus_next(cx))
        .on_action(|_: &FocusPrevious, window, cx| window.focus_prev(cx))
}

#[cfg(test)]
mod tests {
    use gpui::{Focusable as _, TestAppContext, VisualTestContext};

    use crate::test_support::{Harness, open};

    fn search_focused(
        harness: &Harness,
        cx: &mut VisualTestContext,
    ) -> bool {
        harness.view.update_in(cx, |view, window, cx| {
            view.search.focus_handle(cx).is_focused(window)
        })
    }

    #[gpui::test]
    fn tab_leaves_the_search_and_shift_tab_comes_back(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        harness
            .view
            .update_in(cx, |view, window, cx| view.focus(window, cx));
        cx.run_until_parked();
        cx.simulate_keystrokes("tab");
        assert!(!search_focused(&harness, cx));
        cx.simulate_keystrokes("shift-tab");
        assert!(search_focused(&harness, cx));
    }
}
