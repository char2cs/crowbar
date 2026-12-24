use gpui::Context;
use layout::Command;
use panehost::Keyboard;
use protocol::PaneId;

use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(super) fn focus_pages(
        &mut self,
        focused: Vec<PaneId>,
        cx: &mut Context<'_, Self>,
    ) {
        for pane in focused {
            self.focus_page(pane, cx);
        }
    }

    fn focus_page(
        &mut self,
        pane: PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        if self.spared_pane(cx).as_ref() == Some(&pane) {
            self.state.keyboard.yield_to_pane();
            return self.sync(cx);
        }
        if self.state.host().is_panel(&pane) {
            self.state.keyboard.press_page(Keyboard::Panel(pane));
            return self.sync(cx);
        }
        self.state.keyboard.press_page(Keyboard::Pane);
        self.apply_guarded(vec![Command::FocusPane { pane }], cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, Window};
    use keymap::{ContextualCommand, ShellCommand};
    use layoutview::LayoutEvent;
    use protocol::{DocumentPath, OpenMode, PaneFrame, PaneOpen, PaneTypeId, Params};
    use store::DraftThread;

    use super::*;
    use crate::panes::strip::ide::tab::tab_looks::chat_of;
    use crate::panes::surface::kinds::core::core_panes::EDITOR;
    use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
    use crate::shell::shell_view::test_support::{
        Opened, in_modal, keys_after, listed, open_panel, own_keyboard_by_page, register_chat,
        tell_shell, view_of,
    };

    #[derive(Debug, Clone, Copy)]
    enum Step {
        Panel,
        Chat,
        Sync,
        Refresh,
        Background,
        ChatLeaves,
        TabWithdrawn,
        AnswerOpensATab,
        PanelOpensFile,
        Dialog,
        DialogClosed,
        StripTab,
        ListedTab,
        ShellPress,
        SearchKey,
        NewThreadModal,
        NewThreadDismissed,
        InTheModal,
        ChatsMode,
        SidebarHidden,
    }

    #[derive(Debug, Clone, Copy, PartialEq, Eq)]
    enum Holder {
        Panel,
        Chat,
        Neither,
    }

    type Held = (&'static str, &'static [Step], Holder);

    const HELD: &[Held] = &[
        ("a pressed panel", &[Step::Panel], Holder::Panel),
        (
            "kept over syncs, redraws and background answers",
            &[Step::Panel, Step::Sync, Step::Refresh, Step::Background],
            Holder::Panel,
        ),
        (
            "kept when the focused chat leaves by itself",
            &[Step::Panel, Step::ChatLeaves],
            Holder::Panel,
        ),
        (
            "kept when the panel opens a file",
            &[Step::Panel, Step::PanelOpensFile],
            Holder::Panel,
        ),
        (
            "kept when the focused tab is withdrawn",
            &[Step::AnswerOpensATab, Step::Panel, Step::TabWithdrawn],
            Holder::Panel,
        ),
        (
            "kept when an answer opens a tab",
            &[Step::Panel, Step::AnswerOpensATab],
            Holder::Panel,
        ),
        ("then the chat", &[Step::Panel, Step::Chat], Holder::Chat),
        (
            "the chat, then the panel",
            &[Step::Chat, Step::Panel, Step::Sync],
            Holder::Panel,
        ),
        (
            "lent to a dialog",
            &[Step::Panel, Step::Dialog],
            Holder::Neither,
        ),
        (
            "and back after it",
            &[Step::Panel, Step::Dialog, Step::DialogClosed],
            Holder::Panel,
        ),
        (
            "lent to the new-thread modal",
            &[Step::Panel, Step::NewThreadModal, Step::NewThreadDismissed],
            Holder::Panel,
        ),
        (
            "back after a press inside the modal",
            &[
                Step::Panel,
                Step::NewThreadModal,
                Step::InTheModal,
                Step::NewThreadDismissed,
            ],
            Holder::Panel,
        ),
        (
            "as a chat is",
            &[Step::Chat, Step::NewThreadModal, Step::NewThreadDismissed],
            Holder::Chat,
        ),
        (
            "a strip tab takes it",
            &[Step::Panel, Step::StripTab],
            Holder::Neither,
        ),
        (
            "a listed tab gives it to its page",
            &[Step::Panel, Step::ListedTab],
            Holder::Chat,
        ),
        (
            "a native field takes it",
            &[Step::Panel, Step::ShellPress],
            Holder::Neither,
        ),
        (
            "the search key takes it",
            &[Step::Panel, Step::SearchKey],
            Holder::Neither,
        ),
        (
            "another sidebar mode takes it",
            &[Step::Panel, Step::ChatsMode],
            Holder::Chat,
        ),
        (
            "a closed sidebar takes it",
            &[Step::Panel, Step::SidebarHidden],
            Holder::Chat,
        ),
    ];

    struct Desk {
        opened: Opened,
        panel: PaneId,
    }

    type Acted<'a, 'b> = (&'a mut Window, &'a mut Context<'b, ShellView>);

    fn desk(cx: &mut TestAppContext) -> Desk {
        let mut opened = listed(cx);
        register_chat(&mut opened);
        let panel = open_panel(&mut opened);
        own_keyboard_by_page(&mut opened);
        Desk { opened, panel }
    }

    fn press(
        desk: &mut Desk,
        pane: &PaneId,
    ) {
        let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        let message = panehost::IpcMessage {
            pane: pane.clone(),
            text,
        };
        let shell = desk.opened.shell.clone();
        shell.update_in(&mut desk.opened.window, |shell, window, cx| {
            shell.on_ipc(message, window, cx);
        });
    }

    fn open_a_file(desk: &mut Desk) {
        let frame = PaneFrame::Open(PaneOpen {
            type_id: PaneTypeId::new(EDITOR).unwrap(),
            params: Params::default(),
            file: Some(DocumentPath::new("src/a.ts").unwrap()),
            url: None,
            mode: OpenMode::Kept,
        });
        let panel = desk.panel.clone();
        tell_shell(&mut desk.opened, (&panel, frame));
    }

    fn press_in_the_modal(desk: &mut Desk) {
        let modal = in_modal(&desk.opened).expect("a modal");
        press(desk, &modal);
    }

    fn act(
        desk: &mut Desk,
        step: Step,
    ) {
        let (panel, chat) = (desk.panel.clone(), desk.opened.pane.clone());
        match step {
            Step::Panel => press(desk, &panel),
            Step::Chat => press(desk, &chat),
            Step::InTheModal => press_in_the_modal(desk),
            Step::PanelOpensFile => open_a_file(desk),
            Step::DialogClosed => desk.opened.window.simulate_keystrokes("escape"),
            step => act_on_shell(desk, step),
        }
        desk.opened.window.run_until_parked();
    }

    fn act_on_shell(
        desk: &mut Desk,
        step: Step,
    ) {
        let chat = desk.opened.pane.clone();
        let shell = desk.opened.shell.clone();
        shell.update_in(&mut desk.opened.window, |shell, window, cx| {
            behind_the_user(shell, (step, &chat), cx);
            over_the_shell(shell, step, (window, cx));
            on_the_chrome(shell, (step, &chat), (window, cx));
        });
    }

    fn behind_the_user(
        shell: &mut ShellView,
        (step, chat): (Step, &PaneId),
        cx: &mut Context<'_, ShellView>,
    ) {
        match step {
            Step::Sync => shell.sync(cx),
            Step::Refresh => shell.refresh(cx),
            Step::Background => answer_late(shell, chat, cx),
            Step::ChatLeaves => let_the_chat_leave(shell, chat, cx),
            Step::TabWithdrawn => withdraw(shell, cx),
            _ => {},
        }
    }

    fn answer_late(
        shell: &mut ShellView,
        chat: &PaneId,
        cx: &mut Context<'_, ShellView>,
    ) {
        let address = "https://a.test/next";
        shell.state.save_address(chat.clone(), address);
        shell.refresh(cx);
    }

    fn let_the_chat_leave(
        shell: &mut ShellView,
        chat: &PaneId,
        cx: &mut Context<'_, ShellView>,
    ) {
        let thread = shell.state.layout().pane(chat).and_then(chat_of);
        let thread = thread.unwrap_or_default().to_owned();
        shell.close_departed((&[thread], &[]), cx);
    }

    fn withdraw(
        shell: &mut ShellView,
        cx: &mut Context<'_, ShellView>,
    ) {
        let focused = shell.state.showing().and_then(|tab| tab.focused().cloned());
        let close = vec![Command::ClosePane {
            pane: focused.expect("a focused tab"),
        }];
        shell.guard(Closing::Withdrawn(close).into(), cx);
    }

    fn answer() -> store::Outcome {
        store::Outcome::OpenIdeTab {
            extension: "git".into(),
            tab: "review".into(),
            params: Vec::new(),
        }
    }

    fn over_the_shell(
        shell: &mut ShellView,
        step: Step,
        (window, cx): Acted<'_, '_>,
    ) {
        match step {
            Step::SearchKey => shell.run_contextual(ContextualCommand::Search, window, cx),
            Step::NewThreadDismissed => {
                shell.run_shell_command(ShellCommand::DismissNewThread, window, cx);
            },
            Step::NewThreadModal => shell.open_new_thread(&draft(), window, cx),
            Step::AnswerOpensATab => shell.on_data_outcome(answer(), window, cx),
            _ => {},
        }
    }

    fn draft() -> DraftThread {
        DraftThread {
            id: "draft-b".into(),
            space: "p1".into(),
            folder: "f".into(),
            parent: String::new(),
            mode: store::footer::Mode::New,
        }
    }

    fn on_the_chrome(
        shell: &mut ShellView,
        (step, chat): (Step, &PaneId),
        acted: Acted<'_, '_>,
    ) {
        match step {
            Step::Dialog => ask_a_name(shell, chat, acted),
            Step::StripTab => press_a_strip_tab(shell, chat, acted),
            Step::ListedTab => press_a_listed_tab(shell, chat, acted),
            Step::ShellPress => press_a_native_field(shell, acted),
            Step::ChatsMode => show_the_chats(shell, acted),
            Step::SidebarHidden => hide_the_sidebar(shell, acted),
            _ => {},
        }
    }

    fn ask_a_name(
        shell: &mut ShellView,
        chat: &PaneId,
        (window, cx): Acted<'_, '_>,
    ) {
        shell.ask_rename((chat, "name"), window, cx);
    }

    fn press_a_strip_tab(
        shell: &mut ShellView,
        chat: &PaneId,
        (window, cx): Acted<'_, '_>,
    ) {
        let strip = LayoutEvent::StripFocus { pane: chat.clone() };
        shell.on_layout(&strip, window, cx);
    }

    fn press_a_listed_tab(
        shell: &mut ShellView,
        chat: &PaneId,
        (window, cx): Acted<'_, '_>,
    ) {
        shell.on_shell_pressed(&gpui::MouseDownEvent::default(), window, cx);
        let focus = Command::FocusPane { pane: chat.clone() };
        shell.apply_from_strip(&[focus], cx);
        shell.on_shell_released(&gpui::MouseUpEvent::default(), window, cx);
    }

    fn press_a_native_field(
        shell: &mut ShellView,
        (window, cx): Acted<'_, '_>,
    ) {
        shell.on_shell_pressed(&gpui::MouseDownEvent::default(), window, cx);
        window.focus(&cx.focus_handle(), cx);
        shell.on_shell_released(&gpui::MouseUpEvent::default(), window, cx);
    }

    fn show_the_chats(
        shell: &mut ShellView,
        (_, cx): Acted<'_, '_>,
    ) {
        shell.sidebar.update(cx, |sidebar, cx| {
            sidebar.choose_mode(sidebar::Mode::Chats, cx);
        });
    }

    fn hide_the_sidebar(
        shell: &mut ShellView,
        (window, cx): Acted<'_, '_>,
    ) {
        let sidebar = shell.sidebar.clone();
        sidebar.update(cx, |sidebar, cx| sidebar.toggle(window, cx));
    }

    fn keys_in(
        desk: &mut Desk,
        pane: &PaneId,
    ) -> bool {
        let keys = desk.opened.mock.calls().iter().fold(None, keys_after);
        keys == Some(view_of(&mut desk.opened, pane))
    }

    fn holder(desk: &mut Desk) -> Holder {
        let (panel, chat) = (desk.panel.clone(), desk.opened.pane.clone());
        if keys_in(desk, &panel) {
            return Holder::Panel;
        }
        let shell = desk.opened.shell.clone();
        let shown = shell.read_with(&desk.opened.window, |shell, _| {
            shell.state.layout().pane(&chat).is_some()
        });
        if shown && keys_in(desk, &chat) {
            return Holder::Chat;
        }
        Holder::Neither
    }

    fn holder_after(
        cx: &mut TestAppContext,
        steps: &[Step],
    ) -> Holder {
        let mut desk = desk(cx);
        for step in steps {
            act(&mut desk, *step);
        }
        holder(&mut desk)
    }

    #[gpui::test]
    fn the_keyboard_is_where_the_user_last_put_it(cx: &mut TestAppContext) {
        let seen = HELD
            .iter()
            .map(|(name, steps, wanted)| (*name, holder_after(cx, steps), *wanted));
        let wrong: Vec<_> = seen.filter(|(_, held, wanted)| held != wanted).collect();
        assert!(wrong.is_empty(), "{wrong:?}");
    }

    fn focused(desk: &Desk) -> Option<PaneId> {
        desk.opened
            .shell
            .read_with(&desk.opened.window, |shell, _| {
                shell.state.showing().and_then(|tab| tab.focused().cloned())
            })
    }

    #[gpui::test]
    fn pressing_a_panel_leaves_the_layout_s_focus(cx: &mut TestAppContext) {
        let mut desk = desk(cx);
        let before = focused(&desk);
        act(&mut desk, Step::Panel);
        assert_eq!(focused(&desk), before);
        assert!(before.is_some(), "a focused pane");
    }
}
