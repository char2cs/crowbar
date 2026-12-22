use gpui::TestAppContext;
use protocol::PaneId;

use layout::TabId;
use viewtabs::TabDrop;

use crate::panes::strip::tracking::focus::open_chats::panes_showing;
use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};
use crate::shell::shell_view::compose::assembly::wiring::tabs::tab_strip::TAB_LIST_SCOPE;
use crate::shell::shell_view::test_support::boot::open_started_shell;
use crate::shell::shell_view::test_support::opened::Opened;

pub(in crate::shell::shell_view) const OTHER: &str = "p2";

pub(in crate::shell::shell_view) const SPACE: &str = "p1";

pub(in crate::shell::shell_view) fn listed(cx: &mut TestAppContext) -> Opened {
    let mut opened = open_started_shell(cx);
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, _| {
        shell.data.list_projects(&[SPACE, OTHER]);
    });
    opened.window.run_until_parked();
    opened
}

pub(in crate::shell::shell_view) fn list_tabs(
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

pub(in crate::shell::shell_view) fn switch_to(
    opened: &mut Opened,
    space: &str,
) {
    opened.space.select(space);
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, _, cx| {
        let chosen = sidebar::Command::SelectProject(sidebar::ProjectId::from(space));
        sidebar::Sink::dispatch(&shell.data.commands(), chosen).unwrap();
        shell.on_data_changed(cx);
    });
    opened.window.run_until_parked();
}

pub(in crate::shell::shell_view) fn empty_space(cx: &mut TestAppContext) -> Opened {
    let mut opened = listed(cx);
    switch_to(&mut opened, OTHER);
    opened
}

pub(in crate::shell::shell_view) fn open_chats(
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

pub(in crate::shell::shell_view) fn tab_of(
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

pub(in crate::shell::shell_view) fn tabs(opened: &mut Opened) -> Vec<Vec<PaneId>> {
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

pub(in crate::shell::shell_view) fn drop_row(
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

pub(in crate::shell::shell_view) fn strip(opened: &mut Opened) -> Vec<TabId> {
    opened.shell.read_with(&opened.window, |shell, cx| {
        let layout = shell.state.layout().tabs().iter().map(layout::Tab::id);
        let listed = shell.tabs.read(cx).listed().collect::<Vec<_>>();
        layout.filter(|tab| listed.contains(tab)).collect()
    })
}
