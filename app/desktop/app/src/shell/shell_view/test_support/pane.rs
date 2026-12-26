use protocol::PaneId;
use protocol::Params;
use protocol::ShellFrame;
use terminalview::Event;
use webview::Call;
use webview::Visibility;

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::test_support::opened::Opened;

fn shows_type(
    instance: &layout::PaneInstance,
    type_id: &str,
) -> bool {
    let content = panehost::ExtensionView::content_of(&instance.type_id, &instance.params);
    content.as_ref().unwrap_or(&instance.type_id).as_str() == type_id
}

pub(crate) fn panes_of(
    shell: &ShellView,
    type_id: &str,
) -> Vec<PaneId> {
    let layout = shell.state.layout();
    let is_kind = |pane: &PaneId| {
        layout
            .pane(pane)
            .is_some_and(|instance| shows_type(instance, type_id))
    };
    let tab = shell.state.showing().map(layout::Tab::pane_ids);
    tab.unwrap_or_default()
        .into_iter()
        .filter(is_kind)
        .collect()
}

pub(crate) fn tell(
    opened: &mut Opened,
    (pane, event): (&PaneId, Event),
) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.on_terminal((pane, event), window, cx);
    });
    opened.window.run_until_parked();
}

pub(crate) fn tell_shell(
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

pub(crate) fn register(
    opened: &mut Opened,
    pane: &PaneId,
) {
    let register = protocol::PaneFrame::Register {
        type_id: crate::panes::surface::kinds::core::core_panes::chat_type().unwrap(),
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

pub(crate) fn register_chat(opened: &mut Opened) {
    let register = protocol::PaneFrame::Register {
        type_id: crate::panes::surface::kinds::core::core_panes::chat_type()
            .unwrap_or_else(|error| panic!("{error}")),
        sdk: protocol::SDK_VERSION,
    };
    let text = protocol::encode(&register).unwrap_or_else(|error| panic!("{error}"));
    let pane = opened.pane.clone();
    let message = panehost::IpcMessage { pane, text };
    opened.shell.update(&mut opened.window, |shell, _| {
        shell.state.handle_ipc(message)
    });
}

pub(crate) fn in_modal(opened: &Opened) -> Option<PaneId> {
    opened.shell.read_with(&opened.window, |shell, cx| {
        shell.new_thread_pane(cx).cloned()
    })
}

pub(crate) fn composer(
    opened: &Opened,
    space: &str,
) -> Option<(PaneId, Params)> {
    opened.shell.read_with(&opened.window, |shell, _| {
        let found = shell.state.layout().composer(space)?;
        assert!(found.type_id.is_chat(), "{}", found.type_id.as_str());
        Some((found.pane_id.clone(), found.params.clone()))
    })
}

pub(crate) fn tabs_of(
    opened: &Opened,
    space: &str,
) -> usize {
    opened.shell.read_with(&opened.window, |shell, _| {
        let tabs = shell.state.layout().tabs().iter();
        tabs.filter(|tab| tab.space() == space).count()
    })
}

pub(crate) fn view_of(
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

pub(crate) fn visibility_of(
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

pub(crate) fn keys_after(
    held: Option<webview::Id>,
    call: &Call,
) -> Option<webview::Id> {
    match call {
        Call::Focus { id } => Some(*id),
        Call::FocusParent { .. } => None,
        _ => held,
    }
}

pub(crate) fn shown_and_focused(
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

pub(crate) fn pictured(opened: &mut Opened) {
    let shot = || webview::Snapshot::new((1, 1), vec![0, 0, 0, 255]);
    for view in opened.mock.live_views() {
        opened.mock.answer_capture(view, shot()).unwrap_or_default();
    }
    opened.window.run_until_parked();
    opened.window.update(|window, cx| {
        window.draw(cx).clear(cx);
        window.simulate_next_frame(cx);
    });
    opened.window.run_until_parked();
}

pub(crate) fn page_focuses(mock: &webview::MockPlatform) -> usize {
    let focuses = |call: &&Call| matches!(call, Call::Focus { .. });
    mock.calls().iter().filter(focuses).count()
}

const PANELS: &str = concat!(
    r#"{"extensions":[{"id":"git","name":"Git","sidebars":["#,
    r#"{"id":"changes","title":"Changes","icon":"git-branch","entry":"ui/changes.html"}]}]}"#,
);
const RUNNING: &str = r#"{"extensions":[{"id":"git","desired":"enabled","state":"running"}],"safeMode":{"active":false,"blamed":[]}}"#;

pub(crate) fn open_panel(opened: &mut Opened) -> PaneId {
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, cx| {
        shell
            .data
            .list_extension_folder(("p1", "f"), (PANELS, RUNNING));
        shell.on_data_changed(cx);
        shell.refresh(cx);
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        let mode = sidebar::Mode::Extension(panel);
        shell
            .sidebar
            .update(cx, |sidebar, cx| sidebar.choose_mode(mode, cx));
    });
    opened.window.run_until_parked();
    pictured(opened);
    shell.update(&mut opened.window, ShellView::refresh);
    opened.window.run_until_parked();
    let pane = PaneId::new("sidebar:git.changes").unwrap();
    let register = protocol::PaneFrame::Register {
        type_id: protocol::PaneTypeId::new("ext.git.changes").unwrap(),
        sdk: protocol::SDK_VERSION,
    };
    tell_shell(opened, (&pane, register));
    pane
}
