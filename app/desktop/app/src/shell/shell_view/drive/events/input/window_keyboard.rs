use gpui::{App, Context, MouseDownEvent, MouseUpEvent, Window};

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

    pub(crate) fn on_gpui_activation(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if ui::WindowActivity::is_reported(window, cx) {
            return;
        }
        self.on_window_activation(window, cx);
    }

    pub(crate) fn on_reported_activation(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if ui::WindowActivity::has_just_changed(window, cx) {
            self.on_window_activation(window, cx);
        }
    }

    fn on_window_activation(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !ui::WindowActivity::of(window, cx) {
            self.cancel_swipe(cx);
            self.sidebar
                .update(cx, |sidebar, cx| sidebar.cancel_drag(window, cx));
        }
        self.notices
            .update(cx, |notices, cx| notices.follow_window(window, cx));
        self.take_main_seat(window, cx);
        self.return_keyboard(window, cx);
    }

    fn return_keyboard(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        if !ui::WindowActivity::of(window, cx) {
            return;
        }
        self.state.apply_keyboard();
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::shell::shell_view::drive::events::input::test_support::{
        Summon, click_on, open_under_it, page_holds_keys, press_into_the_page, summon,
        typed_into_search, with_a_page_typing,
    };

    use crate::shell::shell_view::test_support::{
        Opened, open_started_shell, own_keyboard_by_page, page_focuses, register_chat,
    };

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
    fn gpui_s_own_deactivation_leaves_the_keyboard_where_the_platform_reports_it(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        own_keyboard_by_page(&mut opened);
        opened.window.update(|window, cx| {
            ui::WindowActivity::gained(window.window_handle().window_id(), cx);
        });
        opened.window.run_until_parked();
        let before = page_focuses(&opened.mock);
        opened.window.deactivate_window();
        opened.window.run_until_parked();
        assert_eq!(
            page_focuses(&opened.mock),
            before,
            "another window took the keyboard; the page must not grab it back"
        );
    }

    const SUMMONS: [(&str, Summon); 4] = [
        ("pull", Summon::Pull),
        ("space button", Summon::SpaceButton),
        ("host button", Summon::HostButton),
        ("search key", Summon::SearchKey),
    ];

    #[gpui::test]
    fn every_opening_takes_the_keyboard_from_a_page_and_gives_it_back(cx: &mut TestAppContext) {
        for (name, how) in SUMMONS {
            let mut opened = with_a_page_typing(cx);
            assert!(page_holds_keys(&mut opened), "{name}: typing in the page");
            summon(&mut opened, how);
            assert!(!page_holds_keys(&mut opened), "{name}: handed off");
            assert!(typed_into_search(&mut opened), "{name}: typed");
            opened.window.simulate_keystrokes("escape escape");
            opened.window.run_until_parked();
            assert!(page_holds_keys(&mut opened), "{name}: given back");
        }
    }

    fn start_creating_a_space(opened: &mut Opened) {
        summon(opened, Summon::SpaceButton);
        click_on(opened, "overview-new");
    }

    #[gpui::test]
    fn the_create_space_form_keeps_the_keyboard_from_the_page_until_it_closes(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_a_page_typing(cx);
        start_creating_a_space(&mut opened);
        assert!(!page_holds_keys(&mut opened), "the form types");
        open_under_it(&mut opened);
        assert!(
            !page_holds_keys(&mut opened),
            "an open under it takes nothing"
        );
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(page_holds_keys(&mut opened), "given back");
    }

    #[gpui::test]
    fn a_page_pressed_beside_an_open_form_takes_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = with_a_page_typing(cx);
        start_creating_a_space(&mut opened);
        let before = opened.mock.calls().len();
        press_into_the_page(&mut opened);
        assert!(page_holds_keys(&mut opened));
        let handed = opened.mock.calls()[before..]
            .iter()
            .any(|call| matches!(call, webview::Call::FocusParent { .. }));
        assert!(!handed, "the pressed page is never taken from");
    }
}
