use gpui::{Context, MouseDownEvent, MouseUpEvent, Window};

use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn on_shell_pressed(
        &mut self,
        _: &MouseDownEvent,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) {
        self.state.keyboard.press();
        if let Err(error) = self.state.host().tell_pressed_outside() {
            tracing::warn!(%error, "a page was not told of a press outside it");
        }
    }

    pub(crate) fn on_shell_released(
        &mut self,
        _: &MouseUpEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.state.keyboard.is_pressed() {
            cx.defer_in(window, Self::settle_press);
        }
    }

    fn settle_press(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.root_focus(window).is_focused(window) {
            return self.state.keyboard.undo_press();
        }
        self.state.keyboard.release();
        self.sync(cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layoutview::LayoutEvent;

    use super::super::tests::{
        OpensNative, a_code_editor, centre, chat_typing_beside, click_on, laid_out, open_under_it,
        page_holds_keys, press_pane, with_a_page_typing,
    };
    use crate::shell::shell_view::tests::Opened;

    fn a_terminal(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
        });
    }

    fn rests_on_shell(opened: &mut Opened) -> bool {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, _| {
            shell.focus.is_focused(window)
        })
    }

    #[gpui::test]
    fn a_native_editor_or_terminal_pressed_beside_a_typing_page_keeps_the_keyboard(
        cx: &mut TestAppContext
    ) {
        let cases: [(&str, OpensNative); 2] = [("editor", a_code_editor), ("terminal", a_terminal)];
        for (name, open_native) in cases {
            let (mut opened, native) = chat_typing_beside(cx, open_native);
            assert!(page_holds_keys(&mut opened), "{name}: typing in the chat");
            press_pane(&mut opened, &native);
            assert!(!page_holds_keys(&mut opened), "{name}: pressed");
            assert!(!rests_on_shell(&mut opened), "{name}: it has GPUI focus");
            open_under_it(&mut opened);
            assert!(!page_holds_keys(&mut opened), "{name}: kept");
        }
    }

    fn focus_parents(opened: &Opened) -> usize {
        let calls = opened.mock.calls();
        let handed = |call: &&webview::Call| matches!(call, webview::Call::FocusParent { .. });
        calls.iter().filter(handed).count()
    }

    fn told_of_presses(opened: &Opened) -> usize {
        let calls = opened.mock.calls();
        let told = |call: &&webview::Call| matches!(call, webview::Call::Eval { script, .. } if script.contains("shell.pressed"));
        calls.iter().filter(told).count()
    }

    #[gpui::test]
    fn a_press_outside_the_page_tells_it_so_without_taking_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = with_a_page_typing(cx);
        let before = told_of_presses(&opened);
        click_on(&mut opened, "sidebar-footer");
        assert!(told_of_presses(&opened) > before, "told");
        assert!(page_holds_keys(&mut opened), "still typing there");
    }

    #[gpui::test]
    fn a_press_on_blank_shell_space_or_one_that_selects_a_pane_never_takes_the_keyboard(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_a_page_typing(cx);
        let at = centre(&mut opened, "sidebar-footer");
        let before = focus_parents(&opened);
        opened
            .window
            .simulate_mouse_down(at, gpui::MouseButton::Left, gpui::Modifiers::none());
        opened.window.run_until_parked();
        assert!(page_holds_keys(&mut opened), "held down");
        let pane = opened.pane.clone();
        laid_out(&mut opened, &LayoutEvent::TabSelected { pane });
        opened
            .window
            .simulate_mouse_up(at, gpui::MouseButton::Left, gpui::Modifiers::none());
        opened.window.run_until_parked();
        assert!(page_holds_keys(&mut opened), "selected");
        assert_eq!(focus_parents(&opened), before, "never taken from the page");
        click_on(&mut opened, "sidebar-footer");
        assert!(page_holds_keys(&mut opened), "a blank press leaves it");
        assert_eq!(focus_parents(&opened), before, "never taken by blank space");
    }
}
