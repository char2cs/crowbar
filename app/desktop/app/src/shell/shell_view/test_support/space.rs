use gpui::TestAppContext;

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
