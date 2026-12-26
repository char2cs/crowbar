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
type Picks = Vec<(PaneId, browser::PageUpdate)>;
type Addresses = Vec<(PaneId, String)>;

const EXTENSION_SETTINGS: &str = "settings.extensions.";

impl ShellView {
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
            let view = self.layout_holding(&pane).clone();
            view.update(cx, |view, cx| report(view, &pane, cx));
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
            closes,
            ..
        } = outcome;
        self.serve_mounted(&mounted, (slots, documents), cx);
        self.store_pane_settings(settings);
        self.serve_reports((picks, pages, hover), cx);
        self.follow_pages((focused, opens), cx);
        self.fit_modals(&heights, cx);
        self.serve_page_commands(commands, cx);
        self.open_dropped(dropped, cx);
        self.post_page_calls(asked);
        self.close_pips_of(&closes, cx);
        if dirty_changed {
            send(&self.requests, ShellRequest::ResumeClosing);
        }
        if titles_changed {
            self.open_started_composers(cx);
            self.refresh(cx);
        }
        self.state.publish_tabs();
        self.run_deferred_agents(&loaded, cx);
    }

    fn serve_reports(
        &mut self,
        (picks, pages, hover): (Picks, Addresses, Hovers),
        cx: &mut Context<'_, Self>,
    ) {
        self.finish_picks(picks, cx);
        self.show_addresses(pages, cx);
        self.report_hover(hover, cx);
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
        let seat = self.seat_of_pane(&sender);
        self.state.take_seat(seat);
        if self.run_named_from(&sender, (id.as_str(), Params::default()), cx) {
            return;
        }
        self.focus_pages(vec![sender], cx);
        if let Some(command) = ShellCommand::parse(id.as_str()) {
            send(&self.requests, ShellRequest::Command(seat, command));
        }
        if let Some(slot) = keymap::project_slot_of_command(id.as_str()) {
            send(&self.requests, ShellRequest::SelectProject(slot));
        }
        if let Some(command) = keymap::ContextualCommand::parse(id.as_str()) {
            send(&self.requests, ShellRequest::Contextual(seat, command));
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
    use gpui::TestAppContext;
    use protocol::{DocumentPath, OpenMode, PaneFrame, PaneOpen, PaneTypeId, Params, encode};

    use super::*;
    use crate::panes::strip::ide::tab::tab_looks::chat_of;
    use crate::panes::surface::kinds::core::core_panes::EDITOR;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::{
        Opened, PLACED, open_started_shell, own_keyboard_by_page,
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
}
