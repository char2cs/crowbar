use std::rc::Rc;
use std::sync::Arc;

use panehost::{ExtensionView, IdeTab, Offer, PaneHost, PaneTables, ViewScope};
use protocol::{ExtensionId, HostId};
use webview::MockPlatform;

use crate::panes::surface::kinds::core::core_panes::register_core_panes;
use crate::system::test_support::NoDaemon;

pub(crate) const GIT_REVIEW: &str = "ext.git.review";

pub(crate) fn git_review() -> IdeTab {
    IdeTab {
        extension: ExtensionId::new("git").unwrap(),
        id: "review".to_owned(),
        title: "Review".to_owned(),
        entry: "ui/index.html#review".to_owned(),
        offer: Offer::Thread,
        opened_by: vec!["git.openReview".to_owned()],
    }
}

pub(crate) const DW_BOARD: &str = "ext.dw.board";

pub(super) fn dw_board() -> ExtensionView {
    ExtensionView {
        extension: ExtensionId::new("dw").unwrap(),
        id: "board".to_owned(),
        entry: "ui/index.html#board".to_owned(),
        scope: ViewScope::Folder,
    }
}

pub(crate) fn local() -> HostId {
    HostId::new("local").unwrap()
}

pub(crate) fn git_tables() -> PaneTables {
    let tables = PaneTables::default();
    tables.ide_tabs.declare(&local(), [git_review()]);
    tables.views.declare(&local(), [dw_board()]);
    tables
}

pub(crate) fn mock_host(mock: &Rc<MockPlatform>) -> PaneHost {
    mock_host_over(mock, git_tables())
}

pub(crate) fn mock_host_over(
    mock: &Rc<MockPlatform>,
    tables: PaneTables,
) -> PaneHost {
    let config = panehost::Config {
        scheme: "crowbar".into(),
        host: local(),
        page_handler: None,
    };
    let webviews = webview::Host::with_platform(Rc::<MockPlatform>::clone(mock));
    let mut host = PaneHost::new(config, webviews, tables, Arc::new(NoDaemon::timing_out()));
    register_core_panes(host.registry_mut(), "chat/index.html").unwrap();
    host
}
