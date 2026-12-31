use std::cell::RefCell;
use std::rc::Rc;

use gpui::{App, Global, VisualTestContext};

use crate::{Keyboard, KeyboardNews};

#[derive(Clone, Default)]
struct KeyboardLog(Rc<RefCell<Vec<KeyboardNews>>>);

impl Global for KeyboardLog {}

pub fn keyboard_news(window: &mut VisualTestContext) -> Vec<KeyboardNews> {
    window.run_until_parked();
    window.update(|_, cx| heard(cx).0.take())
}

fn heard(cx: &mut App) -> KeyboardLog {
    if let Some(log) = cx.try_global::<KeyboardLog>() {
        return log.clone();
    }
    let log = KeyboardLog::default();
    cx.set_global(log.clone());
    cx.set_global(listening(log.clone()));
    log
}

fn listening(log: KeyboardLog) -> Keyboard {
    Keyboard::told_by(move |news, field, window| {
        let heard = field.is_focused(window).then_some(news);
        log.0.borrow_mut().extend(heard);
    })
}

#[cfg(test)]
mod tests {
    use gpui::{Focusable as _, TestAppContext};

    use super::*;
    use crate::TextInput;

    #[gpui::test]
    fn only_the_field_that_is_typed_in_is_heard(cx: &mut TestAppContext) {
        cx.update(|cx| crate::init(cx).expect("ui installs"));
        let (input, cx) = cx.add_window_view(|_, cx| TextInput::new("", cx));
        assert_eq!(keyboard_news(cx), []);
        input.update(cx, |input, cx| input.set_text("a", cx));
        assert_eq!(keyboard_news(cx), [], "nobody types here");
        cx.update(|window, cx| window.focus(&input.focus_handle(cx), cx));
        input.update(cx, |input, cx| input.set_text("b", cx));
        assert_eq!(keyboard_news(cx), [KeyboardNews::Text]);
    }
}
