use gpui::{App, Keystroke, Subscription, WeakEntity, Window, WindowId};

use crate::display::floating::portal::cover::Cover;

const ESCAPE: &str = "escape";

pub(super) fn dismisses(
    cover: WeakEntity<Cover>,
    own: WindowId,
    cx: &mut App,
) -> Subscription {
    cx.intercept_keystrokes(move |event, window, cx| {
        let ours = window.window_handle().window_id() == own;
        let heard = (ours && is_escape(&event.keystroke)).then_some(&cover);
        dismiss(heard, window, cx);
    })
}

fn dismiss(
    heard: Option<&WeakEntity<Cover>>,
    window: &mut Window,
    cx: &mut App,
) {
    let cover = heard.and_then(WeakEntity::upgrade);
    let Some(away) = cover.and_then(|it| it.read(cx).topmost_away()) else {
        return;
    };
    cx.stop_propagation();
    away(window, cx);
}

fn is_escape(keystroke: &Keystroke) -> bool {
    keystroke.key == ESCAPE && !keystroke.modifiers.modified()
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{ParentElement as _, TestAppContext, div};

    use crate::testing::test_support::probe::open;

    #[gpui::test]
    fn escape_dismisses_what_a_press_outside_would_and_a_modified_escape_does_not(
        cx: &mut TestAppContext
    ) {
        let dismissed = Rc::new(Cell::new(0));
        let count = Rc::clone(&dismissed);
        let window = open(cx, move |_, _| {
            let count = Rc::clone(&count);
            let away = move |_: &mut gpui::Window, _: &mut gpui::App| count.set(count.get() + 1);
            div().child(crate::click_away("away", away))
        });
        window.simulate_keystrokes("shift-escape");
        assert_eq!(dismissed.get(), 0);
        window.simulate_keystrokes("escape");
        assert_eq!(dismissed.get(), 1);
    }
}
