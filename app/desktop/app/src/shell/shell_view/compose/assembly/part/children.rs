use std::rc::Rc;
use std::sync::Arc;

use gpui::{AppContext as _, Context, Entity, Window};
use layoutview::LayoutView;
use ptysession::TerminalSessions;
use sidebar::{Preferences, Scope};
use sidebarview::{Sidebar, Wiring};
use viewtabs::TabBar;

use crate::daemon::backend::ProjectsFailed;
use crate::daemon::daemon_link::DaemonLink;
use crate::panes::strip::frozen::frozen_layer::FrozenLayer;
use crate::panes::surface::browser::browser_bars::BrowserBars;
use crate::panes::surface::content::setting::settings_panes::SettingsPanes;
use crate::panes::surface::content::source::disabled_view::DisabledView;
use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
use crate::panes::surface::content::source::native_panes::NativePanes;
use crate::panes::surface::content::source::native_panes::gone_view::GoneView;
use crate::panes::surface::content::source::shell_pane_source::ShellPaneSource;
use crate::panes::surface::content::source::shell_pane_source::chat_name::names_of;
use crate::panes::surface::content::source::shell_pane_source::file_icon::icons_of;
use crate::panes::surface::editor::chat::pane_language_server;
use crate::panes::surface::editor::document::document_source;
use crate::panes::surface::editor::document::editor_panes;
use crate::panes::surface::terminals::session::chat_hosts::ChatHosts;
use crate::panes::surface::terminals::session::terminal_panes::TerminalPanes;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::request::sidebar_requests::SidebarRequests;
use crate::shell::inbox::request::startup_requests::StartupRequests;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::compose::assembly::part::built::Built;
use crate::shell::shell_view::compose::assembly::part::settings_parts::SettingsParts;
use crate::shell::shell_view::compose::assembly::part::shell_parts;
use crate::shell::shell_view::compose::assembly::space::stage::Stage;
use crate::shell::shell_view::compose::assembly::space::workspace::Workspace;
use crate::shell::shell_view::compose::assembly::wiring::pane_area::PaneArea;
use crate::shell::shell_view::compose::assembly::wiring::pane_wiring::PaneWiring;
use crate::shell::shell_view::compose::assembly::wiring::panes::Panes;
use crate::shell::shell_view::compose::assembly::wiring::sidebar_wiring::SidebarWiring;
use crate::shell::shell_view::panel::settings::tab::settings_source::{
    open_settings_backend, settings_builder,
};
use crate::shell::shell_view::panel::settings::tab::settings_webviews::SettingsWebviews;
use crate::shell::window::frame::backdrop::Backdrop;

fn terminal_sessions(link: &DaemonLink) -> TerminalSessions {
    let (transport, host) = (link.transport(), link.local_host());
    TerminalSessions::new(transport, host, link.handle(), daemonapi::CORE_ORIGIN)
        .once(link.readiness())
}

fn build_panes<V: 'static>(
    (wiring, clock): (PaneWiring<'_>, Rc<dyn layoutview::Clock>),
    cx: &mut Context<'_, V>,
) -> Panes {
    let PaneWiring {
        state,
        data,
        requests,
        ..
    } = wiring;
    let bars = BrowserBars::new(state.browsers(), requests.clone());
    let source = ShellPaneSource::new(state.titles(), state.serials(), bars, native_of(wiring));
    let locks = Rc::clone(data);
    let source = source
        .marking(state.dirty())
        .drawing(glyphs_of(data))
        .naming(names_of(data))
        .locking(Rc::new(move |chat| locks.chat_read_only(chat)))
        .iconing(icons_of(data));
    let serials = state.serials();
    let tabs = cx.new(|_| TabBar::new(move || serials.next_tab()));
    let source = source.following_strip(&tabs);
    let source = Rc::new(source.previewing(previews_of(&tabs)));
    let view_source = Rc::clone(&source);
    let layout = cx.new(|_| LayoutView::with_clock(view_source, clock));
    let frozen = cx.new(|_| FrozenLayer::default());
    let stage = cx.new(|_| Stage::new(layout.clone(), frozen.clone()));
    let workspace = workspace_of((tabs.clone(), stage.clone()), data, cx);
    Panes {
        layout,
        frozen,
        tabs,
        stage,
        workspace,
        source,
    }
}

fn native_of(wiring: PaneWiring<'_>) -> NativePanes {
    let PaneWiring {
        state,
        data,
        requests,
        drafts,
        documents,
        terminals,
        settings,
        webviews,
    } = wiring;
    let terminals = TerminalPanes::new(
        state.terminals(),
        (terminals, ChatHosts::of(data)),
        requests.clone(),
    );
    let ide_menus = IdeMenuPanes::new(requests.clone());
    let disabled = DisabledView::of_store(data, requests.clone());
    let gone = GoneView::of_store(data, state.layout());
    let editors = editors_of((data, documents), drafts, requests);
    editors.spare_drafts(state.dropped());
    if state.layout_unread() {
        editors.spare_every_draft();
    }
    terminals.end_once_hosted(state.dropped());
    let settings = SettingsPanes::new(settings_builder(settings, Rc::clone(&webviews)), webviews);
    NativePanes::new(terminals, ide_menus, editors, settings).noticing(disabled, gone)
}

fn workspace_of<V: 'static>(
    panes: (Entity<TabBar>, Entity<Stage>),
    data: &Rc<store::Store>,
    cx: &mut Context<'_, V>,
) -> Entity<Workspace> {
    let (retrying, reading) = (Rc::clone(data), Rc::clone(data));
    let landing = cx.new(|_| ProjectsFailed::new(Rc::new(move || retrying.retry_projects())));
    let failing = Rc::new(move || reading.projects_load() == store::ProjectsLoad::Failed);
    cx.new(|_| Workspace::new(panes, landing, failing))
}

fn previews_of(
    tabs: &Entity<TabBar>
) -> crate::panes::surface::content::source::shell_pane_source::PanePreviews {
    let bar = tabs.downgrade();
    Rc::new(move |pane, cx| bar.upgrade()?.read(cx).preview(pane))
}

fn editors_of(
    (data, documents): (&Rc<store::Store>, document_source::SharedSource),
    drafts: Box<dyn editor::DraftFile>,
    requests: &async_channel::Sender<ShellRequest>,
) -> editor_panes::EditorPanes {
    let (locks, workspaces, listed) = (Rc::clone(data), Rc::clone(data), Rc::clone(data));
    let servers = data.language_servers();
    let chats = editor_panes::ChatReads {
        locks: Rc::new(move |chat| locks.chat_read_only(chat)),
        workspaces: Rc::new(move |chat| workspaces.chat_workspace(chat)),
        listed: Rc::new(move |workspace| listed.lists_workspace(workspace)),
        servers: pane_language_server::PaneLanguageServer::per_chat(servers),
    };
    let (drafts, unread) = editor::Drafts::open(drafts);
    if let Some(error) = unread {
        tracing::warn!(%error, "the unsaved drafts of the last run could not be read");
    }
    editor_panes::EditorPanes::new(documents, chats, drafts, requests.clone())
}

fn glyphs_of(
    data: &Rc<store::Store>
) -> crate::panes::surface::content::source::shell_pane_source::ChatGlyphs {
    let data = Rc::clone(data);
    Rc::new(move |chat| data.chat_glyph(chat))
}

fn build_sidebar<V: 'static>(
    wiring: &SidebarWiring<'_>,
    cx: &mut Context<'_, V>,
) -> Entity<Sidebar> {
    let view = Rc::new(wiring.data.view(store::Follower::MAIN));
    let sink = Rc::new(SidebarRequests {
        requests: wiring.requests.clone(),
        data: wiring.data.commands(store::Follower::MAIN),
        seat: Seat::Main,
    });
    let preferences = preferences_or_default(wiring.preferences.load());
    let workspace = wiring.workspace.clone();
    let shared = Rc::clone(wiring.clock);
    let clock: Rc<dyn sidebarview::Clock> = Rc::new(move || shared.now());
    let parts: Wiring = (view, sink, workspace.into());
    cx.new(|cx| Sidebar::new(parts, (Scope::Window, preferences, clock, cx)))
}

fn build_startup<V: 'static>(
    requests: &async_channel::Sender<ShellRequest>,
    cx: &mut Context<'_, V>,
) -> Entity<startup::View> {
    cx.new(|_| startup::View::new(Rc::new(StartupRequests(requests.clone()))))
}

fn preferences_or_default(loaded: Result<Preferences, sidebar::Error>) -> Preferences {
    loaded.unwrap_or_else(|error| {
        tracing::warn!(%error, "sidebar preferences unreadable, using defaults");
        Preferences::default()
    })
}

fn panes_for<V: 'static>(
    parts: &shell_parts::ShellParts,
    settings: SettingsParts<'_>,
    cx: &mut Context<'_, V>,
) -> Panes {
    let wiring = PaneWiring {
        state: &parts.state,
        data: &parts.data,
        requests: settings.requests,
        drafts: (parts.ports.drafts)(),
        documents: (parts.ports.documents)(&parts.data),
        terminals: terminal_sessions(&parts.link),
        settings: settings.backend,
        webviews: settings.webviews,
    };
    build_panes((wiring, Rc::clone(&parts.ports.layout_clock)), cx)
}

pub(crate) fn build_children<V: 'static>(
    parts: &shell_parts::ShellParts,
    requests: &async_channel::Sender<ShellRequest>,
    window: &Window,
    cx: &mut Context<'_, V>,
) -> Built {
    let data = Rc::clone(&parts.data);
    let settings = open_settings_backend(parts, requests, cx);
    let webviews = Rc::new(SettingsWebviews::new(requests.clone()));
    let panes = panes_for(
        parts,
        SettingsParts {
            requests,
            backend: settings.clone(),
            webviews,
        },
        cx,
    );
    let sidebar = build_sidebar(
        &SidebarWiring {
            requests,
            data: &data,
            preferences: parts.ports.preferences.as_ref(),
            workspace: &panes.workspace,
            clock: &parts.ports.layout_clock,
        },
        cx,
    );
    Built {
        data,
        data_queued: Arc::clone(&parts.data_queued),
        settings_backend: settings,
        layout: panes.layout,
        backdrop: cx.new(|_| Backdrop::default()),
        tabs: panes.tabs,
        workspace: panes.workspace,
        stage: panes.stage,
        source: panes.source,
        notices: sidebar.read(cx).toast_queue(),
        sidebar,
        startup: build_startup(requests, cx),
        pane_area: PaneArea::unplaced(window, panes.frozen, cx),
        subscriptions: Vec::new(),
    }
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::time::Duration;

    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_state::ShellState;
    use crate::shell::shell_view::test_support::{Opened, open_started_shell};
    use crate::system::test_support::{
        FakeSpace, LAYOUT_PATH, MemoryDraftFile, MemoryFiles, memory_drafts, mock_host,
        telling_sessions,
    };

    const URI: &str = "file:///workspace/w1/a.rs";
    const LONE_EDITOR: &str = r#"{"version":4,"shown":{"":1},"tabs":[{"id":1,"title":"","space":"","panes":{"e1":{"paneId":"e1","type":"core.editor","params":{"threadId":"c1"},"state":{"path":"a.rs"}}},"tree":{"node":"leaf","chat":null,"tabs":["e1"],"active":"e1","pinned":0,"editorOpen":true,"chatSelected":false},"focused":"e1"}]}"#;
    const LONE_TERMINAL: &str = r#"{"version":4,"shown":{"":1},"tabs":[{"id":1,"title":"","space":"","panes":{"t1":{"paneId":"t1","type":"core.terminal","params":{"threadId":"c1"},"state":{"sessionId":"s1"}}},"tree":{"node":"leaf","chat":null,"tabs":["t1"],"active":"t1","pinned":0,"editorOpen":true,"chatSelected":false},"focused":"t1"}]}"#;

    fn started_on(saved: Option<&str>) -> ShellState {
        let files = Arc::new(MemoryFiles::default());
        if let Some(saved) = saved {
            files.seed(Path::new(LAYOUT_PATH), saved);
        }
        let host = mock_host(&Rc::new(webview::MockPlatform::default()));
        ShellState::new(host, files.store(), Rc::new(FakeSpace::default())).unwrap()
    }

    fn drafts_with_one_kept() -> MemoryDraftFile {
        let file = MemoryDraftFile::default();
        let draft = editor::Draft {
            uri: URI.to_owned(),
            text: "typed".to_owned(),
            saved_text: String::new(),
            detached: false,
            version: None,
        };
        memory_drafts(&file).keep(draft).unwrap();
        file
    }

    fn started(
        saved: Option<&str>,
        cx: &mut TestAppContext,
    ) -> (bool, Vec<String>) {
        let state = started_on(saved);
        let drafts = drafts_with_one_kept();
        let link = crate::system::test_support::link_without_daemon();
        let (requests, _queue) = async_channel::unbounded();
        let (data, _) =
            crate::shell::inbox::signal::data_signal::start_data(&link, &link.handle(), &requests);
        data.list_projects(&["p1"]);
        data.list_chat(("p1", "c1"), "a chat");
        let (heard, ended) = async_channel::unbounded();
        let (terminals, runtime) = telling_sessions(heard);
        let wiring = PaneWiring {
            state: &state,
            data: &data,
            requests: &requests,
            drafts: Box::new(drafts.clone()),
            documents: Rc::new(data.documents()),
            terminals,
            settings: None,
            webviews: Rc::new(SettingsWebviews::new(requests.clone())),
        };
        cx.update(|cx| ui::init(cx).unwrap());
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        let clock: Rc<dyn layoutview::Clock> = Rc::new(std::time::Instant::now);
        let panes = window.update(|_, cx| cx.new(|cx| build_panes((wiring, clock), cx)));
        window.update(|_, cx| {
            let source = Rc::clone(&panes.read(cx).source);
            source
                .native()
                .follow((state.layout(), None), &keymap::Keymap::defaults());
            source.native().data_changed(cx);
        });
        let kept = memory_drafts(&drafts).get(URI).is_some();
        runtime.block_on(runtime.spawn(async {})).unwrap();
        (kept, std::iter::from_fn(|| ended.try_recv().ok()).collect())
    }

    type Start = (
        &'static str,
        Option<&'static str>,
        bool,
        &'static [&'static str],
    );

    const STARTS: [Start; 4] = [
        ("nothing saved", None, false, &[]),
        ("an editor dropped on load", Some(LONE_EDITOR), true, &[]),
        ("a layout that was not read", Some("{ not json"), true, &[]),
        (
            "a terminal dropped on load",
            Some(LONE_TERMINAL),
            false,
            &["DELETE /v1/threads/c1/terminals/s1"],
        ),
    ];

    #[gpui::test]
    fn what_a_start_dropped_keeps_its_drafts_and_ends_its_terminals(cx: &mut TestAppContext) {
        for (name, saved, kept, ended) in STARTS {
            let (draft_kept, sessions_ended) = started(saved, cx);
            assert_eq!(draft_kept, kept, "{name}: the draft");
            assert_eq!(sessions_ended, ended, "{name}: the sessions");
        }
    }

    #[test]
    fn unreadable_preferences_fall_back_to_the_defaults() {
        let corrupt = serde_json::from_str::<Preferences>("{ not json").unwrap_err();
        let unreadable = sidebar::Error::ParsePreferences {
            path: "preferences.json".into(),
            source: corrupt,
        };
        let loaded = preferences_or_default(Err(unreadable));
        assert_eq!(loaded, Preferences::default(), "fell back");
    }

    #[test]
    fn readable_preferences_are_kept() {
        let stored = Preferences {
            side: sidebar::DockSide::Right,
            ..Preferences::default()
        };
        assert_eq!(preferences_or_default(Ok(stored.clone())), stored, "kept");
    }

    fn sliding(opened: &Opened) -> bool {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.sidebar.read(cx).space_blend(cx).is_some()
        })
    }

    #[gpui::test]
    fn a_space_slide_runs_on_the_apps_clock(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&["a", "b"]);
        });
        opened.window.run_until_parked();
        opened.shell.update(&mut opened.window, |shell, _| {
            let select = sidebar::Command::SelectProject(sidebar::ProjectId::from("b"));
            sidebar::Sink::dispatch(&shell.data.commands(store::Follower::MAIN), select).unwrap();
        });
        opened.window.run_until_parked();
        assert!(sliding(&opened), "the switch slides");
        opened.app_time_ahead.set(Duration::from_millis(300));
        assert!(!sliding(&opened), "the app's clock ends it");
    }
}
