use std::sync::Arc;

use daemonapi::FakeDaemon;
use gpui::TestAppContext;
use protocol::PaneId;

use layout::TabId;
use viewtabs::TabDrop;

use crate::panes::strip::tracking::focus::open_chats::panes_showing;
use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::wiring::tabs::tab_strip::TAB_LIST_SCOPE;
use crate::shell::shell_view::test_support::boot::{open_shell_to, open_started_shell};
use crate::shell::shell_view::test_support::opened::Opened;
use crate::shell::shell_view::test_support::pane::pictured;
use crate::system::test_support::local;

pub(crate) const OTHER: &str = "p2";

pub(crate) const SPACE: &str = "p1";

const PANELS: &str = concat!(
    r#"{"extensions":[{"id":"git","name":"Git","sidebars":["#,
    r#"{"id":"changes","title":"Changes","icon":"git-branch","entry":"ui/changes.html"}]}]}"#,
);

const RUNNING: &str = concat!(
    r#"{"extensions":[{"id":"git","desired":"enabled","state":"running"}],"#,
    r#""safeMode":{"active":false,"blamed":[]}}"#,
);

pub(crate) fn listed(cx: &mut TestAppContext) -> Opened {
    let mut opened = open_started_shell(cx);
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, _| {
        shell.data.list_projects(&[SPACE, OTHER]);
    });
    opened.window.run_until_parked();
    opened
}

pub(crate) fn connected(
    cx: &mut TestAppContext,
    daemon: &Arc<FakeDaemon>,
) -> Opened {
    let (mut opened, extensions) = open_shell_to(cx, daemon);
    let followed = extensions.on(&local());
    opened.streams.block_on(followed.connect()).unwrap();
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.data.list_projects(&[SPACE]);
        shell.on_data_changed(cx);
    });
    opened.window.run_until_parked();
    opened
}

pub(crate) fn with_changes_panel(cx: &mut TestAppContext) -> (Opened, PaneId) {
    let daemon = FakeDaemon::shared();
    daemon.ok("GET", "/v1/extensions/contributions", PANELS);
    daemon.ok("GET", "/v1/permissions", "[]");
    daemon.ok("GET", "/v1/settings", "[]");
    daemon.ok("GET", "/v1/extensions", RUNNING);
    let mut opened = connected(cx, &daemon);
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, cx| {
        shell.data.list_chat((SPACE, "t1"), "t1");
        shell.data.sync_projects();
        shell.on_data_changed(cx);
        shell.refresh(cx);
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        let mode = sidebar::Mode::Extension(panel);
        shell
            .sidebar
            .update(cx, |sidebar, cx| sidebar.choose_mode(mode, cx));
    });
    opened.window.run_until_parked();
    pictured(&mut opened);
    shell.update(&mut opened.window, ShellView::refresh);
    opened.window.run_until_parked();
    (opened, PaneId::new("sidebar:git.changes").unwrap())
}

pub(crate) fn list_tabs(
    opened: &mut Opened,
    scope: &str,
) {
    let backend = opened
        .shell
        .read_with(&opened.window, |shell, _| shell.settings_backend());
    let key = settings::Key::new(TAB_LIST_SCOPE);
    let value = settings::Value::Text(scope.into());
    settings::Write::set(&backend.expect("the settings"), &key, value).unwrap();
    opened.window.run_until_parked();
}

pub(crate) fn switch_to(
    opened: &mut Opened,
    space: &str,
) {
    opened.space.select(space);
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, _, cx| {
        let chosen = sidebar::Command::SelectProject(sidebar::ProjectId::from(space));
        sidebar::Sink::dispatch(&shell.data.commands(store::Follower::MAIN), chosen).unwrap();
        shell.on_data_changed(cx);
    });
    opened.window.run_until_parked();
}

pub(crate) fn empty_space(cx: &mut TestAppContext) -> Opened {
    let mut opened = listed(cx);
    switch_to(&mut opened, OTHER);
    opened
}

pub(crate) fn open_chats(
    opened: &mut Opened,
    chats: &[&str],
) {
    let views: Vec<_> = chats
        .iter()
        .map(|chat| {
            (
                chat_type().expect("type"),
                chat_params(chat).expect("params"),
            )
        })
        .collect();
    opened.shell.update(&mut opened.window, |shell, cx| {
        open_views(&mut shell.state, views);
        shell.refresh(cx);
    });
}

fn open_views(
    state: &mut crate::shell::shell_state::ShellState,
    views: Vec<(protocol::PaneTypeId, protocol::Params)>,
) {
    for (type_id, params) in views {
        state.open_view(type_id, params);
    }
}

pub(crate) fn tab_of(
    opened: &mut Opened,
    chat: &str,
) -> TabId {
    opened.shell.read_with(&opened.window, |shell, _| {
        let layout = shell.state.layout();
        let pane = panes_showing(layout, &[chat.to_owned()]);
        let holds = |tab: &&layout::Tab| pane.first().is_some_and(|p| tab.pane(p).is_some());
        layout
            .tabs()
            .iter()
            .find(holds)
            .map(layout::Tab::id)
            .expect("a tab shows the chat")
    })
}

pub(crate) fn tabs(opened: &mut Opened) -> Vec<Vec<PaneId>> {
    opened.shell.read_with(&opened.window, |shell, _| {
        shell
            .state
            .layout()
            .tabs()
            .iter()
            .map(layout::Tab::pane_ids)
            .collect()
    })
}

pub(crate) fn drop_row(
    opened: &mut Opened,
    chat: &str,
    at: TabDrop,
) {
    let bar = opened
        .shell
        .read_with(&opened.window, |shell, _| shell.tabs.clone());
    let event = viewtabs::Event::DropChat {
        chat: chat.to_owned(),
        at,
    };
    bar.update(&mut opened.window, |_, cx| cx.emit(event));
    opened.window.run_until_parked();
}

pub(crate) fn strip(opened: &mut Opened) -> Vec<TabId> {
    opened.shell.read_with(&opened.window, |shell, cx| {
        let layout = shell.state.layout().tabs().iter().map(layout::Tab::id);
        let listed = shell.tabs.read(cx).listed().collect::<Vec<_>>();
        layout.filter(|tab| listed.contains(tab)).collect()
    })
}
