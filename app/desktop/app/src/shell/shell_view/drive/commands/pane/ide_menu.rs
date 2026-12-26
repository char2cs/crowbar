use gpui::{Context, Window};
use layout::Command;
use protocol::PaneId;

use crate::panes::surface::content::source::ide_menu::ide_menu_action::IdeMenuAction;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn show_ide_menu(
        &mut self,
        seat: Seat,
        cx: &mut Context<'_, Self>,
    ) {
        let focused = self.state.showing_in(seat).and_then(layout::Tab::focused);
        if let Some(pane) = focused.cloned() {
            self.apply_guarded(vec![Command::ShowIdeMenu { pane }], cx);
        }
    }

    pub(crate) fn choose_in_ide_menu(
        &mut self,
        (chat, action): (&PaneId, IdeMenuAction),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let focus = Command::FocusPane { pane: chat.clone() };
        self.apply_guarded(vec![focus], cx);
        if action == IdeMenuAction::ReopenClosed {
            return self.following_focus(cx, Self::reopen_closed_pane);
        }
        self.run_shell_command(action.command(), window, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext};
    use keymap::ShellCommand;
    use layout::Command;
    use protocol::PaneId;

    use crate::panes::strip::tracking::focus::group_focus::focused_group;
    use crate::panes::surface::kinds::core::core_panes::{TERMINAL, chat_params, chat_type};
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::{Opened, SPACE};
    use crate::shell::shell_view::test_support::{keys_of, panes_of, with_terminal};

    fn shown_tab(opened: &Opened) -> Option<PaneId> {
        opened.shell.read_with(&opened.window, |shell, _| {
            let group = shell.state.showing().and_then(focused_group);
            group.and_then(|group| group.active_tab().cloned())
        })
    }

    fn pane_count(opened: &Opened) -> usize {
        opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.layout().pane_count())
    }

    fn press(
        opened: &mut Opened,
        command: ShellCommand,
    ) {
        opened.window.simulate_keystrokes(&keys_of(command));
        opened.window.run_until_parked();
    }

    fn composing(opened: &Opened) -> Option<PaneId> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.new_thread_pane(cx).cloned()
        })
    }

    const TERMINAL_KEEPS_THE_CHORD: bool = !cfg!(target_os = "macos");

    fn open_menu(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_shell_command(ShellCommand::NewChat, window, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn command_n_in_the_ide_shows_the_menu_unless_the_terminal_keeps_it(cx: &mut TestAppContext) {
        let (mut opened, terminal) = with_terminal(cx);
        let before = pane_count(&opened);
        press(&mut opened, ShellCommand::NewChat);
        assert_eq!(pane_count(&opened), before, "no new pane");
        let kept = TERMINAL_KEEPS_THE_CHORD.then_some(terminal);
        assert_eq!(shown_tab(&opened), kept, "the selected IDE tab");
    }

    #[gpui::test]
    fn command_n_with_the_empty_menu_already_up_starts_a_new_thread(cx: &mut TestAppContext) {
        let (mut opened, _) = with_terminal(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&[SPACE]);
            shell.data.sync_projects();
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
        open_menu(&mut opened);
        assert!(composing(&opened).is_none(), "the menu first");
        open_menu(&mut opened);
        assert!(composing(&opened).is_some(), "then a composer");
    }

    #[gpui::test]
    fn choosing_terminal_from_the_menu_shows_the_new_tab(cx: &mut TestAppContext) {
        let (mut opened, first) = with_terminal(cx);
        open_menu(&mut opened);
        let row = opened
            .window
            .debug_bounds("ide-menu-Terminal")
            .expect("the menu is drawn");
        opened
            .window
            .simulate_click(row.center(), Modifiers::none());
        opened.window.run_until_parked();
        let terminals = opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, TERMINAL));
        assert_eq!(terminals.len(), 2, "a second terminal");
        let shown = shown_tab(&opened);
        assert!(shown.is_some() && shown != Some(first), "{shown:?}");
    }

    fn held(
        opened: &Opened,
        spec: &PaneSpec,
    ) -> (Option<PaneId>, usize) {
        opened.shell.read_with(&opened.window, |shell, _| {
            let layout = shell.state.layout();
            let file = layout.find_pane(&spec.type_id, &spec.params);
            (file.map(|file| file.pane_id.clone()), layout.tabs().len())
        })
    }

    #[gpui::test]
    fn the_menu_s_reopen_row_brings_back_files_and_not_view_tabs(cx: &mut TestAppContext) {
        let (mut opened, _) = with_terminal(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.open_spec(PaneSpec::editor("t1", "src/a.ts"), cx);
        });
        let spec = PaneSpec::editor("t1", "src/a.ts").expect("an editor");
        let (file, tabs) = held(&opened, &spec);
        let file = file.expect("the file");
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![Command::ClosePane { pane: file }], cx);
            let view = (chat_type().unwrap(), chat_params("t2").unwrap());
            shell.open_from_sidebar(view, cx);
            let other = shell.state.showing().map(layout::Tab::id).unwrap();
            shell.apply_guarded(vec![Command::CloseTab { tab: other }], cx);
        });
        opened.window.run_until_parked();
        open_menu(&mut opened);
        let row = opened
            .window
            .debug_bounds("ide-menu-Reopen closed tab")
            .expect("the menu is drawn");
        opened
            .window
            .simulate_click(row.center(), Modifiers::none());
        opened.window.run_until_parked();
        let (file, after) = held(&opened, &spec);
        assert!(file.is_some(), "the file is back");
        assert_eq!(after, tabs, "the closed view tab stays closed");
    }

    fn in_the_default_colour(opened: &mut Opened) -> usize {
        opened.window.update(|window, _| {
            let sprites = window.rendered_scene().monochrome_sprites.iter();
            let black = sprites.filter(|sprite| sprite.color.l == 0.0 && sprite.color.a > 0.0);
            black.count()
        })
    }

    fn wear(
        opened: &mut Opened,
        mode: ui::ThemeMode,
    ) {
        opened.window.update(|window, cx| {
            ui::Theme::app(cx).with_mode(mode).install(cx);
            window.refresh();
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn nothing_in_the_ide_menu_is_drawn_in_the_toolkit_s_default_colour(cx: &mut TestAppContext) {
        let (mut opened, _) = with_terminal(cx);
        open_menu(&mut opened);
        for mode in [ui::ThemeMode::Dark, ui::ThemeMode::Light] {
            wear(&mut opened, mode);
            let menu = opened.window.debug_bounds("ide-menu-Terminal");
            assert!(menu.is_some(), "{mode:?}: the menu is drawn");
            assert_eq!(in_the_default_colour(&mut opened), 0, "{mode:?}");
        }
    }
}
