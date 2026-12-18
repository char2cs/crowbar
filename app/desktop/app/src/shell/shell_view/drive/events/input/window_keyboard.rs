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
        if self.focus.is_focused(window) {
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

    pub(crate) fn on_window_activation(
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
        self.return_keyboard(window, cx);
    }

    fn return_keyboard(
        &self,
        window: &Window,
        cx: &App,
    ) {
        if !ui::WindowActivity::of(window, cx) {
            return;
        }
        self.state.apply_keyboard();
    }
}

mod native;

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use gpui::{Pixels, Point, ScrollDelta, ScrollEvent, TouchPhase, point, px};
    use keymap::ContextualCommand;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes;

    use crate::shell::shell_view::test_support::shown_and_focused;
    use crate::shell::shell_view::test_support::{
        Opened, open_started_shell, own_keyboard_by_page, page_focuses, register_chat,
    };

    fn is_terminal(
        layout: &layout::Layout,
        pane: &protocol::PaneId,
    ) -> bool {
        let kind = layout.pane(pane).map(|instance| instance.type_id.as_str());
        kind == Some(core_panes::TERMINAL)
    }

    pub(super) fn terminals(shell: &ShellView) -> Vec<protocol::PaneId> {
        let layout = shell.state.layout();
        let tab = shell
            .state
            .showing()
            .map_or_else(Vec::new, layout::Tab::pane_ids);
        tab.into_iter()
            .filter(|pane| is_terminal(layout, pane))
            .collect()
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

    #[derive(Clone, Copy)]
    pub(super) enum Summon {
        Pull,
        SpaceButton,
        HostButton,
        SearchKey,
    }

    const SUMMONS: [(&str, Summon); 4] = [
        ("pull", Summon::Pull),
        ("space button", Summon::SpaceButton),
        ("host button", Summon::HostButton),
        ("search key", Summon::SearchKey),
    ];

    pub(super) fn with_a_page_typing(cx: &mut TestAppContext) -> Opened {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&["p1"]);
            shell.data.sync_projects();
            shell.on_data_changed(cx);
        });
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        own_keyboard_by_page(&mut opened);
        opened
    }

    pub(super) fn page_holds_keys(opened: &mut Opened) -> bool {
        let pane = opened.pane.clone();
        shown_and_focused(opened, &pane).1
    }

    pub(super) fn centre(
        opened: &mut Opened,
        control: &'static str,
    ) -> Point<Pixels> {
        let bounds = opened.window.debug_bounds(control).expect(control);
        bounds.center()
    }

    fn scroll(
        opened: &mut Opened,
        at: Point<Pixels>,
        (touch_phase, down): (TouchPhase, f32),
    ) {
        opened.window.simulate_event(ScrollEvent {
            position: at,
            delta: ScrollDelta::Pixels(point(px(0.0), px(down))),
            touch_phase,
            ..ScrollEvent::default()
        });
        opened.window.run_until_parked();
    }

    pub(super) fn summon(
        opened: &mut Opened,
        how: Summon,
    ) {
        match how {
            Summon::Pull => {
                let at = centre(opened, "sidebar-header") + point(px(0.0), px(200.0));
                scroll(opened, at, (TouchPhase::Started, 0.0));
                scroll(opened, at, (TouchPhase::Moved, 125.0));
                scroll(opened, at, (TouchPhase::Ended, 0.0));
            },
            Summon::SpaceButton => click_on(opened, "space-button"),
            Summon::HostButton => click_on(opened, "sidebar-hosts"),
            Summon::SearchKey => press_search_key(opened),
        }
    }

    fn press_search_key(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_contextual(ContextualCommand::Search, window, cx);
        });
        opened.window.run_until_parked();
    }

    pub(super) fn click_on(
        opened: &mut Opened,
        control: &'static str,
    ) {
        let at = centre(opened, control);
        opened.window.simulate_click(at, gpui::Modifiers::none());
        opened.window.run_until_parked();
    }

    pub(super) fn typed_into_search(opened: &mut Opened) -> bool {
        opened.window.simulate_input("t");
        opened.window.run_until_parked();
        opened.window.debug_bounds("space-search-clear").is_some()
    }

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

    pub(super) fn open_under_it(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.give_keyboard_to_pane();
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
    }

    fn start_creating_a_space(opened: &mut Opened) {
        summon(opened, Summon::SpaceButton);
        click_on(opened, "overview-new");
    }

    pub(super) fn press_into_the_page(opened: &mut Opened) {
        let pane = opened.pane.clone();
        let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        let pressed = panehost::IpcMessage { pane, text };
        let shell = opened.shell.clone();
        opened.window.update(|window, cx| {
            shell.update(cx, |shell, cx| shell.on_ipc(pressed, window, cx));
        });
        opened.window.run_until_parked();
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
