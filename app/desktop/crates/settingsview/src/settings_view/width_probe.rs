use gpui::{App, Entity, Focusable as _, IntoElement, Pixels, Styled as _, Window, canvas};

use crate::frame::PaneWidth;
use crate::settings_view::SettingsView;

impl SettingsView {
    pub(super) fn width_probe(view: Entity<Self>) -> impl IntoElement + use<> {
        canvas(
            move |bounds, window, cx: &mut App| remeasure(&view, bounds.size.width, (window, cx)),
            |_, (), _, _| {},
        )
        .absolute()
        .size_full()
    }
}

fn remeasure(
    view: &Entity<SettingsView>,
    pane: Pixels,
    (window, cx): (&mut Window, &mut App),
) {
    let width = PaneWidth::of(pane);
    if view.read(cx).width == width {
        return;
    }
    let search = view.read(cx).search.focus_handle(cx);
    view.update(cx, |view, _| view.width = width);
    if width == PaneWidth::Narrow && search.is_focused(window) {
        let rail = view.read(cx).focus.clone();
        window.focus(&rail, cx);
    }
    let view = view.clone();
    cx.defer(move |cx| view.update(cx, |_, cx| cx.notify()));
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::{inspect, open};

    #[gpui::test]
    fn turning_narrow_under_the_search_hands_the_keyboard_to_the_rail(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        harness
            .view
            .update_in(cx, |view, window, cx| view.focus(window, cx));
        cx.run_until_parked();
        cx.simulate_resize(gpui::size(gpui::px(500.0), gpui::px(900.0)));
        cx.run_until_parked();
        cx.simulate_keystrokes("down");
        let page = inspect(&harness, cx, |view| {
            view.state.page().map(|page| page.id().to_string())
        });
        assert_eq!(page.as_deref(), Some("editor"));
    }
}
