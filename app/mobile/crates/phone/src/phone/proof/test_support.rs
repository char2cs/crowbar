use std::rc::Rc;
use std::sync::Arc;

use webview::{Bounds, Config, Handle, Host, Kind, MockPlatform, ParentWindow, Visibility};

pub(super) fn web_view(mock: &Rc<MockPlatform>) -> Handle {
    let bounds = Bounds {
        x: 0.0,
        y: 0.0,
        width: 400.0,
        height: 684.0,
    };
    let config = Config {
        url: "crowbar://local/proof".into(),
        bounds,
        kind: Kind::Core,
        visibility: Visibility::Hidden,
        background: None,
        initialization_script: None,
        on_ipc: Arc::new(|_| {}),
        on_page: None,
    };
    let host = Host::with_platform(Rc::clone(mock) as Rc<_>);
    host.create_in(ParentWindow::UiKit(1), config).unwrap()
}
