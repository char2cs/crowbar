use gpui::{App, Entity, TouchDragEvent, TouchPhase, Window};
use gpui_kit::component::input::EditorState;

use crate::code_page::handles::grip::Grip;

type Held = (Vec<Grip>, Entity<EditorState>);

pub(super) fn listen(
    held: Held,
    window: &mut Window,
) {
    window.on_mouse_event(move |event: &TouchDragEvent, phase, window, cx| {
        hear(&held, phase.bubble().then_some(event), window, cx);
    });
}

fn hear(
    held: &Held,
    heard: Option<&TouchDragEvent>,
    window: &mut Window,
    cx: &mut App,
) {
    match heard {
        Some(event) if event.phase == TouchPhase::Started => begin(held, event, window, cx),
        Some(event) => follow(&held.1, event, cx),
        None => {},
    }
}

fn follow(
    state: &Entity<EditorState>,
    event: &TouchDragEvent,
    cx: &mut App,
) {
    let shown = state.read(cx).touch_selection();
    if shown.and_then(|shown| shown.dragging()).is_none() {
        return;
    }
    cx.stop_propagation();
    state.update(cx, |state, cx| match event.phase {
        TouchPhase::Moved => state.update_edge_drag(event.position, cx),
        _ => state.end_edge_drag(cx),
    });
}

fn begin(
    held: &Held,
    event: &TouchDragEvent,
    window: &mut Window,
    cx: &mut App,
) {
    let (grips, state) = held;
    let under = grips.iter().find(|grip| grip.holds(event.position));
    let Some(grip) = under.filter(|_| !window.default_prevented()) else {
        return;
    };
    window.prevent_default();
    cx.stop_propagation();
    state.update(cx, |state, cx| {
        state.begin_edge_drag(grip.edge, event.position, cx);
    });
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_end_of_a_selection_follows_the_finger(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("words.txt", "one two three");
        screen.open_path("words.txt");
        screen.hold_word("one");
        screen.drag_from_below(4.0, "three");
        let selected = screen.selected_text();
        assert!(selected.starts_with("one two"), "{selected:?}");
    }
}
