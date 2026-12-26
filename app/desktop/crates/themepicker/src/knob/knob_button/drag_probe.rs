use gpui::{
    App, Bounds, Context, DispatchPhase, IntoElement, MouseMoveEvent, Pixels, Styled as _,
    WeakEntity, Window, canvas,
};

type Measured<T> = fn(&mut T, Bounds<Pixels>);
type Moved<T> = fn(&mut T, &MouseMoveEvent, &mut Context<'_, T>);

pub(crate) fn drag_probe<T: 'static>(
    owner: WeakEntity<T>,
    measured: Measured<T>,
    moved: Moved<T>,
) -> impl IntoElement {
    let measuring = owner.clone();
    canvas(
        move |bounds, _, cx| {
            let _gone = measuring.update(cx, |owner, _| measured(owner, bounds));
        },
        move |_, (), window, _| listen(owner, moved, window),
    )
    .absolute()
    .inset_0()
}

fn listen<T: 'static>(
    owner: WeakEntity<T>,
    moved: Moved<T>,
    window: &mut Window,
) {
    window.on_mouse_event(move |event: &MouseMoveEvent, phase, _, cx| {
        forward((&owner, moved), event, phase, cx);
    });
}

fn forward<T: 'static>(
    to: (&WeakEntity<T>, Moved<T>),
    event: &MouseMoveEvent,
    phase: DispatchPhase,
    cx: &mut App,
) {
    if phase != DispatchPhase::Capture {
        return;
    }
    let (owner, moved) = to;
    let _gone = owner.update(cx, |owner, cx| moved(owner, event, cx));
}

#[cfg(test)]
mod tests {
    use gpui::{MouseButton, TestAppContext};

    use crate::test_support::{dots, open};

    #[gpui::test]
    fn a_drag_is_followed_beyond_the_control(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(1));
        let (from, outside) = (
            editor.center("theme-primary"),
            editor.in_field(-80.0, 171.0),
        );
        editor.press(from, MouseButton::Left);
        editor.drag_to(outside);
        assert_eq!(editor.primary(), Some((0.0, 171.0)), "followed");
    }
}
