#[cfg(test)]
mod tests {

    use gpui::TestAppContext;

    use crate::panes::strip::tracking::focus::open_chats::panes_showing;
    use crate::shell::shell_view::ShellView;
    use keymap::ShellCommand;
    use layout::Command;

    use crate::shell::shell_view::test_support::{Opened, SPACE};
    use crate::shell::shell_view::test_support::{listed, run};

    fn lit(opened: &mut Opened) -> Vec<f32> {
        let shell = opened.shell.clone();
        let width = shell.read_with(&opened.window, |shell, cx| {
            shell.sidebar.read(cx).preferences().width
        });
        opened.window.update(|window, cx| {
            let chrome = ui::Theme::of(window, cx).palette(ui::Surface::Chrome);
            let fill = Some(chrome.sidebar_selected());
            let scale = window.scale_factor();
            let (edge, tall) = (width * scale, 36.0 * scale);
            let quads = window.painted_quads().into_iter();
            let mut rows: Vec<f32> = quads
                .filter(|quad| quad.background.as_solid() == fill && quad.bounds.right().0 <= edge)
                .filter(|quad| (quad.bounds.size.height.0 - tall).abs() < f32::EPSILON)
                .map(|quad| quad.bounds.origin.y.0)
                .collect();
            rows.dedup();
            rows
        })
    }

    fn focus(
        opened: &mut Opened,
        chat: &str,
    ) -> Vec<f32> {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let pane = panes_showing(shell.state.layout(), &[chat.to_owned()]).remove(0);
            shell.apply_guarded(vec![Command::FocusPane { pane }], cx);
        });
        opened.window.run_until_parked();
        lit(opened)
    }

    fn list_three(data: &store::Store) {
        for chat in ["t1", "t2", "t3"] {
            data.list_chat((SPACE, chat), chat);
        }
        data.sync_projects();
    }

    fn three_chats_two_split(cx: &mut TestAppContext) -> Opened {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            list_three(&shell.data);
            crate::system::test_support::open_chat(&mut shell.state, "t3");
            crate::system::test_support::open_chat_beside(&mut shell.state, "t2");
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
        opened
    }

    #[gpui::test]
    fn only_the_chat_of_the_focused_pane_is_lit_however_many_have_a_tab(cx: &mut TestAppContext) {
        let mut opened = three_chats_two_split(cx);
        let seen = ["t1", "t2", "t3", "t1"].map(|chat| focus(&mut opened, chat));
        assert!(seen.iter().all(|rows| rows.len() == 1), "{seen:?}");
        assert_eq!(seen[0], seen[3], "the same row again");
        assert!(seen[0] != seen[1] && seen[1] != seen[2], "{seen:?}");
    }

    #[gpui::test]
    fn a_pane_of_the_chats_ide_keeps_it_lit_and_a_pane_with_no_chat_lights_none(
        cx: &mut TestAppContext
    ) {
        let mut opened = three_chats_two_split(cx);
        let chat = focus(&mut opened, "t2");
        for command in [ShellCommand::NewTerminal, ShellCommand::ToggleConsole] {
            run(&mut opened, command);
            assert_eq!(lit(&mut opened), chat, "{command:?}");
        }
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, ShellView::show_settings);
        opened.window.run_until_parked();
        assert_eq!(lit(&mut opened), Vec::<f32>::new(), "settings has no chat");
    }
}
