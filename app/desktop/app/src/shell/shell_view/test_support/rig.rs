use std::path::PathBuf;
use std::rc::Rc;
use std::sync::Arc;

use gpui::{Entity, TestAppContext};

use crate::shell::ports::Ports;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::assembly::shell_parts::ShellParts;

pub(in crate::shell::shell_view) struct Opened {
    pub(in crate::shell::shell_view) shell: Entity<ShellView>,
    pub(in crate::shell::shell_view) window: gpui::VisualTestContext,
    pub(in crate::shell::shell_view) mock: Rc<webview::MockPlatform>,
    pub(in crate::shell::shell_view) pane: protocol::PaneId,
    pub(in crate::shell::shell_view) preferences: Arc<crate::test_support::MemoryPreferences>,
    pub(in crate::shell::shell_view) space: Rc<crate::test_support::FakeSpace>,
    pub(in crate::shell::shell_view) quits: Rc<std::cell::Cell<usize>>,
    pub(in crate::shell::shell_view) drafts: crate::test_support::MemoryDraftFile,
    pub(in crate::shell::shell_view) streams: tokio::runtime::Runtime,
}

pub(in crate::shell::shell_view) fn start(opened: &mut Opened) {
    ready(opened);
    opened.shell.update_in(&mut opened.window, |shell, _, cx| {
        shell.data.lose_projects_snapshot();
        shell.data.lose_projects_snapshot();
        shell.update_landing(cx);
    });
    opened.window.run_until_parked();
}

pub(in crate::shell::shell_view) fn ready(opened: &mut Opened) {
    let gate = opened
        .shell
        .read_with(&opened.window, |shell, _| shell.startup.clone());
    for input in [startup::Input::Restarted, startup::Input::Ready] {
        gate.update(&mut opened.window, |gate, cx| gate.apply(input, cx));
    }
    opened.window.run_until_parked();
}

pub(in crate::shell::shell_view) fn open_shell(cx: &mut TestAppContext) -> Opened {
    let rig = shell_rig(cx);
    settled(window_over(rig, cx))
}

pub(in crate::shell::shell_view) fn open_shell_over(
    cx: &mut TestAppContext,
    documents: &Rc<crate::test_support::FakeDocuments>,
) -> Opened {
    let mut rig = shell_rig(cx);
    let documents = Rc::clone(documents);
    let source = move |_: &store::Store| -> crate::panes::editor::document_source::SharedSource {
        Rc::<crate::test_support::FakeDocuments>::clone(&documents)
    };
    rig.parts.ports.documents = Rc::new(source);
    placed(settled(window_over(rig, cx)))
}

pub(in crate::shell::shell_view) fn settled(mut opened: Opened) -> Opened {
    start(&mut opened);
    opened
        .window
        .executor()
        .advance_clock(crate::shell::shell_view::events::backend::SHOW_DELAY);
    opened.window.run_until_parked();
    opened
}

pub(in crate::shell::shell_view) struct Rig {
    pub(in crate::shell::shell_view) parts: ShellParts,
    mock: Rc<webview::MockPlatform>,
    pane: protocol::PaneId,
    preferences: Arc<crate::test_support::MemoryPreferences>,
    space: Rc<crate::test_support::FakeSpace>,
    quits: Rc<std::cell::Cell<usize>>,
    drafts: crate::test_support::MemoryDraftFile,
    streams: tokio::runtime::Runtime,
}

pub(in crate::shell::shell_view) const SPACE: &str = "p1";

pub(in crate::shell::shell_view) fn frozen_clock() -> Rc<dyn layoutview::Clock> {
    let now = std::time::Instant::now();
    Rc::new(move || now)
}

pub(in crate::shell::shell_view) fn fake_ports(
    preferences: &Arc<crate::test_support::MemoryPreferences>,
    (quits, drafts): (
        &Rc<std::cell::Cell<usize>>,
        &crate::test_support::MemoryDraftFile,
    ),
) -> Ports {
    let file = drafts.clone();
    let counted = Rc::clone(quits);
    Ports {
        clock: Arc::new(crate::test_support::FixedClock::at(0)),
        bytes: Arc::new(crate::test_support::MemoryFiles::default()),
        preferences: Arc::<crate::test_support::MemoryPreferences>::clone(preferences),
        haptics: Rc::new(crate::test_support::RecordingHaptics::default()),
        quit: Rc::new(move |_| counted.set(counted.get() + 1)),
        drafts: Rc::new(move || Box::new(file.clone())),
        documents: Rc::new(|data| Rc::new(data.documents())),
        layout_clock: frozen_clock(),
    }
}

pub(in crate::shell::shell_view) fn undriven() -> tokio::runtime::Runtime {
    let mut runtime = tokio::runtime::Builder::new_current_thread();
    runtime.enable_all().build().unwrap()
}

pub(in crate::shell::shell_view) fn shell_rig(cx: &mut TestAppContext) -> Rig {
    cx.executor().allow_parking();
    cx.update(|cx| {
        ui::init(cx).expect("ui installs");
        ui::testing::open_float_windows(cx);
    });
    cx.update(editorview::init);
    let mut rig = crate::test_support::shell_rig();
    rig.space.select(SPACE);
    let pane = crate::test_support::synced_chat(&mut rig);
    let preferences = Arc::new(crate::test_support::MemoryPreferences::default());
    let quits = Rc::new(std::cell::Cell::new(0));
    let drafts = crate::test_support::MemoryDraftFile::default();
    let ports = fake_ports(&preferences, (&quits, &drafts));
    let link = Rc::new(crate::test_support::link_without_daemon());
    let (requests, queue) = async_channel::unbounded();
    let streams = undriven();
    let (data, data_queued) =
        crate::shell::inbox::data_signal::start_data(&link, streams.handle(), &requests);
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

pub(in crate::shell::shell_view) fn open_shell_unsettled(cx: &mut TestAppContext) -> Opened {
    let rig = shell_rig(cx);
    window_over(rig, cx)
}

pub(in crate::shell::shell_view) fn window_over(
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

pub(in crate::shell::shell_view) fn pictured(opened: &mut Opened) {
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

pub(in crate::shell::shell_view) fn page_focuses(mock: &webview::MockPlatform) -> usize {
    let focuses = |call: &&webview::Call| matches!(call, webview::Call::Focus { .. });
    mock.calls().iter().filter(focuses).count()
}

pub(in crate::shell::shell_view) const PLACED: webview::Bounds = webview::Bounds {
    x: 300.0,
    y: 40.0,
    width: 900.0,
    height: 700.0,
};

pub(in crate::shell::shell_view) fn register_chat(opened: &mut Opened) {
    let register = protocol::PaneFrame::Register {
        type_id: crate::panes::kinds::core_panes::chat_type()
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

pub(in crate::shell::shell_view) fn open_started_shell(cx: &mut TestAppContext) -> Opened {
    placed(open_shell(cx))
}

pub(in crate::shell::shell_view) fn placed(mut opened: Opened) -> Opened {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
        cx.notify();
    });
    opened.window.run_until_parked();
    opened
}

pub(in crate::shell::shell_view) fn own_keyboard_by_page(opened: &mut Opened) {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.state.apply(Vec::new());
        shell.sync(cx);
    });
    opened.window.update(|window, _| window.activate_window());
    opened.window.run_until_parked();
}
