use crate::shell::inbox::signal::data_signal::{callbacks, follow_extensions};
use crate::shell::shell_state::ShellState;
use daemonapi::FakeDaemon;
use gpui::TestAppContext;
use protocol::DaemonTransport;
use protocol::PaneId;
use std::path::PathBuf;
use std::rc::Rc;
use std::sync::Arc;
use store::extensions::HostExtensionSet;

use crate::shell::ports::Ports;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::part::shell_parts::ShellParts;
use crate::shell::shell_view::test_support::opened::Opened;
use crate::shell::shell_view::test_support::space::SPACE;

pub(crate) struct Rig {
    pub(crate) parts: ShellParts,
    mock: Rc<webview::MockPlatform>,
    pane: PaneId,
    preferences: Arc<crate::system::test_support::MemoryPreferences>,
    space: Rc<crate::system::test_support::FakeSpace>,
    quits: Rc<std::cell::Cell<usize>>,
    drafts: crate::system::test_support::MemoryDraftFile,
    streams: tokio::runtime::Runtime,
    app_time_ahead: Rc<std::cell::Cell<std::time::Duration>>,
}

type AppClock = (
    Rc<std::cell::Cell<std::time::Duration>>,
    Rc<dyn layoutview::Clock>,
);

fn app_clock(executor: gpui::BackgroundExecutor) -> AppClock {
    let ahead = Rc::<std::cell::Cell<std::time::Duration>>::default();
    let read = Rc::clone(&ahead);
    (ahead, Rc::new(move || executor.now() + read.get()))
}

fn fake_ports(
    preferences: &Arc<crate::system::test_support::MemoryPreferences>,
    (quits, drafts): (
        &Rc<std::cell::Cell<usize>>,
        &crate::system::test_support::MemoryDraftFile,
    ),
    layout_clock: Rc<dyn layoutview::Clock>,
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
        layout_clock,
        extensions: Arc::new(HostExtensionSet::new(FakeDaemon::shared())),
    }
}

type Started = (
    tokio::runtime::Runtime,
    Rc<store::Store>,
    Arc<std::sync::atomic::AtomicBool>,
);

fn undriven_data(
    link: &crate::daemon::daemon_link::DaemonLink,
    requests: &async_channel::Sender<crate::shell::inbox::request::shell_request::ShellRequest>,
) -> Started {
    let mut runtime = tokio::runtime::Builder::new_current_thread();
    let streams = runtime.enable_all().build().unwrap();
    let (data, queued) =
        crate::shell::inbox::signal::data_signal::start_data(link, streams.handle(), requests);
    (streams, data, queued)
}

pub(crate) fn shell_rig(cx: &mut TestAppContext) -> Rig {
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
    let (app_time_ahead, clock) = app_clock(cx.executor());
    let ports = fake_ports(&preferences, (&quits, &drafts), clock);
    let link = Rc::new(crate::system::test_support::link_without_daemon());
    let (requests, queue) = async_channel::unbounded();
    let (streams, data, data_queued) = undriven_data(&link, &requests);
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
        app_time_ahead,
    }
}

impl Rig {
    pub(super) fn restore(
        &mut self,
        saved: &str,
    ) {
        let files = Arc::new(crate::system::test_support::MemoryFiles::default());
        files.seed(
            std::path::Path::new(crate::system::test_support::LAYOUT_PATH),
            saved,
        );
        let host = crate::system::test_support::mock_host(&self.mock);
        let space = Rc::clone(&self.space);
        self.parts.state = ShellState::new(host, files.store(), space).expect("state builds");
    }

    pub(super) fn keep(
        &self,
        draft: editor::Draft,
    ) {
        let mut drafts = crate::system::test_support::memory_drafts(&self.drafts);
        drafts.keep(draft).expect("the draft is kept");
    }

    pub(super) fn follow_daemon(
        &mut self,
        daemon: &Arc<FakeDaemon>,
    ) -> Arc<HostExtensionSet> {
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(daemon);
        let extensions = Arc::new(HostExtensionSet::new(Arc::clone(&transport)));
        follow_extensions(&extensions, &self.parts.requests);
        let (signal, outcome) = callbacks(&self.parts.requests, &self.parts.data_queued);
        let desk = store::HostDesk {
            extensions: Arc::clone(&extensions),
            ..self.parts.link.desk()
        };
        let wiring = store::Ports {
            desk,
            signal,
            outcome,
        };
        let (handle, hosts) = (self.streams.handle(), self.parts.link.hosts());
        self.parts.data = Rc::new(store::Store::start(handle, &transport, hosts, wiring));
        self.parts.ports.extensions = Arc::clone(&extensions);
        extensions
    }
}

pub(super) fn window_over(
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
        app_time_ahead,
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
        app_time_ahead,
    }
}
