use gpui::Context;
use layout::Command;

use crate::panes::strip::tracking::focus::group_focus;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn toggle_editor(
        &mut self,
        seat: Seat,
        cx: &mut Context<'_, Self>,
    ) {
        let view = self.layout_of(seat).read(cx);
        let toggle = self
            .state
            .showing_in(seat)
            .and_then(|tab| group_focus::editor_toggle(tab, |pane| view.ide_shown(pane)));
        let Some(command) = toggle else {
            return;
        };
        if matches!(command, Command::FocusPane { .. }) {
            return self.following_focus(cx, |this, cx| this.apply_guarded(vec![command], cx));
        }
        self.apply_guarded(vec![command], cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use layout::{Command, EditorView};

    use super::super::tests::{layout_of, run};
    use crate::shell::shell_view::test_support::Opened;
    use crate::shell::shell_view::test_support::with_terminal;

    #[gpui::test]
    fn toggling_the_ide_shows_it_when_the_chat_covers_it_instead_of_closing(
        cx: &mut TestAppContext
    ) {
        let (mut opened, terminal) = with_terminal(cx);
        let chat = opened.pane.clone();
        let cover = Command::SetEditorView {
            pane: terminal.clone(),
            view: EditorView::Cover,
        };
        let back = Command::FocusPane { pane: chat.clone() };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![cover], cx);
            shell.apply_guarded(vec![back], cx);
        });
        opened.window.run_until_parked();
        let ide = |opened: &Opened| {
            let layout = layout_of(opened);
            let group = layout.tab_of(&chat).and_then(|tab| tab.group_of(&chat));
            let group = group.expect("the chat's group");
            (group.editor_open(), group.chat_selected())
        };
        assert_eq!(ide(&opened), (true, true), "the chat covers the IDE");
        run(&mut opened, ShellCommand::ToggleEditor);
        assert_eq!(ide(&opened), (true, false), "shown, not closed");
        run(&mut opened, ShellCommand::ToggleEditor);
        assert_eq!(ide(&opened), (false, true), "on screen, so closed");
    }

    #[gpui::test]
    fn the_ide_comes_back_with_its_tabs_their_order_the_selected_one_and_its_fill(
        cx: &mut TestAppContext
    ) {
        let (mut opened, terminal) = with_terminal(cx);
        run(&mut opened, ShellCommand::NewBrowser);
        let cover = Command::SetEditorView {
            pane: terminal.clone(),
            view: EditorView::Cover,
        };
        let select = Command::FocusPane {
            pane: terminal.clone(),
        };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![cover, select], cx);
        });
        opened.window.run_until_parked();
        let ide = |opened: &Opened| {
            let layout = layout_of(opened);
            let group = layout
                .tab_of(&terminal)
                .and_then(|tab| tab.group_of(&terminal));
            let group = group.expect("the chat's group");
            let tabs = (group.tabs().to_vec(), group.active_tab().cloned());
            (tabs, EditorView::of(group))
        };
        let before = ide(&opened);
        assert_eq!(before.0.0.len(), 2, "a terminal and a browser");
        run(&mut opened, ShellCommand::ToggleEditor);
        assert_eq!(ide(&opened).1, EditorView::Closed);
        run(&mut opened, ShellCommand::ToggleEditor);
        assert_eq!(ide(&opened), before);
    }
}
