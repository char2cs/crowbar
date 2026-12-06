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

    // PLATFORM: linux X focus reports own the window once they arrive; GPUI's activation is then an echo of web-view focus.
    pub(super) fn on_gpui_activation(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if ui::WindowActivity::is_reported(window, cx) {
            return;
        }
        self.on_window_activation(window, cx);
    }

    pub(super) fn on_window_activation(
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

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use gpui::{Pixels, Point, ScrollDelta, ScrollEvent, TouchPhase, point, px};
    use keymap::ContextualCommand;
    use layoutview::LayoutEvent;

    use super::*;
    use crate::panes::kinds::core_panes;
    use crate::panes::kinds::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::shown_and_focused;
    use crate::shell::shell_view::tests::{
        Opened, open_shell, open_shell_over, open_started_shell, own_keyboard_by_page,
        page_focuses, placed, register_chat,
    };
    use crate::test_support::FakeDocuments;

    fn is_terminal(
        layout: &layout::Layout,
        pane: &protocol::PaneId,
    ) -> bool {
        let kind = layout.pane(pane).map(|instance| instance.type_id.as_str());
        kind == Some(core_panes::TERMINAL)
    }

    fn terminals(shell: &ShellView) -> Vec<protocol::PaneId> {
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
    enum Summon {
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

    fn with_a_page_typing(cx: &mut TestAppContext) -> Opened {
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

    fn page_holds_keys(opened: &mut Opened) -> bool {
        let pane = opened.pane.clone();
        shown_and_focused(opened, &pane).1
    }

    fn centre(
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

    fn summon(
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

    fn click_on(
        opened: &mut Opened,
        control: &'static str,
    ) {
        let at = centre(opened, control);
        opened.window.simulate_click(at, gpui::Modifiers::none());
        opened.window.run_until_parked();
    }

    fn typed_into_search(opened: &mut Opened) -> bool {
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

    fn open_under_it(opened: &mut Opened) {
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

    fn press_into_the_page(opened: &mut Opened) {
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

    type OpensNative = fn(&mut Opened);

    fn a_code_editor(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.open_spec(PaneSpec::editor("t1", "src/a.ts"), cx);
        });
    }

    fn a_terminal(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
        });
    }

    fn chat_typing_beside(
        cx: &mut TestAppContext,
        open_native: OpensNative,
    ) -> (Opened, protocol::PaneId) {
        let documents = std::rc::Rc::new(FakeDocuments::default());
        documents.holding("src/a.ts", "a");
        documents.loading("t1");
        let mut opened = placed(open_shell_over(cx, &documents));
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&["p1"]);
            shell.data.list_repo_chat(("p1", "t1"), "repo");
            shell.refresh(cx);
        });
        register_chat(&mut opened);
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        open_native(&mut opened);
        opened.window.run_until_parked();
        let native = opened.shell.read_with(&opened.window, |shell, _| {
            let tab = shell.state.showing().expect("a tab");
            tab.focused().cloned().expect("the new pane")
        });
        press_into_the_page(&mut opened);
        own_keyboard_by_page(&mut opened);
        (opened, native)
    }

    fn press_pane(
        opened: &mut Opened,
        pane: &protocol::PaneId,
    ) {
        let selector = format!("pane-part-{pane}").leak();
        click_on(opened, selector);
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

    #[gpui::test]
    fn typing_after_pressing_the_code_editor_lands_in_it(cx: &mut TestAppContext) {
        let (mut opened, editor) = chat_typing_beside(cx, a_code_editor);
        press_pane(&mut opened, &editor);
        opened.window.simulate_input("x");
        opened.window.run_until_parked();
        let dirty = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.dirty());
        assert!(dirty.contains(&editor), "{dirty:?}");
    }

    fn press_address_bar(
        opened: &mut Opened,
        browser: &protocol::PaneId,
    ) {
        let selector: &'static str = format!("pane-part-{browser}").leak();
        let part = opened.window.debug_bounds(selector).expect(selector);
        let at = point(part.center().x, part.top() + px(20.0));
        opened.window.simulate_click(at, gpui::Modifiers::none());
        opened.window.run_until_parked();
    }

    fn a_browser(opened: &mut Opened) {
        opened
            .shell
            .update(&mut opened.window, ShellView::new_browser);
    }

    #[gpui::test]
    fn leaving_the_address_bar_hands_the_keyboard_to_its_page(cx: &mut TestAppContext) {
        let (mut opened, browser) = chat_typing_beside(cx, a_browser);
        press_address_bar(&mut opened, &browser);
        opened.window.simulate_input("example.org");
        opened.window.simulate_keystrokes("enter");
        opened.window.run_until_parked();
        assert!(shown_and_focused(&mut opened, &browser).1, "enter");
        press_address_bar(&mut opened, &browser);
        assert!(!shown_and_focused(&mut opened, &browser).1, "the bar");
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(shown_and_focused(&mut opened, &browser).1, "escape");
    }

    fn own_keyboard_by_shell(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.keyboard.keep_in_shell();
            shell.sync(cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn closing_leaves_a_keyboard_the_shell_already_had_in_the_shell(cx: &mut TestAppContext) {
        let mut opened = with_a_page_typing(cx);
        own_keyboard_by_shell(&mut opened);
        assert!(!page_holds_keys(&mut opened), "the shell holds it");
        summon(&mut opened, Summon::Pull);
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(!page_holds_keys(&mut opened));
    }

    #[gpui::test]
    fn the_search_key_takes_the_keyboard_back_from_a_page_pressed_while_open(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_a_page_typing(cx);
        summon(&mut opened, Summon::Pull);
        let pane = opened.pane.clone();
        let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        let pressed = panehost::IpcMessage { pane, text };
        let shell = opened.shell.clone();
        opened.window.update(|window, cx| {
            shell.update(cx, |shell, cx| shell.on_ipc(pressed, window, cx));
        });
        own_keyboard_by_page(&mut opened);
        assert!(page_holds_keys(&mut opened), "pressed into the page");
        summon(&mut opened, Summon::SearchKey);
        assert!(!page_holds_keys(&mut opened), "taken again");
        assert!(typed_into_search(&mut opened));
        opened.window.simulate_keystrokes("escape escape");
        opened.window.run_until_parked();
        assert!(page_holds_keys(&mut opened), "given back");
    }

    #[gpui::test]
    fn a_pull_takes_the_keyboard_from_a_terminal_and_gives_it_back(cx: &mut TestAppContext) {
        let mut opened = with_a_page_typing(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
        });
        opened.window.run_until_parked();
        let first = shell.update(&mut opened.window, |shell, _| terminals(shell))[0].clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_layout(&LayoutEvent::StripFocus { pane: first }, window, cx);
        });
        opened.window.run_until_parked();
        let terminal = opened.window.update(|window, cx| window.focused(cx));
        summon(&mut opened, Summon::Pull);
        assert!(typed_into_search(&mut opened));
        opened.window.simulate_keystrokes("escape escape");
        opened.window.run_until_parked();
        let back = opened.window.update(|window, cx| window.focused(cx));
        assert_eq!(back, terminal);
    }

    #[gpui::test]
    fn pressing_a_terminal_s_tab_hands_that_terminal_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
            shell.new_terminal(window, cx);
            window.focus(&shell.focus, cx);
        });
        let first = shell.update(&mut opened.window, |shell, _| terminals(shell))[0].clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_layout(&LayoutEvent::StripFocus { pane: first }, window, cx);
        });
        opened.window.run_until_parked();
        let on_shell = shell.update_in(&mut opened.window, |shell, window, _| {
            shell.focus.is_focused(window)
        });
        assert!(!on_shell, "the terminal took the keyboard from the strip");
    }

    fn focus_parents(opened: &Opened) -> usize {
        let calls = opened.mock.calls();
        let handed = |call: &&webview::Call| matches!(call, webview::Call::FocusParent { .. });
        calls.iter().filter(handed).count()
    }

    fn laid_out(
        opened: &mut Opened,
        event: &LayoutEvent,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_layout(event, window, cx);
        });
        opened.window.run_until_parked();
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

    #[gpui::test]
    fn pressing_a_chat_s_tab_hands_its_page_the_keyboard_and_walking_the_strip_keeps_it(
        cx: &mut TestAppContext
    ) {
        type Selection = fn(protocol::PaneId) -> LayoutEvent;
        let cases: [(&str, Selection, bool); 2] = [
            ("pressed", |pane| LayoutEvent::TabSelected { pane }, true),
            ("walked", |pane| LayoutEvent::StripFocus { pane }, false),
        ];
        for (name, event, page_keys) in cases {
            let mut opened = with_a_page_typing(cx);
            own_keyboard_by_shell(&mut opened);
            let pane = opened.pane.clone();
            laid_out(&mut opened, &event(pane));
            assert_eq!(page_holds_keys(&mut opened), page_keys, "{name}");
        }
    }
}
