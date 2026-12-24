use std::sync::Arc;

use daemonapi::FakeDaemon;
use gpui::{Context, Entity, TestAppContext, VisualTestContext, Window};
use layout::{Tab, TabId};
use protocol::PaneId;
use sidebarview::Sidebar;

use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::test_support::{
    Opened, PLACED, SPACE, open_shell_to, open_started_shell, tab_of as tab_showing,
};
use crate::system::test_support::{local, open_chat};

pub(crate) const FLOATING: webview::ParentWindow = webview::ParentWindow::X11(10);
pub(crate) const MAIN: webview::ParentWindow = webview::ParentWindow::X11(9);

pub(crate) fn act_in<R>(
    shell: &Entity<ShellView>,
    at: &mut VisualTestContext,
    act: impl FnOnce(&mut ShellView, &mut Window, &mut Context<'_, ShellView>) -> R,
) -> R {
    at.update(|window, cx| shell.update(cx, |shell, cx| act(shell, window, cx)))
}

pub(crate) fn tabs(opened: &Opened) -> Vec<TabId> {
    opened.shell.read_with(&opened.window, |shell, _| {
        shell.state.layout().tabs().iter().map(Tab::id).collect()
    })
}

pub(crate) fn tab_of(
    opened: &Opened,
    tab: TabId,
) -> Option<Tab> {
    opened.shell.read_with(&opened.window, |shell, _| {
        shell.state.layout().tab(tab).cloned()
    })
}

pub(crate) fn with_two_tabs(cx: &mut TestAppContext) -> Opened {
    let mut opened = open_started_shell(cx);
    opened.shell.update(&mut opened.window, |shell, cx| {
        open_chat(&mut shell.state, "t2");
        shell.refresh(cx);
    });
    opened.window.run_until_parked();
    opened
}

pub(crate) fn float(
    opened: &mut Opened,
    tab: TabId,
) -> VisualTestContext {
    float_at(opened, (tab, FLOATING))
}

pub(crate) fn float_at(
    opened: &mut Opened,
    (tab, parent): (TabId, webview::ParentWindow),
) -> VisualTestContext {
    opened
        .shell
        .update(&mut opened.window, |shell, cx| shell.float_tab(tab, cx));
    opened.window.run_until_parked();
    let window = opened.shell.read_with(&opened.window, |shell, _| {
        shell
            .pane_area
            .pips
            .0
            .get(&tab)
            .map(|pip| pip.window)
            .expect("a floating window")
    });
    opened.shell.update(&mut opened.window, |shell, cx| {
        let pip = shell
            .pane_area
            .pips
            .0
            .get_mut(&tab)
            .expect("a floating window");
        pip.placement = Some((parent, PLACED));
        shell.sync(cx);
    });
    opened.window.run_until_parked();
    VisualTestContext::from_window(window, &opened.window)
}

pub(crate) fn moved_to(
    opened: &Opened,
    parent: webview::ParentWindow,
) -> usize {
    let moved = |call: &&webview::Call| matches!(call, webview::Call::Reparent { parent: to, .. } if *to == parent);
    opened.mock.calls().iter().filter(moved).count()
}

pub(crate) fn listed(opened: &mut Opened) -> usize {
    let slots = ["tab-slot-0", "tab-slot-1"];
    let found = slots.map(|slot| opened.window.debug_bounds(slot).is_some());
    found.iter().filter(|shown| **shown).count()
}

pub(crate) fn panel_of(
    panel: &PaneId,
    tab: TabId,
) -> PaneId {
    PaneId::new(format!("{}:{}", panel.as_str(), tab.0)).expect("a pane id")
}

pub(crate) fn windows(opened: &mut Opened) -> usize {
    opened.window.update(|_, cx| cx.windows().len())
}

pub(crate) fn floating_count(opened: &Opened) -> usize {
    opened.shell.read_with(&opened.window, |shell, _| {
        shell.state.layout().floating().count()
    })
}

const RUNNING: &str = r#"{"extensions":[{"id":"git","desired":"enabled","state":"running"}],"safeMode":{"active":false,"blamed":[]}}"#;

pub(crate) struct Popped {
    pub(crate) opened: Opened,
    pub(crate) pip: VisualTestContext,
    pub(crate) floated: TabId,
    pub(crate) daemon: Arc<FakeDaemon>,
    pub(crate) extensions: Arc<store::extensions::HostExtensionSet>,
}

pub(crate) fn popped(
    cx: &mut TestAppContext,
    contributed: &str,
) -> Popped {
    let daemon = FakeDaemon::shared();
    daemon.ok("GET", "/v1/extensions/contributions", contributed);
    daemon.ok("GET", "/v1/permissions", "[]");
    daemon.ok("GET", "/v1/settings", "[]");
    daemon.ok("GET", "/v1/extensions", RUNNING);
    let (mut opened, extensions) = open_shell_to(cx, &daemon);
    let followed = extensions.on(&local());
    opened
        .streams
        .block_on(followed.connect())
        .expect("connected");
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.data.list_projects(&[SPACE]);
        shell.data.list_chat((SPACE, "t1"), "t1");
        shell.data.list_chat((SPACE, "t2"), "t2");
        shell.data.sync_projects();
        shell.on_data_changed(cx);
        open_chat(&mut shell.state, "t2");
        shell.refresh(cx);
    });
    opened.window.run_until_parked();
    let floated = tab_showing(&mut opened, "t2");
    let pip = float(&mut opened, floated);
    Popped {
        opened,
        pip,
        floated,
        daemon,
        extensions,
    }
}

fn choose_in(
    (shell, seat): (&mut ShellView, Seat),
    window: &mut Window,
    cx: &mut Context<'_, ShellView>,
) {
    let panel = sidebar::ExtensionPanel::new("git", "changes");
    let sidebar = shell.sidebar_of(seat).clone();
    sidebar.update(cx, |sidebar, cx| {
        sidebar.choose_mode(sidebar::Mode::Extension(panel), cx);
        open_floating((sidebar, seat), window, cx);
    });
}

fn open_floating(
    (sidebar, seat): (&mut Sidebar, Seat),
    window: &mut Window,
    cx: &mut Context<'_, Sidebar>,
) {
    if seat != Seat::Main {
        sidebar.toggle(window, cx);
    }
}

fn holds(
    layout: &layout::Layout,
    (tab, type_id): (&Tab, &str),
) -> bool {
    let panes = tab.pane_ids();
    let mut held = panes.iter().filter_map(|pane| layout.pane(pane));
    held.any(|pane| pane.type_id.as_str() == type_id)
}

fn shows_changes(
    call: &webview::Call,
    view: webview::Id,
) -> bool {
    matches!(call, webview::Call::Navigate { id, url } if *id == view && url.contains("changes.html"))
}

fn placement_of(
    call: &webview::Call,
    view: webview::Id,
) -> Option<webview::ParentWindow> {
    match call {
        webview::Call::Create { id, parent, .. } | webview::Call::Reparent { id, parent } => {
            (*id == view).then_some(*parent)
        },
        _ => None,
    }
}

fn parent_of(
    calls: &[webview::Call],
    view: webview::Id,
) -> Option<webview::ParentWindow> {
    calls.iter().rev().find_map(|call| placement_of(call, view))
}

impl Popped {
    pub(crate) fn mode_of(
        &self,
        seat: Seat,
    ) -> sidebar::Mode {
        let read =
            |shell: &ShellView, cx: &gpui::App| shell.sidebar_of(seat).read(cx).preferences().mode;
        self.opened.shell.read_with(&self.opened.window, read)
    }

    pub(crate) fn tabs_holding(
        &self,
        type_id: &str,
    ) -> Vec<TabId> {
        self.opened
            .shell
            .read_with(&self.opened.window, |shell, _| {
                let layout = shell.state.layout();
                let holds = |tab: &&Tab| holds(layout, (tab, type_id));
                layout.tabs().iter().filter(holds).map(Tab::id).collect()
            })
    }

    pub(crate) fn use_window(&mut self) {
        self.pip.update(|window, _| window.activate_window());
        self.pip.run_until_parked();
    }

    pub(crate) fn use_main_window(&mut self) {
        self.opened
            .window
            .update(|window, _| window.activate_window());
        self.opened.window.run_until_parked();
    }

    pub(crate) fn close_window(&mut self) {
        let tab = self.floated;
        let dock = |shell: &mut ShellView, cx: &mut Context<'_, ShellView>| shell.dock_pip(tab, cx);
        self.opened.shell.update(&mut self.opened.window, dock);
        self.opened.window.run_until_parked();
    }

    pub(crate) fn drive(&mut self) {
        let sent = self.opened.streams.spawn(async {});
        self.opened.streams.block_on(sent).expect("driven");
        self.opened.window.run_until_parked();
    }

    pub(crate) fn choose_changes(
        &mut self,
        seat: Seat,
    ) {
        let shell = self.opened.shell.clone();
        let window = shell.read_with(&self.opened.window, |shell, _| shell.window_of_seat(seat));
        let mut at = VisualTestContext::from_window(window, &self.opened.window);
        act_in(&shell, &mut at, |shell, window, cx| {
            choose_in((shell, seat), window, cx);
        });
        self.opened.window.run_until_parked();
        self.pip.run_until_parked();
    }

    pub(crate) fn panel_pages(&self) -> Vec<(webview::Id, webview::ParentWindow)> {
        let calls = self.opened.mock.calls();
        let live = self.opened.mock.live_views().into_iter();
        let shown = live.filter(|view| calls.iter().any(|call| shows_changes(call, *view)));
        let placed = shown.filter_map(|view| Some((view, parent_of(&calls, view)?)));
        let mut pages: Vec<(webview::Id, webview::ParentWindow)> = placed.collect();
        pages.sort_by_key(|(_, parent)| *parent != MAIN);
        pages
    }

    pub(crate) fn posted(&self) -> Vec<serde_json::Value> {
        let seen = self.daemon.seen().into_iter();
        let posts = seen.filter(|seen| seen.method == "POST");
        posts.filter_map(|seen| seen.body).collect()
    }
}
