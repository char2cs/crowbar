#[cfg(test)]
mod tests {

    use gpui::{Modifiers, MouseButton, TestAppContext};
    use keymap::ShellCommand;
    use layout::{Command, Tab};
    use protocol::PaneId;

    use super::super::test_support::{
        Menus, menus, offered, open_chats, order, pick, right_click, shown,
    };

    use crate::panes::surface::content::setting::settings_lookup::SETTINGS;
    use crate::panes::surface::kinds::core::core_panes::CHAT;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::{
        OTHER, keys_of, list_tabs, listed, panes_of, switch_to,
    };
    use crate::shell::shell_view::test_support::{Opened, open_started_shell};
    use crate::system::test_support::open_chat_beside;

    fn held_file(opened: &Opened) -> Option<PaneId> {
        let editor = PaneSpec::editor("t1", "src/a.ts").expect("an editor");
        opened.shell.read_with(&opened.window, |shell, _| {
            let found = shell.state.layout();
            let pane = found.find_pane(&editor.type_id, &editor.params);
            pane.map(|pane| pane.pane_id.clone())
        })
    }

    #[gpui::test]
    fn reopen_closed_tab_is_offered_once_there_is_something_to_reopen(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.open_spec(PaneSpec::editor("t1", "src/a.ts"), cx);
        });
        let pane = held_file(&opened).expect("opened");
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![Command::ClosePane { pane }], cx);
        });
        opened.window.run_until_parked();
        pick(&mut opened, &menus, (0, "Reopen Closed Tab"));
        assert!(held_file(&opened).is_some(), "reopened");
        right_click(&mut opened, 0);
        assert_eq!(offered(&menus)[3], "Reopen Closed Tab (off)");
    }

    fn press_reopen(opened: &mut Opened) {
        opened
            .window
            .simulate_keystrokes(&keys_of(ShellCommand::ReopenClosedTab));
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_closed_view_tab_comes_back_where_it_was_with_its_pin_and_active(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        open_chats(&mut opened, &["t2", "t3"]);
        pick(&mut opened, &menus, (1, "Pin Tab"));
        pick(&mut opened, &menus, (0, "Close"));
        assert_eq!(order(&opened), ["t1", "t3"]);
        pick(&mut opened, &menus, (1, "Reopen Closed Tab"));
        assert_eq!(order(&opened), ["t2", "t1", "t3"]);
        assert_eq!(shown(&opened).as_deref(), Some("t2"), "active");
        right_click(&mut opened, 0);
        assert_eq!(offered(&menus)[0], "Unpin Tab", "still pinned");
        assert_eq!(offered(&menus)[3], "Reopen Closed Tab (off)");
    }

    #[gpui::test]
    fn the_shortcut_brings_back_the_last_tab_after_it_closed(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        split(&mut opened);
        let before = layout_of(&opened).tabs().to_vec();
        let tab = before[0].id();
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_from_strip(&[Command::CloseTab { tab }], cx);
        });
        opened.window.run_until_parked();
        assert!(order(&opened).is_empty(), "the last tab closed");
        press_reopen(&mut opened);
        assert_eq!(layout_of(&opened).tabs(), before, "chats and split");
    }

    fn layout_of(opened: &Opened) -> layout::Layout {
        opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.layout().clone())
    }

    fn sidebar_offer(
        opened: &mut Opened,
        menus: &Menus,
    ) -> Option<String> {
        let at = opened
            .window
            .debug_bounds("sidebar-footer")
            .expect("a footer");
        let none = Modifiers::none();
        opened
            .window
            .simulate_mouse_down(at.center(), MouseButton::Right, none);
        opened
            .window
            .simulate_mouse_up(at.center(), MouseButton::Right, none);
        opened.window.run_until_parked();
        let mut offered = offered(menus).into_iter();
        offered.find(|entry| entry.starts_with("Reopen"))
    }

    #[gpui::test]
    fn the_sidebar_menu_offers_reopening_only_when_something_can_return(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        open_chats(&mut opened, &["t2"]);
        let off = Some("Reopen Closed Tab (off)".to_owned());
        assert_eq!(sidebar_offer(&mut opened, &menus), off);
        pick(&mut opened, &menus, (1, "Close"));
        let on = Some("Reopen Closed Tab".to_owned());
        assert_eq!(sidebar_offer(&mut opened, &menus), on);
        opened.space.delete("t2");
        assert_eq!(sidebar_offer(&mut opened, &menus), off, "deleted since");
        press_reopen(&mut opened);
        assert_eq!(order(&opened), ["t1"]);
    }

    #[gpui::test]
    fn reopening_a_tab_of_another_space_switches_to_it(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        opened.space.know(("far", OTHER));
        list_tabs(&mut opened, "project");
        open_chats(&mut opened, &["far"]);
        let far = opened.shell.read_with(&opened.window, |shell, _| {
            let tabs = shell.state.layout().tabs().iter();
            tabs.map(Tab::id).next_back().expect("the far tab")
        });
        switch_to(&mut opened, crate::shell::shell_view::test_support::SPACE);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![Command::CloseTab { tab: far }], cx);
        });
        press_reopen(&mut opened);
        let active = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.data.active_project());
        assert_eq!(active.as_ref().map(AsRef::as_ref), Some(OTHER));
    }

    fn split(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            open_chat_beside(&mut shell.state, "t2");
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
    }

    fn press_close(opened: &mut Opened) {
        opened
            .window
            .simulate_keystrokes(&keys_of(ShellCommand::CloseTab));
        opened.window.run_until_parked();
    }

    fn chat_count(opened: &Opened) -> usize {
        opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, CHAT).len())
    }

    #[gpui::test]
    fn the_close_shortcut_closes_no_chat_of_a_pinned_split(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        split(&mut opened);
        assert_eq!(chat_count(&opened), 2, "a split view");
        pick(&mut opened, &menus, (0, "Pin Tab"));
        press_close(&mut opened);
        assert_eq!(order(&opened).len(), 1);
        assert_eq!(chat_count(&opened), 2, "the pinned split stays whole");
        pick(&mut opened, &menus, (0, "Unpin Tab"));
        press_close(&mut opened);
        assert_eq!(chat_count(&opened), 1, "as before once unpinned");
    }

    fn join_settings(shell: &mut ShellView) {
        let chat = shell.state.showing().expect("a chat tab");
        let (to, target) = (chat.id(), chat.pane_ids()[0].clone());
        let pane = shell.state.open_settings().expect("settings");
        let edge = layout::Edge::Right;
        let placement = Some(layout::Placement { target, edge });
        let focus = Command::FocusPane { pane: pane.clone() };
        let join = Command::MovePaneToTab {
            pane,
            to,
            placement,
        };
        shell.state.apply(vec![join, focus]);
    }

    fn split_with_settings(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            join_settings(shell);
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
    }

    fn settings_count(opened: &Opened) -> usize {
        opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, SETTINGS).len())
    }

    #[gpui::test]
    fn the_close_shortcut_keeps_settings_in_a_pinned_split(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        split_with_settings(&mut opened);
        assert_eq!((order(&opened).len(), settings_count(&opened)), (1, 1));
        pick(&mut opened, &menus, (0, "Pin Tab"));
        press_close(&mut opened);
        assert_eq!(settings_count(&opened), 1, "the pinned split stays whole");
        pick(&mut opened, &menus, (0, "Unpin Tab"));
        press_close(&mut opened);
        assert_eq!(settings_count(&opened), 0, "as before once unpinned");
    }

    #[gpui::test]
    fn close_others_stays_within_the_listed_tabs(cx: &mut TestAppContext) {
        for (scope, left) in [("project", vec!["t1", "far"]), ("all", vec!["t1"])] {
            let menus = menus(cx);
            let mut opened = listed(cx);
            opened.space.know(("far", OTHER));
            open_chats(&mut opened, &["far"]);
            switch_to(&mut opened, crate::shell::shell_view::test_support::SPACE);
            open_chats(&mut opened, &["t2"]);
            list_tabs(&mut opened, scope);
            pick(&mut opened, &menus, (0, "Close Others"));
            assert_eq!(order(&opened), left, "{scope}");
        }
    }
}
