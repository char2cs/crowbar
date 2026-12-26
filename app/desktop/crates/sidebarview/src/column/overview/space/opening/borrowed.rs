use gpui::{App, FocusHandle, Window};

#[derive(Debug)]
pub(crate) struct Borrowed {
    from: Option<FocusHandle>,
}

impl Borrowed {
    pub(crate) fn now(
        window: &Window,
        cx: &App,
    ) -> Self {
        Self {
            from: window.focused(cx),
        }
    }

    pub(crate) fn give_back(
        self,
        window: &mut Window,
        cx: &mut App,
    ) {
        match self.from {
            Some(handle) => handle.focus(window, cx),
            None => window.blur(cx),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn it_returns_the_keyboard_to_where_it_was_or_to_nowhere(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        cx.update(|window, cx| {
            let (first, second) = (cx.focus_handle(), cx.focus_handle());
            window.blur(cx);
            let nowhere = Borrowed::now(window, cx);
            first.focus(window, cx);
            let there = Borrowed::now(window, cx);
            second.focus(window, cx);
            there.give_back(window, cx);
            assert_eq!(window.focused(cx), Some(first));
            nowhere.give_back(window, cx);
            assert_eq!(window.focused(cx), None);
        });
    }
}
