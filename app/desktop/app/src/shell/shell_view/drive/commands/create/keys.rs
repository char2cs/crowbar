#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use protocol::PaneId;

    use super::super::test_support::with_modal;
    use crate::shell::shell_view::ShellView;
    use gpui::{Context, Window};

    use crate::shell::shell_view::test_support::{Opened, PLACED, SPACE};
    use crate::shell::shell_view::test_support::{in_modal, listed, run, tabs_of};

    use crate::system::test_support::open_chat_beside;

    fn focused_pane(opened: &Opened) -> Option<PaneId> {
        opened.shell.read_with(&opened.window, |shell, _| {
            shell
                .state
                .showing()
                .and_then(layout::Tab::focused)
                .cloned()
        })
    }

    fn split_with_modal(cx: &mut TestAppContext) -> Opened {
        let mut opened = listed(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_chat_beside(&mut shell.state, "t2");
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            shell.refresh(cx);
        });
        run(&mut opened, ShellCommand::NewTab);
        opened
    }

    const BEHIND: [ShellCommand; 4] = [
        ShellCommand::FocusPaneLeft,
        ShellCommand::FocusPaneRight,
        ShellCommand::FocusPaneUp,
        ShellCommand::FocusPaneDown,
    ];

    #[gpui::test]
    fn focus_moves_do_not_reach_the_tab_behind_the_modal(cx: &mut TestAppContext) {
        let mut opened = split_with_modal(cx);
        let held = focused_pane(&opened);
        for command in BEHIND {
            run(&mut opened, command);
            assert_eq!(focused_pane(&opened), held, "{command:?}");
            assert!(in_modal(&opened).is_some(), "{command:?}");
        }
    }

    #[gpui::test]
    fn command_n_with_the_modal_up_shows_the_same_modal_again(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        run(&mut opened, ShellCommand::NewChat);
        assert_eq!(in_modal(&opened), Some(composing));
        assert_eq!(tabs_of(&opened, SPACE), 1);
    }

    fn modal_borrows_the_keys_of(
        cx: &mut TestAppContext,
        open: fn(&mut ShellView, &mut Window, &mut Context<'_, ShellView>),
    ) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, open);
        opened.window.run_until_parked();
        let focused = |opened: &mut Opened| opened.window.update(|window, cx| window.focused(cx));
        let pane_keys = focused(&mut opened);
        let shell_keys = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.focus.clone());
        assert_ne!(pane_keys.as_ref(), Some(&shell_keys), "the pane's");
        run(&mut opened, ShellCommand::NewTab);
        assert!(in_modal(&opened).is_some());
        assert_eq!(focused(&mut opened).as_ref(), Some(&shell_keys));
        run(&mut opened, ShellCommand::DismissNewThread);
        assert_eq!(focused(&mut opened), pane_keys);
    }

    #[gpui::test]
    fn the_modal_takes_the_keys_from_a_native_pane_and_dismissing_returns_them(
        cx: &mut TestAppContext
    ) {
        modal_borrows_the_keys_of(cx, ShellView::new_terminal);
    }

    #[gpui::test]
    fn the_modal_takes_the_keys_from_a_settings_tab_and_dismissing_returns_them(
        cx: &mut TestAppContext
    ) {
        modal_borrows_the_keys_of(cx, ShellView::show_settings);
    }

    #[gpui::test]
    fn closing_the_tab_with_the_modal_up_keeps_the_settings_tab_behind_it(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, ShellView::show_settings);
        opened.window.run_until_parked();
        let before = tabs_of(&opened, SPACE);
        run(&mut opened, ShellCommand::NewTab);
        assert!(in_modal(&opened).is_some());
        run(&mut opened, ShellCommand::CloseTab);
        assert_eq!(in_modal(&opened), None);
        assert_eq!(tabs_of(&opened, SPACE), before);
        run(&mut opened, ShellCommand::CloseTab);
        assert_eq!(tabs_of(&opened, SPACE), before - 1);
    }
}
