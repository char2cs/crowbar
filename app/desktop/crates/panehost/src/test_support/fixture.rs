use std::rc::Rc;
use std::sync::Arc;

use layout::{Command, Layout, PaneInstance, TabId};
use protocol::{
    HostId, Lifecycle, PaneId, PaneState, PaneTypeId, Params, ShellFrame, decode_shell_frame,
    encode,
};
use serde_json::json;
use webview::{Bounds, Call, MockPlatform, ParentWindow, Visibility};

use crate::catalog::Multiplicity;
use crate::catalog::PaneKind;
use crate::catalog::PaneLifecycle;
use crate::catalog::{PaneType, Surface};
use crate::pane_host::Keyboard;
use crate::pane_host::LayoutSnapshot;
use crate::pane_host::Overlays;
use crate::pane_host::PaneHost;
use crate::pane_host::PaneKinds;
use crate::pane_host::PaneWindow;
use crate::pane_host::VisiblePane;
use crate::pane_host::slot::Config;
use crate::pane_host::slot::HostEvent;
use crate::pane_host::slot::{Inbound, IpcMessage};
use crate::scheme::{DroppedFiles, PaneTables};
use crate::test_support::{MemoryDisk, Revocations};

pub(crate) struct Fixture {
    pub(crate) host: PaneHost,
    pub(crate) mock: Rc<MockPlatform>,
    pub(crate) layout: Layout,
    pub(crate) revoked: Arc<Revocations>,
    pub(crate) disk: Arc<MemoryDisk>,
}

impl Fixture {
    pub(crate) fn sync(
        &mut self,
        panes: &[PaneInstance],
        visible: &[&str],
        focused: Option<&str>,
    ) -> Vec<HostEvent> {
        self.sync_with(panes, visible, (focused, Keyboard::Pane))
    }

    pub(crate) fn sync_with(
        &mut self,
        panes: &[PaneInstance],
        visible: &[&str],
        (focused, keyboard): (Option<&str>, Keyboard),
    ) -> Vec<HostEvent> {
        let layout = layout_of(panes, focused);
        self.sync_layout(layout, visible, (focused, keyboard))
    }

    pub(crate) fn sync_layout(
        &mut self,
        layout: Layout,
        visible: &[&str],
        (focused, keyboard): (Option<&str>, Keyboard),
    ) -> Vec<HostEvent> {
        self.layout = layout;
        let snapshot = LayoutSnapshot::from_layout(&self.layout, window(WINDOW, visible))
            .with_focus(focused.map(|id| PaneId::new(id).unwrap()))
            .with_keyboard(keyboard);
        synced(&mut self.host, &snapshot)
    }

    pub(crate) fn sync_windows(
        &mut self,
        panes: &[PaneInstance],
        mut windows: Vec<PaneWindow>,
        (focused, keyboard): (Option<&str>, Keyboard),
    ) -> Vec<HostEvent> {
        self.layout = layout_of(panes, focused);
        let others = windows.split_off(1);
        let key = windows.pop().expect("a key window");
        let mut snapshot = LayoutSnapshot::from_layout(&self.layout, key)
            .with_focus(focused.map(|id| PaneId::new(id).unwrap()))
            .with_keyboard(keyboard);
        snapshot.others = others;
        synced(&mut self.host, &snapshot)
    }

    pub(crate) fn sync_panel(
        &mut self,
        panel: Option<crate::pane_host::SidebarPanel>,
    ) -> Vec<HostEvent> {
        let visible = panel
            .map(|panel| VisiblePane::sidebar(panel, bounds(), webview::Corners::default()))
            .transpose()
            .unwrap()
            .into_iter()
            .collect();
        let main = PaneWindow::new(WINDOW, visible);
        let snapshot = LayoutSnapshot::from_layout(&self.layout, main);
        synced(&mut self.host, &snapshot)
    }

    pub(crate) fn sync_modal(
        &mut self,
        page: crate::pane_host::ModalPage,
    ) -> crate::pane_host::SyncReport {
        let shown = VisiblePane::modal(page, bounds(), webview::Corners::default()).unwrap();
        let main = PaneWindow::new(WINDOW, vec![shown]);
        let snapshot = LayoutSnapshot::from_layout(&self.layout, main);
        self.host.sync(&snapshot)
    }

    pub(crate) fn sync_under(
        &mut self,
        panes: &[PaneInstance],
        visible: &[&str],
        overlays: Overlays,
    ) -> Vec<HostEvent> {
        self.layout = layout_of(panes, visible.first().copied());
        let focus = self
            .layout
            .showing("")
            .and_then(|tab| tab.focused().cloned());
        let main = window(WINDOW, visible).with_overlays(overlays);
        let snapshot = LayoutSnapshot::from_layout(&self.layout, main)
            .with_focus(focus)
            .with_keyboard(Keyboard::Pane);
        synced(&mut self.host, &snapshot)
    }

    pub(crate) fn sync_typing(
        &mut self,
        panes: &[PaneInstance],
        focused: Option<&str>,
        overlays: Overlays,
    ) -> Vec<HostEvent> {
        self.layout = layout_of(panes, focused);
        let main = window(WINDOW, &["p1"]).with_overlays(overlays);
        let snapshot = LayoutSnapshot::from_layout(&self.layout, main)
            .with_focus(focused.map(|id| PaneId::new(id).unwrap()));
        synced(&mut self.host, &snapshot)
    }

    pub(crate) fn sync_kinds(
        &mut self,
        panes: &[PaneInstance],
        visible: &[&str],
        kinds: &dyn PaneKinds,
    ) -> Vec<HostEvent> {
        self.layout = layout_of(panes, None);
        let focus = self
            .layout
            .showing("")
            .and_then(|tab| tab.focused().cloned());
        let snapshot = LayoutSnapshot::from_layout(&self.layout, window(WINDOW, visible))
            .with_focus(focus)
            .with_kinds(kinds);
        synced(&mut self.host, &snapshot)
    }

    pub(crate) fn freeze_covered(&mut self) {
        for view in self.mock.live_views() {
            let shot = webview::Snapshot::new((1, 1), vec![0, 0, 0, 255]);
            let answered = self.mock.answer_capture(view, shot).is_ok();
            assert!(answered || !self.mock.calls().is_empty());
        }
        let notices = std::iter::from_fn(|| self.host.notices().try_recv().ok());
        for notice in notices.collect::<Vec<_>>() {
            self.host.take_notice(notice).unwrap();
        }
        for page in self.host.frozen_pages() {
            self.host.painted(&page.at.pane, page.ticket).unwrap();
        }
    }

    pub(crate) fn ipc(
        &mut self,
        message: impl Into<Inbound>,
    ) -> Vec<HostEvent> {
        self.host.handle_ipc(message, &self.layout).unwrap()
    }

    pub(crate) fn frames_to(
        &self,
        view: webview::Id,
        from: usize,
    ) -> Vec<ShellFrame> {
        let calls = self.mock.calls().into_iter().skip(from);
        let own = calls.filter(|call| matches!(call, Call::Eval { id, .. } if *id == view));
        own.filter_map(frame_of).collect()
    }

    pub(crate) fn view_of(
        &self,
        pane: &str,
    ) -> webview::Id {
        self.page_of(pane).0
    }

    fn page_of(
        &self,
        pane: &str,
    ) -> (webview::Id, String) {
        let pane = PaneId::new(pane).unwrap();
        let slot = self.host.panes.get(&pane).and_then(|runtime| runtime.slot);
        let slot = slot
            .and_then(|id| self.host.pool.get(id))
            .expect("a live page");
        (slot.handle.id(), slot.owner.token().as_str().to_owned())
    }

    pub(crate) fn post(
        &mut self,
        pane: &str,
        frame: &str,
    ) -> Vec<HostEvent> {
        let envelope = self.envelope(pane, frame);
        self.mock
            .simulate_ipc(self.view_of(pane), &envelope)
            .unwrap();
        self.delivered()
    }

    pub(crate) fn envelope(
        &self,
        pane: &str,
        frame: &str,
    ) -> String {
        let (view, token) = self.page_of(pane);
        let calls = self.mock.calls().into_iter().rev();
        let mut addresses = calls.filter_map(|call| address_of(call, view));
        let generation = addresses.next().expect("the page was loaded");
        format!("{token}.{generation}:{frame}")
    }

    pub(crate) fn load_again(
        &mut self,
        pane: &str,
        type_id: &str,
    ) -> Vec<HostEvent> {
        let (view, token) = self.page_of(pane);
        let calls = self.mock.calls().into_iter().rev();
        let mut loads = calls.filter_map(|call| load_address_of(call, view));
        let generation = loads.next().expect("the page was loaded");
        let envelope = format!("{token}.{generation}:{}", registration(type_id));
        self.mock.simulate_ipc(view, &envelope).unwrap();
        self.delivered()
    }

    pub(crate) fn delivered(&mut self) -> Vec<HostEvent> {
        let inbox = self.host.inbox();
        let messages: Vec<_> = std::iter::from_fn(|| inbox.try_recv().ok()).collect();
        messages
            .into_iter()
            .flat_map(|message| self.ipc(message))
            .collect()
    }
}

fn address_of(
    call: Call,
    view: webview::Id,
) -> Option<String> {
    let Call::Eval { id, script } = &call else {
        return load_address_of(call, view);
    };
    let (_, generation) = script.rsplit_once("__crowbarReaddress(")?;
    (*id == view).then(|| generation.trim_end_matches(')').to_owned())
}

fn load_address_of(
    call: Call,
    view: webview::Id,
) -> Option<String> {
    let (Call::Navigate { id, url } | Call::Readdress { id, url }) = call else {
        return None;
    };
    let (_, generation) = url.rsplit_once("g=").filter(|_| id == view)?;
    Some(generation.to_owned())
}

fn synced(
    host: &mut PaneHost,
    snapshot: &LayoutSnapshot<'_>,
) -> Vec<HostEvent> {
    let report = host.sync(snapshot);
    assert!(report.failure.is_none(), "{:?}", report.failure);
    report.events
}

pub(crate) fn window(
    parent: ParentWindow,
    visible: &[&str],
) -> PaneWindow {
    PaneWindow::new(parent, visible.iter().map(|id| visible_pane(id)).collect())
}

fn visible_pane(id: &str) -> VisiblePane {
    VisiblePane::whole(PaneId::new(id).unwrap(), bounds(), rounded_top_left())
}

fn rounded_top_left() -> webview::Corners {
    webview::Corners {
        top_left: 9.0,
        ..webview::Corners::default()
    }
}

fn open_pane(
    layout: &mut Layout,
    instance: &PaneInstance,
) {
    layout
        .apply(Command::OpenPane {
            tab: TabId(1),
            instance: instance.clone(),
            placement: None,
        })
        .unwrap();
}

fn focus_pane(
    layout: &mut Layout,
    pane: &str,
) {
    layout
        .apply(Command::FocusPane {
            pane: PaneId::new(pane).unwrap(),
        })
        .unwrap();
}

fn layout_of(
    panes: &[PaneInstance],
    focused: Option<&str>,
) -> Layout {
    let mut layout = Layout::default();
    layout
        .apply(Command::AddTab {
            id: TabId(1),
            title: "t".into(),
            space: layout::SpaceId::default(),
        })
        .unwrap();
    if panes.first().is_some_and(|first| !first.type_id.is_chat()) {
        open_pane(&mut layout, &instance("host-chat", PaneTypeId::CHAT));
    }
    for instance in panes {
        open_pane(&mut layout, instance);
    }
    if let Some(pane) = focused {
        focus_pane(&mut layout, pane);
    }
    layout
}

pub(crate) const WINDOW: ParentWindow = ParentWindow::X11(1);

pub(crate) fn pane_type(
    id: &str,
    lifecycle: PaneLifecycle,
) -> PaneType {
    PaneType {
        id: PaneTypeId::new(id).unwrap(),
        title: id.into(),
        entry: "x/index.html".into(),
        kind: PaneKind::Web,
        lifecycle,
        multiplicity: Multiplicity::Many,
        surface: id.starts_with("ext.").then_some(Surface::IdeTab),
    }
}

fn register_board(host: &mut PaneHost) {
    let board = PaneType {
        surface: Some(Surface::View),
        ..pane_type("ext.git.board", PaneLifecycle::Parkable)
    };
    host.registry_mut().register(board).unwrap();
}

pub(crate) fn fixture() -> Fixture {
    let mock = Rc::new(MockPlatform::default());
    let config = Config {
        scheme: "crowbar".into(),
        host: HostId::new("local").unwrap(),
        page_handler: None,
    };
    let webviews = webview::Host::with_platform(Rc::<MockPlatform>::clone(&mock));
    let revoked = Arc::<Revocations>::default();
    let transport: Arc<dyn protocol::DaemonTransport> = Arc::<Revocations>::clone(&revoked);
    let disk = Arc::<MemoryDisk>::default();
    let tables = PaneTables {
        dropped: DroppedFiles::new(Arc::<MemoryDisk>::clone(&disk)),
        ..PaneTables::default()
    };
    let mut host = PaneHost::new(config, webviews, tables, transport);
    host.registry_mut()
        .register(pane_type("core.chat", PaneLifecycle::Parkable))
        .unwrap();
    host.registry_mut()
        .register(pane_type("core.term", PaneLifecycle::KeepAlive))
        .unwrap();
    host.registry_mut()
        .register(pane_type("core.scratch", PaneLifecycle::DestroyOnHide))
        .unwrap();
    host.registry_mut()
        .register(pane_type("ext.git.review", PaneLifecycle::Parkable))
        .unwrap();
    register_board(&mut host);
    Fixture {
        host,
        mock,
        layout: Layout::default(),
        revoked,
        disk,
    }
}

pub(crate) fn instance(
    id: &str,
    type_id: &str,
) -> PaneInstance {
    PaneInstance {
        pane_id: PaneId::new(id).unwrap(),
        type_id: PaneTypeId::new(type_id).unwrap(),
        params: Params::default().with("threadId", id).unwrap(),
        state: PaneState::new(json!({"from": id})).unwrap(),
    }
}

pub(crate) fn browser_at(
    id: &str,
    url: &str,
) -> PaneInstance {
    PaneInstance {
        state: PaneState::new(json!({ "url": url })).unwrap(),
        ..instance(id, "core.browser")
    }
}

pub(crate) fn bounds() -> Bounds {
    Bounds {
        x: 10.0,
        y: 20.0,
        width: 300.0,
        height: 200.0,
    }
}

fn frame_of(call: Call) -> Option<ShellFrame> {
    let Call::Eval { script, .. } = call else {
        return None;
    };
    let literal = script
        .split_once("__crowbarReceive(")
        .and_then(|(_, rest)| rest.strip_suffix(')'))?;
    let text: String = serde_json::from_str(literal).unwrap();
    Some(decode_shell_frame(&text).unwrap())
}

pub(crate) fn frames_sent(mock: &MockPlatform) -> Vec<ShellFrame> {
    mock.calls().into_iter().filter_map(frame_of).collect()
}

pub(crate) fn lifecycle_events(mock: &MockPlatform) -> Vec<Lifecycle> {
    frames_sent(mock)
        .into_iter()
        .filter_map(|frame| match frame {
            ShellFrame::Lifecycle { event, .. } => Some(event),
            _ => None,
        })
        .collect()
}

pub(crate) fn composing(instance: PaneInstance) -> Layout {
    let mut layout = Layout::default();
    layout
        .apply(Command::Compose {
            space: layout::SpaceId::default(),
            instance,
        })
        .unwrap();
    layout
}

pub(crate) fn last_lifecycle(mock: &MockPlatform) -> Option<(Lifecycle, Params)> {
    let mut frames = frames_sent(mock).into_iter().rev();
    frames.find_map(|frame| match frame {
        ShellFrame::Lifecycle { event, params, .. } => Some((event, params)),
        _ => None,
    })
}

pub(crate) fn register(
    f: &mut Fixture,
    pane: &str,
    type_id: &str,
) -> Vec<HostEvent> {
    f.ipc(IpcMessage {
        pane: PaneId::new(pane).unwrap(),
        text: registration(type_id),
    })
}

fn registration(type_id: &str) -> String {
    let register = protocol::PaneFrame::Register {
        type_id: PaneTypeId::new(type_id).unwrap(),
        sdk: protocol::SDK_VERSION,
    };
    encode(&register).unwrap()
}

fn is_shown(call: &Call) -> bool {
    matches!(
        call,
        Call::SetVisibility {
            visibility: Visibility::Shown,
            ..
        }
    )
}

pub(crate) fn shown(mock: &MockPlatform) -> usize {
    mock.calls().iter().filter(|call| is_shown(call)).count()
}

pub(crate) fn blank_config(kind: webview::Kind) -> webview::Config {
    webview::Config {
        url: String::new(),
        bounds: bounds(),
        kind,
        visibility: Visibility::Hidden,
        background: None,
        initialization_script: None,
        on_ipc: Arc::new(|_| {}),
        on_page: None,
    }
}

pub(crate) fn view_ids(count: usize) -> Vec<webview::Id> {
    let host = webview::Host::with_platform(Rc::new(MockPlatform::default()));
    (0..count)
        .map(|_| {
            let config = blank_config(webview::Kind::Core);
            host.create_in(ParentWindow::X11(1), config).unwrap().id()
        })
        .collect()
}
