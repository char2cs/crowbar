mod keyboard_news;
mod telling;

use std::rc::Rc;

use gpui::{FocusHandle, Global, Window};
pub use keyboard_news::KeyboardNews;
pub(crate) use telling::tell_keyboard;
pub use telling::tell_when_done;

type Tell = dyn Fn(KeyboardNews, &FocusHandle, &mut Window);

#[derive(Clone)]
pub struct Keyboard(Rc<Tell>);

impl Global for Keyboard {}

crate::foundation::opaque_debug!(Keyboard);

impl Default for Keyboard {
    fn default() -> Self {
        Self::told_by(tell_platform)
    }
}

impl Keyboard {
    pub fn told_by(tell: impl Fn(KeyboardNews, &FocusHandle, &mut Window) + 'static) -> Self {
        Self(Rc::new(tell))
    }

    fn tell(
        &self,
        news: KeyboardNews,
        field: &FocusHandle,
        window: &mut Window,
    ) {
        (self.0)(news, field, window);
    }
}

fn tell_platform(
    news: KeyboardNews,
    field: &FocusHandle,
    window: &mut Window,
) {
    match news {
        KeyboardNews::Text => window.notify_text_input_changed(field),
        KeyboardNews::Selection => window.notify_text_selection_changed(field),
        KeyboardNews::Wanted => window.request_virtual_keyboard(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Focusable as _, TestAppContext};

    use super::*;
    use crate::control::editor::test_support::field::field;

    #[gpui::test]
    fn the_platform_is_told_when_nobody_else_listens(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        cx.update(|window, cx| {
            let focus = input.focus_handle(cx);
            let platform = Keyboard::default();
            platform.tell(KeyboardNews::Text, &focus, window);
            platform.tell(KeyboardNews::Selection, &focus, window);
            platform.tell(KeyboardNews::Wanted, &focus, window);
            assert!(focus.is_focused(window), "the focus stays where it was");
        });
    }
}
