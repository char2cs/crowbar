use std::rc::Rc;
use std::sync::Arc;

use layout::{Edge, Placement};
use panehost::{PaneWindow, VisiblePane};
use protocol::PaneId;
use webview::{Bounds, MockPlatform, ParentWindow};

use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};
use crate::shell::shell_state::ShellState;
use crate::system::test_support::{FakeSpace, MemoryFiles, mock_host};

pub(crate) struct ShellRig {
    pub(crate) shell: ShellState,
    pub(crate) mock: Rc<MockPlatform>,
    pub(crate) files: Arc<MemoryFiles>,
    pub(crate) space: Rc<FakeSpace>,
}

pub(crate) fn shell_rig() -> ShellRig {
    let mock = Rc::new(MockPlatform::default());
    let files = Arc::new(MemoryFiles::default());
    let space = Rc::new(FakeSpace::default());
    let port = Rc::<FakeSpace>::clone(&space);
    let shell = ShellState::new(mock_host(&mock), files.store(), port).unwrap();
    ShellRig {
        shell,
        mock,
        files,
        space,
    }
}

pub(crate) fn restarted(rig: ShellRig) -> ShellRig {
    let ShellRig {
        shell,
        mock,
        files,
        space,
    } = rig;
    drop(shell);
    let port = Rc::<FakeSpace>::clone(&space);
    let shell = ShellState::new(mock_host(&mock), files.store(), port).unwrap();
    ShellRig {
        shell,
        mock,
        files,
        space,
    }
}

pub(crate) fn open_chat(
    shell: &mut ShellState,
    thread: &str,
) {
    let nobody = PaneId::new("nobody").unwrap();
    let chat = protocol::PaneOpen {
        type_id: chat_type().unwrap(),
        params: chat_params(thread).unwrap(),
        file: None,
        url: None,
        mode: protocol::OpenMode::Kept,
    };
    let opened = shell.requested_open(&nobody, chat);
    shell.apply(opened);
}

pub(crate) fn open_chat_beside(
    shell: &mut ShellState,
    thread: &str,
) {
    let Some(tab) = shell.layout().tabs().first() else {
        return open_chat(shell, thread);
    };
    let placement = Placement {
        target: tab.pane_ids()[0].clone(),
        edge: Edge::Right,
    };
    let tab = tab.id();
    shell.open_chat_at(thread, (tab, placement));
}

fn window_area() -> Bounds {
    Bounds {
        x: 294.0,
        y: 42.0,
        width: 800.0,
        height: 600.0,
    }
}

fn square(
    pane: PaneId,
    bounds: Bounds,
) -> VisiblePane {
    VisiblePane::whole(pane, bounds, webview::Corners::default())
}

fn visible(shell: &ShellState) -> Vec<VisiblePane> {
    let area = window_area();
    shell.showing().map_or_else(Vec::new, |tab| {
        tab.pane_ids()
            .into_iter()
            .map(|pane| square(pane, area))
            .collect()
    })
}

pub(crate) fn synced_chat(rig: &mut ShellRig) -> PaneId {
    open_chat(&mut rig.shell, "t1");
    resync(rig);
    rig.shell.showing().unwrap().pane_ids()[0].clone()
}

pub(crate) fn covered_chat(rig: &mut ShellRig) -> PaneId {
    let chat = synced_chat(rig);
    let visible = visible(&rig.shell);
    let everything = panehost::Overlays {
        covered: panehost::Covered::Everything,
        ..panehost::Overlays::default()
    };
    let main = PaneWindow::new(ParentWindow::X11(9), visible).with_overlays(everything);
    rig.shell.sync((main, Vec::new()), &());
    let shot = webview::Snapshot::new((2, 1), vec![10, 20, 30, 255, 0, 0, 0, 0]);
    let view = rig.mock.live_views()[0];
    rig.mock.answer_capture(view, shot).unwrap();
    let notices = rig.shell.host().notices();
    while let Ok(notice) = notices.try_recv() {
        rig.shell.hear_page(notice);
    }
    chat
}

pub(crate) fn resync(rig: &mut ShellRig) {
    sync_shown(&mut rig.shell);
}

pub(crate) fn sync_shown(shell: &mut ShellState) {
    let visible = visible(shell);
    shell.sync(
        (PaneWindow::new(ParentWindow::X11(9), visible), Vec::new()),
        &(),
    );
}
