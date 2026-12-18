use std::path::PathBuf;
use std::rc::Rc;
use std::sync::Arc;

use gpui::{Entity, TestAppContext};
use keymap::ShellCommand;
use protocol::{PaneId, Params, ShellFrame};
use terminalview::Event;
use webview::{Call, Visibility};

use crate::panes::surface::kinds::core::core_panes::TERMINAL;
use crate::shell::ports::Ports;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::part::shell_parts::ShellParts;
use crate::shell::shell_view::compose::assembly::wiring::tabs::tab_strip::TAB_LIST_SCOPE;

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

fn shows_type(
    instance: &layout::PaneInstance,
    type_id: &str,
) -> bool {
    let content = panehost::ExtensionView::content_of(&instance.type_id, &instance.params);
    content.as_ref().unwrap_or(&instance.type_id).as_str() == type_id
}

pub(super) fn panes_of(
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

pub(super) fn review_command() -> keymap::ExtensionCommand {
    keymap::ExtensionCommand {
        extension: "git".to_owned(),
        id: "git.openReview".to_owned(),
        chord: String::new(),
        opens: Some(keymap::Opens::IdeTab("review".to_owned())),
    }
}

pub(super) fn run_extension(
    opened: &mut Opened,
    command: &keymap::ExtensionCommand,
) {
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, cx| {
        shell.run_extension_command(command, cx);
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
        sidebar::Sink::dispatch(&shell.data.commands(), chosen).unwrap();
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

pub(crate) struct Opened {
    pub(crate) shell: Entity<ShellView>,
    pub(crate) window: gpui::VisualTestContext,
    pub(crate) mock: Rc<webview::MockPlatform>,
    pub(crate) pane: PaneId,
    pub(super) preferences: Arc<crate::system::test_support::MemoryPreferences>,
    pub(super) space: Rc<crate::system::test_support::FakeSpace>,
    pub(super) quits: Rc<std::cell::Cell<usize>>,
    pub(super) drafts: crate::system::test_support::MemoryDraftFile,
    pub(super) streams: tokio::runtime::Runtime,
}

pub(super) fn start(opened: &mut Opened) {
    ready(opened);
    opened.shell.update_in(&mut opened.window, |shell, _, cx| {
        shell.data.lose_projects_snapshot();
        shell.data.lose_projects_snapshot();
        shell.update_landing(cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn ready(opened: &mut Opened) {
    let gate = opened
        .shell
        .read_with(&opened.window, |shell, _| shell.startup.clone());
    for input in [startup::Input::Restarted, startup::Input::Ready] {
        gate.update(&mut opened.window, |gate, cx| gate.apply(input, cx));
    }
    opened.window.run_until_parked();
}

pub(crate) fn open_shell(cx: &mut TestAppContext) -> Opened {
    let rig = shell_rig(cx);
    settled(window_over(rig, cx))
}

pub(super) fn open_shell_over(
    cx: &mut TestAppContext,
    documents: &Rc<crate::system::test_support::FakeDocuments>,
) -> Opened {
    let mut rig = shell_rig(cx);
    let documents = Rc::clone(documents);
    let source = move |_: &store::Store| -> crate::panes::surface::editor::document::document_source::SharedSource {
        Rc::<crate::system::test_support::FakeDocuments>::clone(&documents)
    };
    rig.parts.ports.documents = Rc::new(source);
    placed(settled(window_over(rig, cx)))
}

fn settled(mut opened: Opened) -> Opened {
    start(&mut opened);
    opened
        .window
        .executor()
        .advance_clock(crate::shell::shell_view::drive::events::stream::backend::SHOW_DELAY);
    opened.window.run_until_parked();
    opened
}

pub(super) struct Rig {
    pub(super) parts: ShellParts,
    mock: Rc<webview::MockPlatform>,
    pane: PaneId,
    preferences: Arc<crate::system::test_support::MemoryPreferences>,
    space: Rc<crate::system::test_support::FakeSpace>,
    quits: Rc<std::cell::Cell<usize>>,
    drafts: crate::system::test_support::MemoryDraftFile,
    streams: tokio::runtime::Runtime,
}

pub(super) const SPACE: &str = "p1";

fn frozen_clock() -> Rc<dyn layoutview::Clock> {
    let now = std::time::Instant::now();
    Rc::new(move || now)
}

fn fake_ports(
    preferences: &Arc<crate::system::test_support::MemoryPreferences>,
    (quits, drafts): (
        &Rc<std::cell::Cell<usize>>,
        &crate::system::test_support::MemoryDraftFile,
    ),
) -> Ports {
    let file = drafts.clone();
    let counted = Rc::clone(quits);
    Ports {
        clock: Arc::new(crate::system::test_support::FixedClock::at(0)),
        bytes: Arc::new(crate::system::test_support::MemoryFiles::default()),
        preferences: Arc::<crate::system::test_support::MemoryPreferences>::clone(preferences),
        haptics: Rc::new(crate::system::test_support::RecordingHaptics::default()),
        quit: Rc::new(move |_| counted.set(counted.get() + 1)),
        drafts: Rc::new(move || Box::new(file.clone())),
        documents: Rc::new(|data| Rc::new(data.documents())),
        layout_clock: frozen_clock(),
    }
}

fn undriven() -> tokio::runtime::Runtime {
    let mut runtime = tokio::runtime::Builder::new_current_thread();
    runtime.enable_all().build().unwrap()
}

pub(super) fn shell_rig(cx: &mut TestAppContext) -> Rig {
    cx.executor().allow_parking();
    cx.update(|cx| {
        ui::init(cx).expect("ui installs");
        ui::testing::open_float_windows(cx);
    });
    cx.update(editorview::init);
    let mut rig = crate::system::test_support::shell_rig();
    rig.space.select(SPACE);
    let pane = crate::system::test_support::synced_chat(&mut rig);
    let preferences = Arc::new(crate::system::test_support::MemoryPreferences::default());
    let quits = Rc::new(std::cell::Cell::new(0));
    let drafts = crate::system::test_support::MemoryDraftFile::default();
    let ports = fake_ports(&preferences, (&quits, &drafts));
    let link = Rc::new(crate::system::test_support::link_without_daemon());
    let (requests, queue) = async_channel::unbounded();
    let streams = undriven();
    let (data, data_queued) =
        crate::shell::inbox::signal::data_signal::start_data(&link, streams.handle(), &requests);
    let parts = ShellParts {
        state: rig.shell,
        link,
        preferences_path: PathBuf::from("/state/sidebar.json"),
        ports,
        data,
        data_queued,
        requests,
        queue,
    };
    Rig {
        parts,
        mock: rig.mock,
        pane,
        preferences,
        space: rig.space,
        quits,
        drafts,
        streams,
    }
}

pub(super) fn open_shell_unsettled(cx: &mut TestAppContext) -> Opened {
    let rig = shell_rig(cx);
    window_over(rig, cx)
}

fn window_over(
    rig: Rig,
    cx: &mut TestAppContext,
) -> Opened {
    let Rig {
        parts,
        mock,
        pane,
        preferences,
        space,
        quits,
        drafts,
        streams,
    } = rig;
    let window = cx.add_window(move |window, cx| ShellView::new(parts, window, cx));
    let shell = window.entity(cx).expect("the shell view");
    let owner: gpui::AnyWindowHandle = window.into();
    let window = gpui::VisualTestContext::from_window(owner, cx);
    window.run_until_parked();
    Opened {
        shell,
        window,
        mock,
        pane,
        preferences,
        space,
        quits,
        drafts,
        streams,
    }
}

pub(super) fn pictured(opened: &mut Opened) {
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

pub(super) fn page_focuses(mock: &webview::MockPlatform) -> usize {
    let focuses = |call: &&Call| matches!(call, Call::Focus { .. });
    mock.calls().iter().filter(focuses).count()
}

pub(super) const PLACED: webview::Bounds = webview::Bounds {
    x: 300.0,
    y: 40.0,
    width: 900.0,
    height: 700.0,
};

pub(super) fn register_chat(opened: &mut Opened) {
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

pub(super) fn open_started_shell(cx: &mut TestAppContext) -> Opened {
    placed(open_shell(cx))
}

pub(super) fn placed(mut opened: Opened) -> Opened {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
        cx.notify();
    });
    opened.window.run_until_parked();
    opened
}

pub(super) fn own_keyboard_by_page(opened: &mut Opened) {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.state.apply(Vec::new());
        shell.sync(cx);
    });
    opened.window.update(|window, _| window.activate_window());
    opened.window.run_until_parked();
}
