use std::cell::Cell;
use std::sync::Arc;
use std::sync::atomic::{AtomicU32, Ordering};

use crate::backend::native::ios::uikit_platform::{Pages, UikitPlatform};
use crate::hosted_page::scheme::{ProtocolHandler, ProtocolRequest, ProtocolResponder};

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
