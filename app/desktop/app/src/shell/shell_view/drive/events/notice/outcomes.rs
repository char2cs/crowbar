use std::path::PathBuf;

use gpui::Context;
use keymap::ShellCommand;
use layout::Command;
use layoutview::LayoutView;
use protocol::{CommandId, ExtensionId, PaneId, Params};

use crate::shell::shell_view::ShellView;

type PageHover = fn(&mut LayoutView, &PaneId, &mut Context<'_, LayoutView>);

const PAGE_HOVER: [PageHover; 2] = [LayoutView::page_left, LayoutView::page_entered];
use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
use crate::shell::shell_state::bridge::host::event::outcome::Outcome;
use crate::shell::shell_state::bridge::host::event::slot_requests::SlotRequests;

type Hovers = Vec<(PaneId, bool)>;

const EXTENSION_SETTINGS: &str = "settings.extensions.";

impl ShellView {
    fn focus_pages(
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
            self.state.keyboard.give_to_panel(pane);
            return self.sync(cx);
        }
        self.state.keyboard.give_to_pane();
        self.apply_guarded(vec![Command::FocusPane { pane }], cx);
    }

    fn follow_pages(
        &mut self,
        (focused, opens): (Vec<PaneId>, Vec<Command>),
        cx: &mut Context<'_, Self>,
    ) {
        self.following_focus(cx, |this, cx| {
            this.focus_pages(focused, cx);
            this.open_for_pages(opens, cx);
        });
    }

    fn open_for_pages(
        &mut self,
        opens: Vec<Command>,
        cx: &mut Context<'_, Self>,
    ) {
        if opens.is_empty() {
            return;
        }
        self.state.apply_unasked(opens);
        self.refresh(cx);
    }

    fn serve_mounted(
        &mut self,
        mounted: &[PaneId],
        (slots, documents): (SlotRequests, Vec<DocumentRequest>),
        cx: &mut Context<'_, Self>,
    ) {
        self.halt_mounted(mounted);
        self.serve_slots(mounted, slots, cx);
        self.serve_page_documents(mounted, documents, cx);
    }

    fn report_hover(
        &mut self,
        hover: Hovers,
        cx: &mut Context<'_, Self>,
    ) {
        let reports = hover
            .into_iter()
            .filter_map(|(pane, hovered)| Some((PAGE_HOVER.get(usize::from(hovered))?, pane)));
        for (report, pane) in reports {
            self.layout.update(cx, |view, cx| report(view, &pane, cx));
        }
    }

    pub(crate) fn apply_outcome(
        &mut self,
        outcome: Outcome,
        cx: &mut Context<'_, Self>,
    ) {
        let Outcome {
            titles_changed,
            dirty_changed,
            hover,
            focused,
            opens,
            commands,
            pages,
            loaded,
            picks,
            settings,
            mounted,
            documents,
            heights,
            dropped,
            slots,
            asked,
            ..
        } = outcome;
        self.serve_mounted(&mounted, (slots, documents), cx);
        self.store_pane_settings(settings);
        self.finish_picks(picks, cx);
        self.show_addresses(pages, cx);
        self.report_hover(hover, cx);
        self.follow_pages((focused, opens), cx);
        self.fit_modals(&heights, cx);
        self.serve_page_commands(commands, cx);
        self.open_dropped(dropped, cx);
        self.post_page_calls(asked);
        if dirty_changed {
            send(&self.requests, ShellRequest::ResumeClosing);
        }
        if titles_changed {
            self.open_started_composers();
            self.refresh(cx);
        }
        self.state.publish_tabs();
        self.run_deferred_agents(&loaded, cx);
    }

    fn open_dropped(
        &mut self,
        dropped: Vec<(PaneId, Vec<PathBuf>)>,
        cx: &mut Context<'_, Self>,
    ) {
        if dropped.is_empty() {
            return;
        }
        for (onto, paths) in dropped {
            self.drop_host_files((&paths, &onto));
        }
        self.refresh(cx);
    }

    fn run_deferred_agents(
        &mut self,
        loaded: &[PaneId],
        cx: &mut Context<'_, Self>,
    ) {
        for pane in loaded {
            self.run_deferred_agent(pane, cx);
        }
    }

    fn show_addresses(
        &self,
        pages: Vec<(PaneId, String)>,
        cx: &mut Context<'_, Self>,
    ) {
        for (pane, address) in pages {
            self.source.bars().show_address(&pane, &address, cx);
        }
    }

    fn serve_page_commands(
        &mut self,
        commands: Vec<(PaneId, CommandId)>,
        cx: &mut Context<'_, Self>,
    ) {
        let heard: Vec<_> = commands
            .into_iter()
            .filter(|asked| self.may_ask(asked, cx))
            .collect();
        for (sender, command) in heard {
            self.serve_page_command(sender, &command, cx);
        }
    }

    fn serve_page_command(
        &mut self,
        sender: PaneId,
        id: &CommandId,
        cx: &mut Context<'_, Self>,
    ) {
        if self.run_named_from(&sender, (id.as_str(), Params::default()), cx) {
            return;
        }
        self.focus_pages(vec![sender], cx);
        if let Some(command) = ShellCommand::parse(id.as_str()) {
            send(&self.requests, ShellRequest::Command(command));
        }
        if let Some(slot) = keymap::project_slot_of_command(id.as_str()) {
            send(&self.requests, ShellRequest::SelectProject(slot));
        }
        if let Some(command) = keymap::ContextualCommand::parse(id.as_str()) {
            send(&self.requests, ShellRequest::Contextual(command));
        }
        if let Some(extension) = settings_target(id.as_str()) {
            let request = ShellRequest::ExtensionSettings(extension.into());
            send(&self.requests, request);
        }
    }
}

fn settings_target(command: &str) -> Option<ExtensionId> {
    let named = command.strip_prefix(EXTENSION_SETTINGS)?;
    ExtensionId::new(named)
        .inspect_err(|error| tracing::debug!(%error, "a page named no extension's settings"))
        .ok()
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, Window};
    use layoutview::LayoutEvent;
    use protocol::{DocumentPath, OpenMode, PaneFrame, PaneOpen, PaneTypeId, Params, encode};
    use store::DraftThread;

    use super::*;
    use crate::panes::strip::ide::tab::tab_looks::chat_of;
    use crate::panes::surface::kinds::core::core_panes::EDITOR;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::{
        Opened, PLACED, in_modal, open_panel, open_started_shell, own_keyboard_by_page,
        register_chat, view_of,
    };
    use crate::shell::shell_view::test_support::{SPACE, listed, tell_shell};
    use crate::shell::shell_view::test_support::{keys_after, panes_of};
    use crate::system::test_support::GIT_REVIEW;
    use crate::system::test_support::{open_chat_beside, sync_shown};

    fn shows(call: &webview::Call) -> bool {
        let webview::Call::SetVisibility { visibility, .. } = call else {
            return false;
        };
        *visibility == webview::Visibility::Shown
    }

    fn shown_pages(opened: &Opened) -> usize {
        opened
            .mock
            .calls()
            .iter()
            .filter(|call| shows(call))
            .count()
    }

    fn open_files(
        shell: &mut ShellView,
        pane: &PaneId,
    ) {
        let layout = shell.state.layout();
        let chat = layout.pane(pane).and_then(chat_of);
        let chat = chat.unwrap_or_default().to_owned();
        for file in ["src/a.ts", "src/pricing.ts"] {
            shell
                .state
                .open_spec(PaneSpec::editor(&chat, file).unwrap());
        }
    }

    fn with_files_open(cx: &mut TestAppContext) -> Opened {
        let mut opened = open_started_shell(cx);
        let pane = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_files(shell, &pane);
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
        assert!(
            shown_pages(&opened) > 0,
            "the shown file's page is on screen"
        );
        opened
    }

    fn pages_shown_by_an_open(
        cx: &mut TestAppContext,
        (file, mode): (&str, OpenMode),
    ) -> usize {
        let mut opened = with_files_open(cx);
        let before = shown_pages(&opened);
        let frame = PaneFrame::Open(PaneOpen {
            type_id: PaneTypeId::new(EDITOR).unwrap(),
            params: Params::default(),
            file: Some(DocumentPath::new(file).unwrap()),
            url: None,
            mode,
        });
        let message = panehost::IpcMessage {
            pane: opened.pane.clone(),
            text: encode(&frame).unwrap(),
        };
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.on_ipc(message, window, cx);
            });
        opened.window.run_until_parked();
        shown_pages(&opened) - before
    }

    #[gpui::test]
    fn a_page_s_open_puts_the_file_on_screen_whether_new_or_already_open(cx: &mut TestAppContext) {
        let cases = [
            ("a new file, previewed", "src/b.ts", OpenMode::Preview),
            ("a new file, kept", "src/b.ts", OpenMode::Kept),
            ("an open file, previewed", "src/a.ts", OpenMode::Preview),
            ("an open file, kept", "src/a.ts", OpenMode::Kept),
        ];
        for (name, file, mode) in cases {
            assert!(pages_shown_by_an_open(cx, (file, mode)) > 0, "{name}");
        }
    }

    fn open_a_browser(
        shell: &mut ShellView,
        chat: &PaneId,
    ) {
        let spec = PaneSpec::agent_browser("b1", "t1", Some("https://a.test/")).unwrap();
        shell.state.open_spec_onto((spec, chat));
        sync_shown(&mut shell.state);
    }

    fn browser_view(opened: &Opened) -> webview::Id {
        let views = opened.mock.calls().into_iter();
        let mut browsers = views.filter_map(|call| match call {
            webview::Call::Create {
                id,
                kind: webview::Kind::Browser,
                ..
            } => Some(id),
            _ => None,
        });
        browsers.next().expect("the browser's view")
    }

    fn drop_on_the_browser(opened: &mut Opened) {
        let dropped = webview::PageEvent::FilesDropped {
            paths: vec!["/a/notes.md".into()],
            x: 1.0,
            y: 2.0,
        };
        opened
            .mock
            .simulate_page(browser_view(opened), dropped)
            .unwrap();
        opened.window.run_until_parked();
    }

    fn editor_groups(shell: &ShellView) -> Vec<PaneId> {
        let editors = panes_of(shell, EDITOR);
        let groups = editors.iter().filter_map(|editor| {
            let group = shell.state.showing()?.group_of(editor)?;
            group.chat().cloned()
        });
        groups.collect()
    }

    #[gpui::test]
    fn a_file_dropped_on_a_browser_page_opens_in_the_browser_s_group(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let chat = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, _| {
            open_a_browser(shell, &chat);
        });
        drop_on_the_browser(&mut opened);
        let held_by = opened
            .shell
            .read_with(&opened.window, |shell, _| editor_groups(shell));
        assert_eq!(held_by, [chat], "one editor, in the browser's group");
    }

    fn focus_and_keys(opened: &mut Opened) -> (Option<PaneId>, Option<webview::Id>) {
        let focused = opened.shell.read_with(&opened.window, |shell, _| {
            shell.state.showing().and_then(|tab| tab.focused().cloned())
        });
        (focused, opened.mock.calls().iter().fold(None, keys_after))
    }

    #[gpui::test]
    fn a_native_press_into_a_browser_page_moves_focus_and_the_keyboard_from_its_chat(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let chat = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_a_browser(shell, &chat);
            let focus = Command::FocusPane { pane: chat.clone() };
            shell.apply_guarded(vec![focus], cx);
        });
        own_keyboard_by_page(&mut opened);
        let site = browser_view(&opened);
        let browser = opened.shell.read_with(&opened.window, |shell, _| {
            let panes = shell.state.showing().map(layout::Tab::pane_ids);
            panes.into_iter().flatten().find(|pane| *pane != chat)
        });
        let before = focus_and_keys(&mut opened);
        let pressed = webview::PageEvent::Pressed;
        opened.mock.simulate_page(site, pressed).unwrap();
        opened.window.run_until_parked();
        assert_eq!(before.0, Some(chat), "the chat had focus");
        assert_ne!(before.1, Some(site), "the site had no keys");
        assert_eq!(focus_and_keys(&mut opened), (browser, Some(site)));
    }

    #[gpui::test]
    fn a_page_command_acts_on_the_chat_of_the_page_that_sent_it(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let first = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_chat_beside(&mut shell.state, "t2");
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
        let command = CommandId::new("git.openReview").unwrap();
        let message = panehost::IpcMessage {
            pane: first.clone(),
            text: encode(&PaneFrame::RunCommand { command }).unwrap(),
        };
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.on_ipc(message, window, cx);
            });
        opened.window.run_until_parked();
        let chat = opened.shell.read_with(&opened.window, |shell, _| {
            let review = panes_of(shell, GIT_REVIEW).remove(0);
            let group = shell.state.showing()?.group_of(&review)?;
            group.chat().cloned()
        });
        assert_eq!(chat, Some(first));
    }

    const GIT_CONTRIBUTIONS: &str = r#"{"extensions":[{"id":"git","name":"Git"}]}"#;
    const GIT_RECORDS: &str = r#"{"extensions":[{"id":"git","desired":"enabled","state":"running"}],"safeMode":{"active":false,"blamed":[]}}"#;

    const CASES: [(&str, bool); 4] = [
        ("settings.extensions.git", true),
        ("settings.extensions.", false),
        ("settings.extensions.Git", false),
        ("settings.extensions.git.more", false),
    ];

    fn settings_after_a_page_runs(
        cx: &mut TestAppContext,
        command: &str,
    ) -> (bool, bool) {
        let mut opened = listed(cx);
        opened.shell.update(&mut opened.window, |shell, _| {
            let registry = (GIT_CONTRIBUTIONS, GIT_RECORDS);
            shell.data.list_extension_folder((SPACE, "f"), registry);
        });
        opened.window.run_until_parked();
        let tabs = |opened: &Opened| {
            let read = |shell: &ShellView, _: &gpui::App| shell.state.layout().tabs().to_vec();
            opened.shell.read_with(&opened.window, read)
        };
        let before = tabs(&opened);
        let pane = opened.pane.clone();
        let command = CommandId::new(command).unwrap();
        tell_shell(&mut opened, (&pane, PaneFrame::RunCommand { command }));
        let page = opened.window.debug_bounds("settings-page-extension-git");
        (page.is_some(), tabs(&opened) != before)
    }

    #[gpui::test]
    fn a_page_opens_only_the_settings_page_of_a_well_named_extension(cx: &mut TestAppContext) {
        for (command, opens) in CASES {
            let seen = settings_after_a_page_runs(cx, command);
            assert_eq!(seen, (opens, opens), "{command}");
        }
    }

    #[derive(Debug, Clone, Copy)]
    enum Step {
        Panel,
        Chat,
        Sync,
        Refresh,
        Background,
        ChatLeaves,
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

    fn act(
        desk: &mut Desk,
        step: Step,
    ) {
        let (panel, chat) = (desk.panel.clone(), desk.opened.pane.clone());
        match step {
            Step::Panel => press(desk, &panel),
            Step::Chat => press(desk, &chat),
            Step::InTheModal => {
                let modal = in_modal(&desk.opened).expect("a modal");
                press(desk, &modal);
            },
            Step::PanelOpensFile => {
                let frame = PaneFrame::Open(PaneOpen {
                    type_id: PaneTypeId::new(EDITOR).unwrap(),
                    params: Params::default(),
                    file: Some(DocumentPath::new("src/a.ts").unwrap()),
                    url: None,
                    mode: OpenMode::Kept,
                });
                tell_shell(&mut desk.opened, (&panel, frame));
            },
            Step::DialogClosed => desk.opened.window.simulate_keystrokes("escape"),
            step => act_on_shell(desk, step),
        }
        desk.opened.window.run_until_parked();
    }

    type Acted<'a, 'b> = (&'a mut Window, &'a mut Context<'b, ShellView>);

    fn act_on_shell(
        desk: &mut Desk,
        step: Step,
    ) {
        let chat = desk.opened.pane.clone();
        let shell = desk.opened.shell.clone();
        shell.update_in(&mut desk.opened.window, |shell, window, cx| {
            behind_the_user(shell, step, (&chat, cx));
            over_the_shell(shell, step, (&chat, (window, cx)));
            on_the_chrome(shell, step, (&chat, (window, cx)));
        });
    }

    fn behind_the_user(
        shell: &mut ShellView,
        step: Step,
        (chat, cx): (&PaneId, &mut Context<'_, ShellView>),
    ) {
        match step {
            Step::Sync => shell.sync(cx),
            Step::Refresh => shell.refresh(cx),
            Step::Background => {
                let address = "https://a.test/next";
                shell.state.save_address(chat.clone(), address);
                shell.refresh(cx);
            },
            Step::ChatLeaves => {
                let thread = shell.state.layout().pane(chat).and_then(chat_of);
                let thread = thread.unwrap_or_default().to_owned();
                shell.close_departed((&[thread], &[]), cx);
            },
            _ => {},
        }
    }

    fn over_the_shell(
        shell: &mut ShellView,
        step: Step,
        (chat, (window, cx)): (&PaneId, Acted<'_, '_>),
    ) {
        match step {
            Step::Dialog => shell.ask_rename((chat, "name"), window, cx),
            Step::SearchKey => {
                let search = keymap::ContextualCommand::Search;
                shell.run_contextual(search, window, cx);
            },
            Step::NewThreadDismissed => {
                shell.run_shell_command(ShellCommand::DismissNewThread, window, cx);
            },
            Step::NewThreadModal => {
                let draft = DraftThread {
                    id: "draft-b".into(),
                    space: "p1".into(),
                    folder: "f".into(),
                    parent: String::new(),
                    mode: store::footer::Mode::New,
                };
                shell.open_new_thread(&draft, window, cx);
            },
            _ => {},
        }
    }

    fn on_the_chrome(
        shell: &mut ShellView,
        step: Step,
        (chat, (window, cx)): (&PaneId, Acted<'_, '_>),
    ) {
        match step {
            Step::StripTab => {
                let strip = LayoutEvent::StripFocus { pane: chat.clone() };
                shell.on_layout(&strip, window, cx);
            },
            Step::ListedTab => {
                press_the_shell(shell, (window, cx));
                let focus = Command::FocusPane { pane: chat.clone() };
                shell.apply_from_strip(&[focus], cx);
                release_the_shell(shell, (window, cx));
            },
            Step::ShellPress => {
                press_the_shell(shell, (window, cx));
                window.focus(&cx.focus_handle(), cx);
                release_the_shell(shell, (window, cx));
            },
            _ => beside_the_tabs(shell, step, (window, cx)),
        }
    }

    fn beside_the_tabs(
        shell: &mut ShellView,
        step: Step,
        (window, cx): Acted<'_, '_>,
    ) {
        let sidebar = shell.sidebar.clone();
        sidebar.update(cx, |sidebar, cx| match step {
            Step::ChatsMode => sidebar.choose_mode(sidebar::Mode::Chats, cx),
            Step::SidebarHidden => sidebar.toggle(window, cx),
            _ => {},
        });
    }

    fn press_the_shell(
        shell: &mut ShellView,
        (window, cx): Acted<'_, '_>,
    ) {
        shell.on_shell_pressed(&gpui::MouseDownEvent::default(), window, cx);
    }

    fn release_the_shell(
        shell: &mut ShellView,
        (window, cx): Acted<'_, '_>,
    ) {
        shell.on_shell_released(&gpui::MouseUpEvent::default(), window, cx);
    }

    fn holder(desk: &mut Desk) -> Holder {
        let chat = desk.opened.pane.clone();
        let panel = desk.panel.clone();
        let keys = desk.opened.mock.calls().iter().fold(None, keys_after);
        let in_panel = keys == Some(view_of(&mut desk.opened, &panel));
        if in_panel {
            return Holder::Panel;
        }
        let in_chat = desk
            .opened
            .shell
            .read_with(&desk.opened.window, |shell, _| {
                shell.state.layout().pane(&chat).is_some()
            })
            && keys == Some(view_of(&mut desk.opened, &chat));
        if in_chat {
            return Holder::Chat;
        }
        Holder::Neither
    }

    #[gpui::test]
    fn the_keyboard_is_where_the_user_last_put_it(cx: &mut TestAppContext) {
        let mut wrong = Vec::new();
        for (name, steps, wanted) in HELD {
            let mut desk = desk(cx);
            steps.iter().for_each(|step| act(&mut desk, *step));
            let held = holder(&mut desk);
            if held != *wanted {
                wrong.push((*name, held));
            }
        }
        assert!(wrong.is_empty(), "{wrong:?}");
    }

    #[gpui::test]
    fn pressing_a_panel_leaves_the_layout_s_focus(cx: &mut TestAppContext) {
        let mut desk = desk(cx);
        let before = focus_and_keys(&mut desk.opened).0;
        act(&mut desk, Step::Panel);
        assert_eq!(focus_and_keys(&mut desk.opened).0, before);
        assert!(before.is_some(), "a focused pane");
    }
}
