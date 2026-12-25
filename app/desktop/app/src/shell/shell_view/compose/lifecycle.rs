use crate::shell::dialogs::modal::modal_runner::ModalRunner;
use crate::shell::dialogs::prompt::unsaved::queue::close_queue::CloseQueue;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::ports::file::byte_source::ByteSource;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::part::built::Built;
use crate::shell::shell_view::compose::assembly::part::children::build_children;
use crate::shell::shell_view::compose::assembly::part::shell_parts::ShellParts;
use crate::shell::shell_view::compose::assembly::part::watches::Watches;
use crate::shell::shell_view::drive::events::notice::first_run::first_run_state::FirstRunState;
use crate::shell::shell_view::drive::events::stream::backend;
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_memory::ThemeMemory;
use crate::shell::window::notice::readout::view::readout_state;
use gpui::Context;
use gpui::FocusHandle;
use gpui::Window;
use keymap::Keymap;
use std::path::Path;
use std::sync::Arc;
use store::SettingsAdapter;

const REVIEW_MARKS_FILE: &str = "review-viewed.json";

fn remove_imported(
    files: &dyn ByteSource,
    path: &Path,
) {
    if let Err(error) = files.remove_file(path) {
        tracing::warn!(%error, "the imported review marks could not be removed");
    }
}

impl ShellView {
    pub(crate) fn new(
        parts: ShellParts,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let (requests, queue) = (parts.requests.clone(), parts.queue.clone());
        let mut built = build_children(&parts, &requests, window, cx);
        built.subscriptions = Self::subscribe_children(&built, window, cx);
        let resync = cx.observe_in(&built.pane_area.cover, window, |this, _, window, cx| {
            this.close_theme_popover_under_a_modal(window, cx);
            this.check_swipe(cx);
            this.sync(cx);
        });
        built.subscriptions.push(resync);
        let regate = cx.observe(&built.startup, Self::follow_gate);
        built.subscriptions.push(regate);
        let mut view = Self::assemble(parts, built, requests, cx.focus_handle());
        view.begin(queue, window, cx);
        view
    }

    fn assemble(
        parts: ShellParts,
        built: Built,
        requests: async_channel::Sender<ShellRequest>,
        focus: FocusHandle,
    ) -> Self {
        Self {
            state: parts.state,
            link: parts.link,
            preferences_path: parts.preferences_path,
            sidebar: built.sidebar,
            tabs: built.tabs,
            tab_inputs: None,
            layout: built.layout,
            backdrop: built.backdrop,
            source: built.source,
            startup: built.startup,
            remote_folders: None,
            folder_import: None,
            file_prompt: None,
            name_prompt: None,
            new_thread: None,
            pane_modal: None,
            modal_runner: ModalRunner::default(),
            pairing: None,
            device_offer: None,
            first_run: FirstRunState::default(),
            closes: CloseQueue::default(),
            theme_popover: None,
            theme_memory: ThemeMemory::default(),
            focus,
            keymap: Keymap::defaults(),
            watches: Watches::default(),
            requests,
            data: built.data,
            data_queued: built.data_queued,
            settings_backend: built.settings_backend,
            readout: readout_state::ReadoutState::new(Arc::clone(&parts.ports.clock)),
            ports: parts.ports,
            notices: built.notices,
            backend: backend::watching(built.workspace),
            pane_area: built.pane_area,
            subscriptions: built.subscriptions,
        }
    }

    fn begin(
        &mut self,
        queue: async_channel::Receiver<ShellRequest>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        window.focus(&self.focus, cx);
        self.announce_start(cx);
        self.feed_known_phases(window, cx);
        self.spawn_tasks(queue, cx);
        self.listen_for_swipes(window, cx);
        self.attach_agent_peer();
        self.watch_keymap();
        self.refresh(cx);
        self.forward_bindings(window, cx);
        self.watch_appearance(cx);
        self.follow_system_appearance(window.appearance(), cx);
        self.watch_pane_settings();
        self.answer_sidebar_menu(cx);
        self.flush_settings_on_quit(cx);
        let marks = self.preferences_path.with_file_name(REVIEW_MARKS_FILE);
        self.watches.review_marks = Some(marks);
        self.follow_loaded_data(cx);
    }

    pub(crate) fn settings_backend(&self) -> Option<SettingsAdapter> {
        self.settings_backend.clone()
    }

    pub(crate) fn follow_loaded_data(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.update_landing(cx);
        self.remove_imported_review_marks(cx);
    }

    fn remove_imported_review_marks(
        &mut self,
        cx: &Context<'_, Self>,
    ) {
        if !self.data.local_spaces_synced() {
            return;
        }
        let Some(marks) = self.watches.review_marks.take() else {
            return;
        };
        let files = Arc::clone(&self.ports.bytes);
        cx.background_executor()
            .spawn(async move { remove_imported(files.as_ref(), &marks) })
            .detach();
    }

    fn flush_settings_on_quit(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let quit = cx.on_app_quit(|this, _| {
            this.settings_backend
                .iter()
                .for_each(SettingsAdapter::flush);
            std::future::ready(())
        });
        self.subscriptions.push(quit);
    }
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;
    use std::sync::Arc;

    use gpui::TestAppContext;
    use protocol::PaneId;

    use crate::shell::ports::file::byte_source::ByteSource as _;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::{
        Opened, open_shell, open_shell_keeping, open_shell_restoring,
    };
    use crate::system::test_support::MemoryFiles;

    #[gpui::test]
    fn a_new_shell_opens_without_a_modal_and_with_focus(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let (modal, focused) = opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                (shell.modal_open(cx), shell.focus.is_focused(window))
            });
        assert!(!modal, "modal");
        assert!(focused, "focus");
    }

    fn marks_at(
        opened: &mut Opened,
        written: Option<&str>,
    ) -> (Arc<MemoryFiles>, PathBuf) {
        let files = Arc::new(MemoryFiles::default());
        let path = PathBuf::from("/state/review-viewed.json");
        if let Some(text) = written {
            files.seed(&path, text);
        }
        let port = Arc::<MemoryFiles>::clone(&files);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.ports.bytes = port;
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
        (files, path)
    }

    fn synced(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.sync_projects();
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
    }

    fn watched(opened: &Opened) -> Option<PathBuf> {
        let read = |shell: &ShellView, _: &gpui::App| shell.watches.review_marks.clone();
        opened.shell.read_with(&opened.window, read)
    }

    #[gpui::test]
    fn the_review_marks_go_once_the_local_spaces_have_synced_and_not_before(
        cx: &mut TestAppContext
    ) {
        for written in [Some("{}"), None] {
            let mut opened = open_shell(&mut *cx);
            let (files, path) = marks_at(&mut opened, written);
            let before = files.read_bytes(&path).ok();
            synced(&mut opened);
            assert_eq!(before.is_some(), written.is_some(), "kept until then");
            assert!(files.read_bytes(&path).is_err(), "{written:?}");
            assert_eq!(watched(&opened), None, "asked once");
        }
    }

    const SAVED: &str = r#"{"version":4,"shown":{"":1},"tabs":[{"id":1,"title":"","space":"","panes":{"c":{"paneId":"c","type":"core.chat","params":{"threadId":"gone"},"state":{}},"e":{"paneId":"e","type":"core.editor","params":{"threadId":"gone"},"state":{"path":"a.md"}}},"tree":{"node":"leaf","chat":"c","tabs":["e"],"active":"e","pinned":0,"editorOpen":true,"chatSelected":false},"focused":"e"}]}"#;

    fn noticed(opened: &mut Opened) -> [bool; 2] {
        opened.window.run_until_parked();
        opened.shell.read_with(&opened.window, |shell, _| {
            [says_gone(shell, "c"), says_gone(shell, "e")]
        })
    }

    fn tab_labels(opened: &Opened) -> Vec<String> {
        opened.shell.read_with(&opened.window, |shell, _| {
            let views = shell.tab_views(&shell.state.space(), shell.tab_scope());
            let members = views.into_iter().flat_map(|tab| tab.members);
            members.map(|member| member.label.to_string()).collect()
        })
    }

    fn says_gone(
        shell: &ShellView,
        pane: &str,
    ) -> bool {
        let native = shell.source.native();
        let pane = PaneId::new(pane).unwrap();
        native.gone.sentence(&pane, native.editors()).is_some()
    }

    fn told(
        opened: &mut Opened,
        arrive: fn(&store::Store),
    ) -> [bool; 2] {
        opened.shell.update(&mut opened.window, |shell, cx| {
            arrive(&shell.data);
            cx.notify();
        });
        noticed(opened)
    }

    fn first_sync(data: &store::Store) {
        data.list_projects(&["p1"]);
        data.sync_projects();
    }

    fn thread_arrives(data: &store::Store) {
        data.list_chat(("p1", "gone"), "back");
    }

    fn a_host_still_connecting(data: &store::Store) {
        data.pair_host("box", &["q"]);
        first_sync(data);
    }

    #[gpui::test]
    fn a_restored_pane_of_a_thread_that_is_not_there_says_so_until_it_appears(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell_restoring(cx, SAVED);
        assert_eq!(noticed(&mut opened), [false, false], "nothing heard yet");
        assert_eq!(told(&mut opened, first_sync), [true, true], "gone");
        assert_eq!(tab_labels(&opened), [store::UNTITLED_CHAT], "not loading");
        assert_eq!(told(&mut opened, thread_arrives), [false, false], "back");
    }

    #[gpui::test]
    fn nothing_is_said_while_a_host_is_not_heard_in_full(cx: &mut TestAppContext) {
        let mut opened = open_shell_restoring(cx, SAVED);
        assert_eq!(told(&mut opened, a_host_still_connecting), [false, false]);
    }

    const EMPTY: &str = r#"{"version":4,"shown":{},"tabs":[]}"#;

    type Arrival = fn(&store::Store);

    fn hears(
        opened: &mut Opened,
        arrive: Arrival,
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            arrive(&shell.data);
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
    }

    fn hears_but_keeps_its_panes(
        opened: &mut Opened,
        arrive: Arrival,
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            arrive(&shell.data);
            shell.data.take_departed_chats();
            shell.data.take_departed_projects();
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
    }

    fn pane_on(
        pane: &str,
        kind: &str,
        chat: &str,
    ) -> layout::Command {
        let instance = layout::PaneInstance {
            pane_id: PaneId::new(pane).unwrap(),
            type_id: protocol::PaneTypeId::new(kind).unwrap(),
            params: protocol::Params::default().with("threadId", chat).unwrap(),
            state: protocol::PaneState::new(serde_json::json!({"path": "a.rs"})).unwrap(),
        };
        layout::Command::OpenPane {
            tab: layout::TabId(1),
            instance,
            placement: None,
        }
    }

    fn open_during_the_run(
        cx: &mut TestAppContext,
        chat: &str,
    ) -> Opened {
        let mut opened = open_shell_restoring(cx, EMPTY);
        hears(&mut opened, listed_t9);
        let tab = layout::Command::AddTab {
            id: layout::TabId(1),
            title: String::new(),
            space: layout::SpaceId::new(""),
        };
        let held = [
            tab,
            pane_on("c", "core.chat", chat),
            pane_on("e", "core.editor", chat),
        ];
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.apply(held.into());
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
        opened
    }

    fn listed_t9(data: &store::Store) {
        first_sync(data);
        data.list_chat(("p1", "t9"), "nine and ten");
        data.list_chat(("p1", "draft-1"), "draft");
    }

    fn deleted_t9(data: &store::Store) {
        data.unlist_chat(("p1", "t9"));
    }

    #[gpui::test]
    fn a_thread_that_leaves_while_the_app_is_open_is_said_to_be_gone_until_it_returns(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_during_the_run(cx, "t9");
        assert_eq!(noticed(&mut opened), [false, false], "listed");
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.mark_dirty(PaneId::new("e").unwrap());
        });
        hears(&mut opened, deleted_t9);
        assert!(noticed(&mut opened)[0], "gone, while it asks");
        assert_eq!(bar_labels(&opened), ["nine and ten"], "its title, at once");
        hears_but_keeps_its_panes(&mut opened, |data| {
            data.list_chat(("p1", "t9"), "nine and ten");
        });
        assert!(!noticed(&mut opened)[0], "back");
        assert_eq!(bar_labels(&opened), ["nine and ten"], "named again");
    }

    fn bar_labels(opened: &Opened) -> Vec<String> {
        opened
            .shell
            .read_with(&opened.window, |shell, cx| shell.tabs.read(cx).labels())
    }

    type Quiet = (&'static str, &'static str, Arrival);

    const QUIET: [Quiet; 5] = [
        ("a thread not listed yet", "new", |_| {}),
        ("a draft", "draft-1", |data| {
            data.unlist_chat(("p1", "draft-1"));
        }),
        ("a host still connecting", "t9", |data| {
            data.pair_host("box", &["q"]);
            deleted_t9(data);
        }),
        ("a thread that moved", "t9", |data| {
            data.list_repo_chat(("p1", "t9"), "repo");
        }),
        ("a space that is closing", "t9", |data| {
            data.unlist_project("p1");
        }),
    ];

    #[gpui::test]
    fn nothing_is_said_of_a_thread_that_has_not_gone(cx: &mut TestAppContext) {
        for (name, chat, arrive) in QUIET {
            let mut opened = open_during_the_run(cx, chat);
            hears_but_keeps_its_panes(&mut opened, arrive);
            assert_eq!(noticed(&mut opened), [false, false], "{name}");
        }
    }

    const TITLED: &str = r#"{"version":4,"shown":{"":1},"tabs":[{"id":1,"title":"","space":"","panes":{"c":{"paneId":"c","type":"core.chat","params":{"threadId":"one","threadTitle":"4669727374"},"state":null}},"tree":{"node":"leaf","chat":"c","tabs":[],"active":null,"pinned":0,"editorOpen":false,"chatSelected":true},"focused":"c"},{"id":2,"title":"","space":"","panes":{"d":{"paneId":"d","type":"core.chat","params":{"threadId":"two","threadTitle":"416c70686120706c616e"},"state":null}},"tree":{"node":"leaf","chat":"d","tabs":[],"active":null,"pinned":0,"editorOpen":false,"chatSelected":true},"focused":"d"}]}"#;

    #[gpui::test]
    fn two_gone_threads_keep_the_titles_the_window_knew(cx: &mut TestAppContext) {
        let mut opened = open_shell_restoring(cx, TITLED);
        hears(&mut opened, first_sync);
        assert_eq!(bar_labels(&opened), ["First", "Alpha plan"]);
    }

    fn kept() -> editor::Draft {
        editor::Draft {
            uri: editor::workspace_uri("gone", "a.md"),
            text: "typed".to_owned(),
            saved_text: String::new(),
            detached: false,
            version: None,
        }
    }

    fn restarted_with_a_draft(cx: &mut TestAppContext) -> Opened {
        let mut opened = open_shell_keeping(cx, SAVED, kept());
        hears(&mut opened, first_sync);
        opened
    }

    fn file_text(opened: &Opened) -> Option<String> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            let editors = shell.source.native().editors();
            let document = editors.document_of(&PaneId::new("e").unwrap(), cx)?;
            Some(document.read(cx).text(cx))
        })
    }

    fn drawn_by_the_shell(
        opened: &Opened,
        pane: &str,
    ) -> bool {
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.source.native().is_native(&PaneId::new(pane).unwrap())
        })
    }

    #[gpui::test]
    fn a_gone_thread_s_file_shows_its_kept_draft_after_a_restart(cx: &mut TestAppContext) {
        let mut opened = restarted_with_a_draft(cx);
        assert_eq!(noticed(&mut opened), [true, false]);
        assert_eq!(file_text(&opened).as_deref(), Some("typed"));
        assert!(drawn_by_the_shell(&opened, "e"), "not left to a page");
    }

    #[gpui::test]
    fn the_kept_draft_goes_only_when_the_person_does_not_save_it(cx: &mut TestAppContext) {
        let mut opened = restarted_with_a_draft(cx);
        opened.mock.press_button(1);
        let close = layout::Command::ClosePane {
            pane: PaneId::new("e").unwrap(),
        };
        let held = crate::system::test_support::memory_drafts(&opened.drafts);
        assert!(held.get(&kept().uri).is_some(), "kept until then");
        let asks = opened.shell.read_with(&opened.window, |shell, _| {
            shell.state.dirty().contains(&PaneId::new("e").unwrap())
        });
        assert!(asks, "closing it asks first");
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
        });
        opened.window.run_until_parked();
        let held = crate::system::test_support::memory_drafts(&opened.drafts);
        assert!(held.get(&kept().uri).is_none());
    }
}
