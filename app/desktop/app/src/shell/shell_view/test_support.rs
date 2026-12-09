pub(in crate::shell::shell_view) mod rig;

use gpui::TestAppContext;
use keymap::ShellCommand;
use protocol::{PaneId, Params, ShellFrame};
use terminalview::Event;
use webview::{Call, Visibility};

use super::ShellView;
use crate::panes::kinds::core_panes::TERMINAL;
use crate::shell::shell_view::assembly::tab_strip::TAB_LIST_SCOPE;
use crate::shell::shell_view::tests::{Opened, SPACE, open_shell, open_started_shell};

pub(super) const OTHER: &str = "p2";

pub(super) fn with_terminal(cx: &mut TestAppContext) -> (Opened, PaneId) {
    let mut opened = open_shell(cx);
    opened
        .window
        .update(|_, cx| cx.set_global(ui::Motion::reduced()));
    let shell = opened.shell.clone();
    let terminal = shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.new_terminal(window, cx);
        panes_of(shell, TERMINAL).remove(0)
    });
    (opened, terminal)
}

pub(super) fn panes_of(
    shell: &ShellView,
    type_id: &str,
) -> Vec<PaneId> {
    let layout = shell.state.layout();
    let is_kind = |pane: &PaneId| {
        layout
            .pane(pane)
            .is_some_and(|instance| instance.type_id.as_str() == type_id)
    };
    let tab = shell.state.showing().map(layout::Tab::pane_ids);
    tab.unwrap_or_default()
        .into_iter()
        .filter(is_kind)
        .collect()
}

pub(super) fn tell(
    opened: &mut Opened,
    (pane, event): (&PaneId, Event),
) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.on_terminal((pane, event), window, cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn keys_of(command: ShellCommand) -> String {
    let chord = command.default_chord();
    let (modifiers, key) = chord.rsplit_once('+').unwrap_or(("", chord));
    modifiers
        .split('+')
        .filter(|modifier| !modifier.is_empty())
        .map(|modifier| match modifier {
            "mod" => "secondary",
            other => other,
        })
        .chain([key])
        .collect::<Vec<_>>()
        .join("-")
}

pub(super) fn run(
    opened: &mut Opened,
    command: ShellCommand,
) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.run_shell_command(command, window, cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn tell_shell(
    opened: &mut Opened,
    (pane, frame): (&PaneId, protocol::PaneFrame),
) {
    let message = panehost::IpcMessage {
        pane: pane.clone(),
        text: protocol::encode(&frame).unwrap(),
    };
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.on_ipc(message, window, cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn in_modal(opened: &Opened) -> Option<PaneId> {
    opened.shell.read_with(&opened.window, |shell, cx| {
        shell.new_thread_pane(cx).cloned()
    })
}

pub(super) fn listed(cx: &mut TestAppContext) -> Opened {
    let mut opened = open_started_shell(cx);
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, _| {
        shell.data.list_projects(&[SPACE, OTHER]);
    });
    opened.window.run_until_parked();
    opened
}

pub(super) fn list_tabs(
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

pub(super) fn switch_to(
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

pub(super) fn empty_space(cx: &mut TestAppContext) -> Opened {
    let mut opened = listed(cx);
    switch_to(&mut opened, OTHER);
    opened
}

pub(super) fn composer(
    opened: &Opened,
    space: &str,
) -> Option<(PaneId, Params)> {
    opened.shell.read_with(&opened.window, |shell, _| {
        let found = shell.state.layout().composer(space)?;
        assert!(found.type_id.is_chat(), "{}", found.type_id.as_str());
        Some((found.pane_id.clone(), found.params.clone()))
    })
}

pub(super) fn tabs_of(
    opened: &Opened,
    space: &str,
) -> usize {
    opened.shell.read_with(&opened.window, |shell, _| {
        let tabs = shell.state.layout().tabs().iter();
        tabs.filter(|tab| tab.space() == space).count()
    })
}

pub(super) fn register(
    opened: &mut Opened,
    pane: &PaneId,
) {
    let register = protocol::PaneFrame::Register {
        type_id: crate::panes::kinds::core_panes::chat_type().unwrap(),
        sdk: protocol::SDK_VERSION,
    };
    let message = panehost::IpcMessage {
        pane: pane.clone(),
        text: protocol::encode(&register).unwrap(),
    };
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.on_ipc(message, window, cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn view_of(
    opened: &mut Opened,
    pane: &PaneId,
) -> webview::Id {
    let told = ShellFrame::Breakpoints {
        cleared: Vec::new(),
    };
    opened.shell.read_with(&opened.window, |shell, _| {
        shell.state.host().send(pane, &told).unwrap();
    });
    let last = opened.mock.calls().into_iter().rev();
    let mut evals = last.filter_map(|call| match call {
        Call::Eval { id, .. } => Some(id),
        _ => None,
    });
    evals.next().expect("the page was just told")
}

pub(super) fn visibility_of(
    call: &Call,
    view: webview::Id,
) -> Option<Visibility> {
    match call {
        Call::Create {
            id, visibility: at, ..
        }
        | Call::SetVisibility { id, visibility: at } => (*id == view).then_some(*at),
        _ => None,
    }
}

pub(super) fn keys_after(
    held: Option<webview::Id>,
    call: &Call,
) -> Option<webview::Id> {
    match call {
        Call::Focus { id } => Some(*id),
        Call::FocusParent { .. } => None,
        _ => held,
    }
}

pub(super) fn shown_and_focused(
    opened: &mut Opened,
    pane: &PaneId,
) -> (bool, bool) {
    let view = view_of(opened, pane);
    let calls = opened.mock.calls();
    let seen = calls
        .iter()
        .rev()
        .find_map(|call| visibility_of(call, view));
    let focused = calls.iter().fold(None, keys_after);
    (seen == Some(Visibility::Shown), focused == Some(view))
}
