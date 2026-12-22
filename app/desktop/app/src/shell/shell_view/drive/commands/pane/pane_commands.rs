use std::rc::Rc;

use gpui::{App, Context, Window};
use layout::Command;

use crate::shell::shell_state::session::reopened::Reopened;
use crate::shell::shell_view::ShellView;

mod extension_tabs;
mod files;
mod reveal_event;
use crate::panes::strip::tracking::focus::focused_chat::{chat_of_pane, focused_chat_pane};
use crate::panes::strip::tracking::focus::group_focus;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;

impl ShellView {
    pub(crate) fn reopen_closed_tab(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        match self.state.reopen_closed() {
            Reopened::Nothing => {},
            Reopened::File => self.refresh(cx),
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

    pub(crate) fn reopen_closed_file(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.state.reopen_closed_file() {
            self.refresh(cx);
        }
    }

    pub(crate) fn new_terminal(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.chat_for("a terminal") else {
            return;
        };
        let id = format!("t{}", self.state.serials().next_pane());
        self.open_spec(PaneSpec::terminal(&id, &chat, None), cx);
        let opened = self.state.showing().and_then(layout::Tab::focused).cloned();
        if let Some(pane) = opened {
            self.source.native().focus(&pane, window, cx);
        }
    }

    pub(crate) fn new_browser(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.chat_for("a browser") else {
            return;
        };
        let id = format!("b{}", self.state.serials().next_pane());
        let state = self.homepage_state();
        let spec = PaneSpec::browser(&id, &chat).map(|spec| PaneSpec { state, ..spec });
        self.open_spec(spec, cx);
    }

    pub(crate) fn new_file(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.chat_for("a new file") else {
            return;
        };
        let id = self.state.serials().next_pane();
        let name = self.state.free_untitled_name();
        self.open_spec(PaneSpec::untitled(&chat, (&id, &name)), cx);
    }

    pub(crate) fn toggle_editor(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let view = self.layout.read(cx);
        let toggle = self
            .state
            .showing()
            .and_then(|tab| group_focus::editor_toggle(tab, |pane| view.ide_shown(pane)));
        let Some(command) = toggle else {
            return;
        };
        if matches!(command, Command::FocusPane { .. }) {
            return self.following_focus(cx, |this, cx| this.apply_guarded(vec![command], cx));
        }
        self.apply_guarded(vec![command], cx);
    }

    pub(crate) fn toggle_console(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.chat_for("the console") else {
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

    pub(crate) fn chat_for(
        &self,
        what: &str,
    ) -> Option<String> {
        let layout = self.state.layout();
        let host = focused_chat_pane(layout, &self.state.space());
        let chat = host.and_then(|pane| chat_of_pane(layout, &pane));
        if chat.is_none() {
            tracing::info!("{what} needs a chat to be focused first");
        }
        chat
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
    use layout::{Command, EditorView, Layout, PaneGroup};
    use protocol::PaneId;

    use crate::panes::surface::kinds::core::core_panes::{
        BROWSER, CHAT, CONSOLE, TERMINAL, chat_params, chat_type,
    };
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::{Opened, open_shell};
    use crate::shell::shell_view::test_support::{
        keys_of, panes_of, review_command, run_extension, with_terminal,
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

    fn run(
        opened: &mut Opened,
        command: ShellCommand,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_shell_command(command, window, cx);
        });
        opened.window.run_until_parked();
    }

    fn layout_of(opened: &Opened) -> Layout {
        let read =
            |shell: &crate::shell::shell_view::drive::commands::pane::pane_commands::ShellView,
             _: &gpui::App| shell.state.layout().clone();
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
}
