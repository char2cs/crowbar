#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use gpui::{point, px};

    use layoutview::LayoutEvent;

    use super::super::test_support::{
        Summon, centre, click_on, open_under_it, page_holds_keys, press_into_the_page, summon,
        terminals, typed_into_search, with_a_page_typing,
    };

    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::shown_and_focused;
    use crate::shell::shell_view::test_support::{
        Opened, open_shell, open_shell_over, own_keyboard_by_page, placed, register_chat,
    };
    use crate::system::test_support::FakeDocuments;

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
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.new_browser(crate::shell::shell_state::seat::Seat::Main, cx);
        });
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
