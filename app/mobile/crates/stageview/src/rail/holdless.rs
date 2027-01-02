use gpui::{
    App, Bounds, DispatchPhase, IntoElement, LongPressEvent, Pixels, Styled as _, TouchPhase,
    Window, canvas,
};

pub(super) fn holdless() -> impl IntoElement {
    canvas(|_, _, _| {}, |bounds, (), window, _| listen(bounds, window))
        .absolute()
        .inset_0()
}

fn listen(
    bounds: Bounds<Pixels>,
    window: &mut Window,
) {
    let seen = bounds.intersect(&window.content_mask().bounds);
    window.on_mouse_event(move |held: &LongPressEvent, phase, window, cx| {
        claim((held, phase), seen, window, cx);
    });
}

fn claim(
    event: (&LongPressEvent, DispatchPhase),
    seen: Bounds<Pixels>,
    window: &mut Window,
    cx: &mut App,
) {
    let (held, phase) = event;
    let begins = phase.bubble() && held.phase == TouchPhase::Started;
    if !begins || !seen.contains(&held.start_position) {
        return;
    }
    window.prevent_default();
    cx.stop_propagation();
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use stage::Page;

    use crate::test_support::opened::open;

    #[gpui::test]
    fn a_host_that_is_held_is_not_pressed(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(402.0)));
        opened.settle(|view, window, cx| view.open_strip(window, cx));
        for (time, heard) in [(Duration::from_millis(50), 1), (Duration::from_secs(1), 0)] {
            opened.hold("studio", time);
            assert_eq!(opened.heard().len(), heard, "{time:?}");
        }
    }
}
