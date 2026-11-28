use std::rc::Rc;
use std::sync::Arc;

use gpui::{AppContext as _, Context, Entity, Window};
use layoutview::LayoutView;
use ptysession::TerminalSessions;
use sidebar::Preferences;
use sidebarview::Sidebar;
use viewtabs::TabBar;

use super::built::Built;
use super::pane_area::PaneArea;
use super::pane_wiring::PaneWiring;
use super::panes::Panes;
use super::sidebar_wiring::SidebarWiring;
use crate::daemon::backend::ProjectsFailed;
use crate::daemon::daemon_link::DaemonLink;
use crate::panes::browser::browser_bars::BrowserBars;
use crate::panes::content::ide_menu::ide_menu_panes::IdeMenuPanes;
use crate::panes::content::native_panes::NativePanes;
use crate::panes::content::settings_panes::SettingsPanes;
use crate::panes::content::shell_pane_source::ShellPaneSource;
use crate::panes::content::shell_pane_source::chat_name::names_of;
use crate::panes::content::shell_pane_source::file_icon::icons_of;
use crate::panes::editor::document_source;
use crate::panes::editor::editor_panes;
use crate::panes::editor::pane_language_server;
use crate::panes::terminals::chat_hosts::ChatHosts;
use crate::panes::terminals::terminal_panes::TerminalPanes;
use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::inbox::sidebar_requests::SidebarRequests;
use crate::shell::inbox::startup_requests::StartupRequests;
use crate::shell::shell_view::assembly::shell_parts;
use crate::shell::shell_view::assembly::workspace::Workspace;
use crate::shell::shell_view::settings::settings_source::{
    open_settings_backend, settings_builder,
};
use crate::shell::window::backdrop::Backdrop;

fn terminal_sessions(link: &DaemonLink) -> TerminalSessions {
    let (transport, host) = (link.transport(), link.local_host());
    TerminalSessions::new(transport, host, link.handle(), daemonapi::CORE_ORIGIN)
        .once(link.readiness())
}

pub(crate) fn build_panes<V: 'static>(
    wiring: &PaneWiring<'_>,
    cx: &mut Context<'_, V>,
) -> Panes {
    let PaneWiring {
        state,
        data,
        requests,
        ..
    } = wiring;
    let bars = BrowserBars::new(state.browsers(), (*requests).clone());
    let source = ShellPaneSource::new(state.titles(), state.serials(), bars, native_of(wiring));
    let (reviews, locks) = (Rc::clone(data), Rc::clone(data));
    let source = source
        .marking(state.dirty())
        .drawing(glyphs_of(data))
        .naming(names_of(data))
        .reviewing(Rc::new(move |chat| reviews.chat_reviews_branch(chat)))
        .locking(Rc::new(move |chat| locks.chat_read_only(chat)))
        .iconing(icons_of(data));
    let tabs = cx.new(|_| TabBar::new(state.serials().next_tab()));
    let source = Rc::new(source.previewing(previews_of(&tabs)));
    let view_source = Rc::clone(&source);
    let layout = cx.new(|_| LayoutView::new(view_source));
    let workspace = workspace_of((&tabs, &layout), data, cx);
    Panes {
        layout,
        tabs,
        workspace,
        source,
    }
}

fn native_of(wiring: &PaneWiring<'_>) -> NativePanes {
    let PaneWiring {
        state,
        link,
        data,
        requests,
        drafts,
        settings,
    } = wiring;
    let terminals = TerminalPanes::new(
        state.terminals(),
        (terminal_sessions(link), ChatHosts::of(data)),
        (*requests).clone(),
    );
    let ide_menus = IdeMenuPanes::new((*requests).clone());
    let editors = editors_of((data, drafts), requests);
    editors.spare_drafts(state.dropped());
    if state.layout_unread() {
        editors.spare_every_draft();
    }
    terminals.end_once_hosted(state.dropped());
    let settings = SettingsPanes::new(settings_builder(settings.clone()));
    NativePanes::new(terminals, ide_menus, editors, settings)
}

fn workspace_of<V: 'static>(
    (tabs, layout): (&Entity<TabBar>, &Entity<LayoutView>),
    data: &Rc<store::Store>,
    cx: &mut Context<'_, V>,
) -> Entity<Workspace> {
    let (retrying, reading) = (Rc::clone(data), Rc::clone(data));
    let landing = cx.new(|_| ProjectsFailed::new(Rc::new(move || retrying.retry_projects())));
    let failing = Rc::new(move || reading.projects_load() == store::ProjectsLoad::Failed);
    let panes = (tabs.clone(), layout.clone());
    cx.new(|_| Workspace::new(panes, landing, failing))
}

fn previews_of(tabs: &Entity<TabBar>) -> crate::panes::content::shell_pane_source::PanePreviews {
    let bar = tabs.downgrade();
    Rc::new(move |pane, cx| bar.upgrade()?.read(cx).preview(pane))
}

fn editors_of(
    (data, drafts): (&Rc<store::Store>, &std::path::Path),
    requests: &async_channel::Sender<ShellRequest>,
) -> editor_panes::EditorPanes {
    let documents: Rc<dyn document_source::DocumentSource> = Rc::new(data.documents());
    let (locks, workspaces, listed) = (Rc::clone(data), Rc::clone(data), Rc::clone(data));
    let servers = data.language_servers();
    let chats = editor_panes::ChatReads {
        locks: Rc::new(move |chat| locks.chat_read_only(chat)),
        workspaces: Rc::new(move |chat| workspaces.chat_workspace(chat)),
        listed: Rc::new(move |workspace| listed.lists_workspace(workspace)),
        servers: pane_language_server::PaneLanguageServer::per_chat(servers),
    };
    let file = editor::DiskDraftFile::at(drafts.to_path_buf());
    let (drafts, unread) = editor::Drafts::open(Box::new(file));
    if let Some(error) = unread {
        tracing::warn!(%error, "the unsaved drafts of the last run could not be read");
    }
    editor_panes::EditorPanes::new(documents, chats, drafts, requests.clone())
}

fn glyphs_of(data: &Rc<store::Store>) -> crate::panes::content::shell_pane_source::ChatGlyphs {
    let data = Rc::clone(data);
    Rc::new(move |chat| data.chat_glyph(chat))
}

pub(crate) fn build_sidebar<V: 'static>(
    wiring: &SidebarWiring<'_>,
    cx: &mut Context<'_, V>,
) -> Entity<Sidebar> {
    let view = Rc::new(wiring.data.view());
    let sink = Rc::new(SidebarRequests {
        requests: wiring.requests.clone(),
        data: wiring.data.commands(),
    });
    let preferences = preferences_or_default(wiring.preferences.load());
    let workspace = wiring.workspace.clone();
    cx.new(|cx| {
        Sidebar::new(
            view as Rc<dyn sidebar::Source>,
            sink,
            workspace.into(),
            (preferences, cx),
        )
    })
}

pub(crate) fn build_startup<V: 'static>(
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
    (requests, settings): (
        &async_channel::Sender<ShellRequest>,
        Option<store::SettingsAdapter>,
    ),
    cx: &mut Context<'_, V>,
) -> Panes {
    let drafts = parts
        .preferences_path
        .with_file_name(editor_panes::DRAFTS_FILE);
    let wiring = PaneWiring {
        state: &parts.state,
        link: &parts.link,
        data: &parts.data,
        requests,
        drafts: &drafts,
        settings,
    };
    build_panes(&wiring, cx)
}

pub(crate) fn build_children<V: 'static>(
    parts: &shell_parts::ShellParts,
    requests: &async_channel::Sender<ShellRequest>,
    window: &Window,
    cx: &mut Context<'_, V>,
) -> Built {
    let data = Rc::clone(&parts.data);
    let settings = open_settings_backend(parts, requests, cx);
    let panes = panes_for(parts, (requests, settings.clone()), cx);
    let sidebar = build_sidebar(
        &SidebarWiring {
            requests,
            data: &data,
            preferences: parts.ports.preferences.as_ref(),
            workspace: &panes.workspace,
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
        source: panes.source,
        notices: sidebar.read(cx).toast_queue(),
        sidebar,
        startup: build_startup(requests, cx),
        pane_area: PaneArea::unplaced(window, cx),
        subscriptions: Vec::new(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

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
}
