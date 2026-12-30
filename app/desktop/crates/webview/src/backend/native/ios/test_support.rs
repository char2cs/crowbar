use std::cell::Cell;
use std::sync::Arc;
use std::sync::atomic::{AtomicU32, Ordering};

use crate::backend::native::ios::uikit_platform::{Pages, UikitPlatform};
use crate::hosted_page::scheme::{ProtocolHandler, ProtocolRequest, ProtocolResponder};
use crate::hosted_page::view::{Bounds, Config, Kind, PageHandler, Visibility};

const UNIT: Bounds = Bounds {
    x: 0.0,
    y: 0.0,
    width: 1.0,
    height: 1.0,
};

#[derive(Default)]
pub(crate) struct Silent {
    asked: AtomicU32,
}

impl ProtocolHandler for Silent {
    fn handle(
        &self,
        _: ProtocolRequest,
        _: ProtocolResponder,
    ) {
        self.asked.fetch_add(1, Ordering::Relaxed);
    }
}

pub(crate) fn without_pages() -> UikitPlatform {
    UikitPlatform {
        scheme: "crowbar".into(),
        protocol: Arc::new(Silent::default()),
        pages: Pages::default(),
        last_parent: Cell::new(None),
    }
}

pub(crate) fn hidden_page(on_page: Option<PageHandler>) -> Config {
    Config {
        url: "crowbar://local/".into(),
        bounds: UNIT,
        kind: Kind::Core,
        visibility: Visibility::Hidden,
        background: None,
        initialization_script: None,
        on_ipc: Arc::new(|_| {}),
        on_page,
    }
}
