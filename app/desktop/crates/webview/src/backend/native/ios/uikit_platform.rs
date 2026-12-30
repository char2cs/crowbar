use std::cell::{Cell, RefCell};
use std::collections::HashMap;
use std::rc::Rc;
use std::sync::Arc;

use objc2::MainThreadMarker;

use crate::backend::host_config::HostConfig;
use crate::backend::native::ios::page::Page;
use crate::backend::platform::Platform;
use crate::error::{Error, Result};
use crate::hosted_page::scheme::ProtocolHandler;
use crate::hosted_page::view::Id;

pub(super) type Pages = Rc<RefCell<HashMap<Id, Rc<Page>>>>;

pub(crate) struct UikitPlatform {
    pub(super) scheme: String,
    pub(super) protocol: Arc<dyn ProtocolHandler>,
    pub(super) pages: Pages,
    pub(super) last_parent: Cell<Option<usize>>,
    pub(super) main_thread: MainThreadMarker,
}

impl UikitPlatform {
    pub(crate) fn start(config: HostConfig) -> Result<Self> {
        let main_thread = MainThreadMarker::new().ok_or(Error::NotMainThread)?;
        Ok(Self {
            scheme: config.scheme,
            protocol: config.protocol,
            pages: Pages::default(),
            last_parent: Cell::new(None),
            main_thread,
        })
    }

    pub(super) fn page(
        &self,
        id: Id,
    ) -> Result<Rc<Page>> {
        self.pages
            .borrow()
            .get(&id)
            .cloned()
            .ok_or(Error::UnknownWebView(id))
    }
}

impl Platform for UikitPlatform {}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::hosted_page::scheme::{ProtocolRequest, ProtocolResponder};

    struct Silent;

    impl ProtocolHandler for Silent {
        fn handle(
            &self,
            _: ProtocolRequest,
            _: ProtocolResponder,
        ) {
        }
    }

    #[test]
    fn web_views_are_started_on_the_main_thread_only() {
        let config = HostConfig {
            scheme: "crowbar".into(),
            protocol: Arc::new(Silent),
            data_dir: None,
        };
        let refused = std::thread::spawn(|| UikitPlatform::start(config).err().is_some());
        assert!(refused.join().unwrap());
    }
}
