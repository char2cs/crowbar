use std::rc::Rc;
use std::sync::Arc;

use daemonapi::NoDaemon;
use panehost::{Config, IdeTab, Offer, PaneHost, PaneTables, register_core_panes};
use protocol::{ExtensionId, HostId};
use webview::MockPlatform;

pub(crate) fn host(mock: &Rc<MockPlatform>) -> PaneHost {
    let local = HostId::new("local").unwrap();
    let tables = PaneTables::default();
    tables.ide_tabs.declare(&local, [diff()]);
    let config = Config {
        scheme: "crowbar".into(),
        host: local,
        page_handler: None,
    };
    let webviews = webview::Host::with_platform(Rc::<MockPlatform>::clone(mock));
    let mut host = PaneHost::new(config, webviews, tables, Arc::new(NoDaemon::timing_out()));
    register_core_panes(host.registry_mut(), "chat/index.html").unwrap();
    host
}

fn diff() -> IdeTab {
    IdeTab {
        extension: ExtensionId::new("git").unwrap(),
        id: "diff".to_owned(),
        title: "Diff".to_owned(),
        entry: "ui/index.html#diff".to_owned(),
        offer: Offer::Thread,
        opened_by: vec!["git.openDiff".to_owned()],
    }
}
