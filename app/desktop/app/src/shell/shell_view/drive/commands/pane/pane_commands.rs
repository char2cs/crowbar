use std::rc::Rc;

use daemonapi::IdeOwner;
use gpui::{App, Context, Window};
use layout::Command;

use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_state::session::reopened::Reopened;
use crate::shell::shell_view::ShellView;

mod editor_toggle;
mod extension_tabs;
mod files;
mod reveal_event;
use crate::panes::strip::tracking::focus::ide_owner::owner_of_tab;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;

impl ShellView {
    pub(crate) fn reopen_closed_tab(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        match self.state.reopen_closed() {
            Reopened::Nothing => {},
            Reopened::Pane => self.refresh(cx),
            Reopened::View(tab) => {
                self.separate_per_space();
                self.refresh(cx);
                self.show_space_reached(tab);
            },
        }
    }

    pub(crate) fn answer_sidebar_menu(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let shell = cx.weak_entity();
        let reopenable = move |cx: &App| {
            let asked = shell.read_with(cx, |this, _| this.state.reopenable());
            asked.unwrap_or(false)
        };
        self.sidebar.update(cx, |sidebar, _| {
            sidebar.ask_reopenable(Rc::new(reopenable));
        });
    }

    pub(super) fn reopen_closed_pane(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.state.reopen_closed_pane() {
            self.refresh(cx);
        }
    }

    pub(crate) fn new_terminal(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let seat = self.seat_of_window(window);
        let Some(chat) = self.owner_for(seat, "a terminal") else {
            return;
        };
        let id = format!("t{}", self.state.serials().next_pane());
        self.open_spec(PaneSpec::terminal(&id, &chat, None), cx);
        let opened = self
            .state
            .showing_in(seat)
            .and_then(layout::Tab::focused)
            .cloned();
        if let Some(pane) = opened {
            self.source.native().focus(&pane, window, cx);
        }
    }

    pub(crate) fn new_browser(
        &mut self,
        seat: Seat,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.owner_for(seat, "a browser") else {
            return;
        };
        let id = format!("b{}", self.state.serials().next_pane());
        let state = self.homepage_state();
        let spec = PaneSpec::browser(&id, &chat).map(|spec| PaneSpec { state, ..spec });
        self.open_spec(spec, cx);
    }

    pub(crate) fn new_file(
        &mut self,
        seat: Seat,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.owner_for(seat, "a new file") else {
            return;
        };
        let id = self.state.serials().next_pane();
        let name = self.state.free_untitled_name();
        self.open_spec(PaneSpec::untitled(&chat, (&id, &name)), cx);
    }

    pub(crate) fn toggle_console(
        &mut self,
        seat: Seat,
        cx: &mut Context<'_, Self>,
    ) {
        let owner = self.owner_for(seat, "the console");
        let thread = owner.filter(|owner| matches!(IdeOwner::parse(owner), IdeOwner::Thread(_)));
        let Some(chat) = thread else {
            return;
        };
        let spec = match PaneSpec::console(&chat) {
            Ok(spec) => spec,
            Err(error) => return tracing::warn!(%error, "the console could not be described"),
        };
        let layout = self.state.layout();
        let open = layout.find_pane(&spec.type_id, &spec.params);
        match open.map(|pane| pane.pane_id.clone()) {
            Some(pane) => self.state.apply(vec![Command::ClosePane { pane }]),
            None => self.state.open_spec(spec),
        }
        self.refresh(cx);
    }

    pub(crate) fn owner_for(
        &self,
        seat: Seat,
        what: &str,
    ) -> Option<String> {
        let layout = self.state.layout();
        let shown = self.state.showing_in(seat);
        let owner = shown.and_then(|tab| owner_of_tab(layout, tab));
        if owner.is_none() {
            tracing::info!("{what} needs a chat or a page to be focused first");
        }
        owner
    }

    pub(crate) fn open_spec(
        &mut self,
        spec: crate::error::Result<PaneSpec>,
        cx: &mut Context<'_, Self>,
    ) {
        match spec {
            Ok(spec) => {
                self.state.open_spec(spec);
                self.refresh(cx);
            },
            Err(error) => tracing::warn!(%error, "the pane could not be described"),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use layout::{Command, EditorView, Layout, PaneGroup, PaneInstance};
    use protocol::{PaneId, Params};

    use crate::panes::surface::kinds::core::core_panes::{
        BROWSER, CHAT, CONSOLE, EDITOR, TERMINAL, chat_params, chat_type, folder_type,
    };
    use crate::panes::surface::kinds::host::pane_opener::open_view_commands;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::pips::test_support::{act_in, float, tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::{Opened, open_shell};
    use crate::shell::shell_view::test_support::{
        SPACE, keys_of, panes_of, review_command, run_extension, with_terminal,
    };
    use crate::system::test_support::answer_choices_with;

    #[gpui::test]
    fn a_chat_opened_from_the_sidebar_opens_its_chat_pane(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        let open = (chat_type().unwrap(), chat_params("c2").unwrap());
        shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.open_from_sidebar(open, cx);
        });
        shell.read_with(&opened.window, |shell, _| {
            let layout = shell.state.layout();
            let focused = shell
                .state
                .showing()
                .and_then(layout::Tab::focused)
                .unwrap();
            let instance = layout.pane(focused).unwrap();
            assert_eq!(instance.type_id.as_str(), CHAT);
            assert_eq!(instance.params.get("threadId"), Some("c2"));
            assert!(
                panes_of(shell, TERMINAL).is_empty(),
                "no terminal shows the chat"
            );
        });
    }

    #[gpui::test]
    fn ctrl_j_beside_a_chat_splits_the_chat_s_tab_with_its_terminal(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let tabs = |opened: &Opened| {
            opened
                .shell
                .read_with(&opened.window, |shell, _| shell.state.layout().tabs().len())
        };
        let before = tabs(&opened);
        opened
            .window
            .simulate_keystrokes(&keys_of(ShellCommand::NewTerminal));
        opened.window.run_until_parked();
        assert_eq!(tabs(&opened), before, "no tab of its own");
        opened.shell.read_with(&opened.window, |shell, _| {
            assert_eq!(panes_of(shell, CHAT).len(), 1, "the chat stays in its tab");
            let terminal = panes_of(shell, TERMINAL);
            assert_eq!(terminal.len(), 1, "a terminal joins it");
            let layout = shell.state.layout();
            let params = &layout.pane(&terminal[0]).unwrap().params;
            assert_eq!(params.get("threadId"), Some("t1"), "the chat owns it");
        });
    }

    pub(super) fn run(
        opened: &mut Opened,
        command: ShellCommand,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_shell_command(command, window, cx);
        });
        opened.window.run_until_parked();
    }

    pub(super) fn layout_of(opened: &Opened) -> Layout {
        let read = |shell: &super::ShellView, _: &gpui::App| shell.state.layout().clone();
        opened.shell.read_with(&opened.window, read)
    }

    fn close_the_chat(opened: &mut Opened) {
        let pane = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![Command::ClosePane { pane }], cx);
        });
        opened.window.run_until_parked();
    }

    const NEEDS_A_CHAT: [ShellCommand; 5] = [
        ShellCommand::NewTerminal,
        ShellCommand::NewBrowser,
        ShellCommand::NewFile,
        ShellCommand::OpenFile,
        ShellCommand::ToggleConsole,
    ];

    #[gpui::test]
    fn with_no_chat_focused_pane_commands_open_nothing(cx: &mut TestAppContext) {
        let asked = answer_choices_with(cx, &["/a/one.md"]);
        let mut opened = open_shell(cx);
        close_the_chat(&mut opened);
        let before = layout_of(&opened);
        for command in NEEDS_A_CHAT {
            run(&mut opened, command);
            assert_eq!(layout_of(&opened), before, "{command:?}");
        }
        run_extension(&mut opened, &review_command());
        assert_eq!(layout_of(&opened), before, "the review command");
        assert!(asked.borrow().is_empty(), "no file prompt");
    }

    fn chat_holding(
        layout: &Layout,
        pane: &PaneId,
    ) -> Option<PaneId> {
        let group = layout.tab_of(pane)?.group_of(pane);
        group.and_then(PaneGroup::chat).cloned()
    }

    #[gpui::test]
    fn a_new_terminal_and_browser_join_the_focused_chats_ide(cx: &mut TestAppContext) {
        let cases = [
            (ShellCommand::NewTerminal, TERMINAL),
            (ShellCommand::NewBrowser, BROWSER),
        ];
        let mut opened = open_shell(cx);
        for (command, kind) in cases {
            run(&mut opened, command);
            let layout = layout_of(&opened);
            let pane = opened
                .shell
                .read_with(&opened.window, |shell, _| panes_of(shell, kind).remove(0));
            assert_eq!(
                chat_holding(&layout, &pane),
                Some(opened.pane.clone()),
                "{kind}"
            );
            let thread = layout.pane(&pane).unwrap().params.get("threadId");
            assert_eq!(thread, Some("t1"), "{kind}");
        }
    }

    #[gpui::test]
    fn the_sidebar_menu_reopens_the_closed_tab(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        let editor = || PaneSpec::editor("t1", "src/a.ts");
        let spec = editor().expect("an editor");
        let held = |opened: &Opened| {
            let found = layout_of(opened);
            let pane = found.find_pane(&spec.type_id, &spec.params);
            pane.map(|pane| pane.pane_id.clone())
        };
        shell.update(&mut opened.window, |shell, cx| {
            shell.open_spec(editor(), cx);
        });
        let pane = held(&opened).expect("opened");
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![Command::ClosePane { pane }], cx);
        });
        assert_eq!(held(&opened), None, "closed");
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_sidebar_command(&sidebar::Command::ReopenClosedTab, window, cx);
        });
        assert!(held(&opened).is_some(), "reopened");
    }

    #[gpui::test]
    fn toggling_the_console_twice_closes_it(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let consoles = |opened: &Opened| {
            let count = |shell: &crate::shell::shell_view::drive::commands::pane::pane_commands::ShellView, _: &gpui::App| panes_of(shell, CONSOLE).len();
            opened.shell.read_with(&opened.window, count)
        };
        for expected in [1, 0, 1] {
            run(&mut opened, ShellCommand::ToggleConsole);
            assert_eq!(consoles(&opened), expected);
        }
    }

    #[gpui::test]
    fn closing_while_the_chat_covers_the_ide_leaves_its_hidden_tab(cx: &mut TestAppContext) {
        let (mut opened, terminal) = with_terminal(cx);
        let chat = opened.pane.clone();
        let cover = Command::SetEditorView {
            pane: terminal.clone(),
            view: EditorView::Cover,
        };
        let back = Command::FocusPane { pane: chat };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![cover], cx);
            shell.apply_guarded(vec![back], cx);
        });
        opened.window.run_until_parked();
        run(&mut opened, ShellCommand::CloseTab);
        assert!(layout_of(&opened).pane(&terminal).is_some());
    }

    #[gpui::test]
    fn a_pane_command_pressed_in_a_floating_window_opens_beside_its_chat(cx: &mut TestAppContext) {
        let cases = [
            (ShellCommand::NewTerminal, TERMINAL),
            (ShellCommand::NewBrowser, BROWSER),
            (ShellCommand::ToggleConsole, CONSOLE),
        ];
        let mut opened = with_two_tabs(cx);
        let floated = tabs(&opened)[0];
        let mut pip = float(&mut opened, floated);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let shell = opened.shell.clone();
        for (command, kind) in cases {
            act_in(&shell, &mut pip, run_in(command));
            pip.run_until_parked();
            let held = opened
                .shell
                .read_with(&opened.window, |shell, _| tab_holding(shell, kind));
            assert_eq!(held, Some(floated), "{kind}");
        }
    }

    #[gpui::test]
    fn closing_one_terminal_in_a_floating_window_keeps_the_keyboard_for_the_next(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let floated = tabs(&opened)[0];
        let mut pip = float(&mut opened, floated);
        pip.update(|window, _| window.activate_window());
        let shell = opened.shell.clone();
        let keyboards = [(); 2].map(|()| {
            act_in(&shell, &mut pip, run_in(ShellCommand::NewTerminal));
            pip.run_until_parked();
            pip.update(|window, cx| window.focused(cx))
        });
        assert_ne!(keyboards[0], keyboards[1], "typing goes to the new one");
        act_in(&shell, &mut pip, run_in(ShellCommand::CloseTab));
        pip.run_until_parked();
        let after = pip.update(|window, cx| window.focused(cx));
        assert_eq!(after, keyboards[0], "the one left behind takes it");
    }

    fn open_row_page(
        opened: &mut Opened,
        folder: &str,
    ) {
        let params = Params::default()
            .with("extension", "dw")
            .and_then(|params| params.with("view", "board"))
            .and_then(|params| params.with("folderId", folder))
            .unwrap();
        let page = (folder_type().unwrap(), params);
        opened.shell.update(&mut opened.window, |shell, cx| {
            let serials = shell.state.serials().clone();
            let commands = open_view_commands(shell.state.layout(), SPACE, page, &serials);
            shell.apply_guarded(commands.unwrap(), cx);
        });
        opened.window.run_until_parked();
    }

    type Owned = (Option<String>, Option<String>, Option<String>);

    fn owned(pane: &PaneInstance) -> Owned {
        let read = |key| pane.params.get(key).map(str::to_owned);
        (read("threadId"), read("folderId"), read("spaceId"))
    }

    fn owners_of(
        opened: &Opened,
        kind: &str,
    ) -> Vec<Owned> {
        opened.shell.read_with(&opened.window, |shell, _| {
            let panes = panes_of(shell, kind).into_iter();
            let held = panes.filter_map(|pane| shell.state.layout().pane(&pane));
            held.map(owned).collect()
        })
    }

    #[gpui::test]
    fn on_a_row_s_page_a_new_terminal_browser_and_file_are_the_row_s(cx: &mut TestAppContext) {
        let cases = [
            (ShellCommand::NewTerminal, TERMINAL),
            (ShellCommand::NewBrowser, BROWSER),
            (ShellCommand::NewFile, EDITOR),
        ];
        let mut opened = open_shell(cx);
        open_row_page(&mut opened, "f1");
        for (command, kind) in cases {
            run(&mut opened, command);
            let row = (None, Some("f1".to_owned()), Some(SPACE.to_owned()));
            assert_eq!(owners_of(&opened, kind), [row], "{kind}");
        }
    }

    #[gpui::test]
    fn closing_a_row_s_page_takes_its_terminal(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        open_row_page(&mut opened, "f1");
        run(&mut opened, ShellCommand::NewTerminal);
        opened.shell.update(&mut opened.window, |shell, cx| {
            let shown = shell.state.showing().and_then(layout::Tab::focused);
            let terminal = shown.cloned().unwrap();
            let held = shell.state.layout().tab_of(&terminal).unwrap();
            let page = held.group_of(&terminal).and_then(PaneGroup::chat).cloned();
            shell.apply_guarded(
                vec![Command::ClosePane {
                    pane: page.unwrap(),
                }],
                cx,
            );
        });
        assert_eq!(owners_of(&opened, TERMINAL), []);
    }

    #[gpui::test]
    fn a_row_s_page_has_no_console(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        open_row_page(&mut opened, "f1");
        run(&mut opened, ShellCommand::ToggleConsole);
        assert_eq!(owners_of(&opened, CONSOLE), []);
    }

    fn run_in(
        command: ShellCommand
    ) -> impl FnOnce(&mut super::ShellView, &mut gpui::Window, &mut gpui::Context<'_, super::ShellView>)
    {
        move |shell, window, cx| shell.run_shell_command(command, window, cx)
    }

    fn tab_holding(
        shell: &super::ShellView,
        kind: &str,
    ) -> Option<layout::TabId> {
        let pane = panes_of(shell, kind).pop()?;
        shell.state.layout().tab_of(&pane).map(layout::Tab::id)
    }
}
