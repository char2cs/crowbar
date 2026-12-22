use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::{DaemonRequest, DaemonTransport, RelayEndpoint, RelayScope, Responder};

use crate::test_support::{BOX_PROVIDERS_PATH, FakeDaemon};

pub(crate) struct SlowDaemon {
    inner: Arc<FakeDaemon>,
    waiting: Mutex<Vec<(DaemonRequest, Responder)>>,
    slow: String,
}

impl SlowDaemon {
    pub(crate) fn over(inner: Arc<FakeDaemon>) -> Arc<Self> {
        Self::holding(inner, BOX_PROVIDERS_PATH)
    }

    pub(crate) fn holding(
        inner: Arc<FakeDaemon>,
        path: &str,
    ) -> Arc<Self> {
        Arc::new(Self {
            inner,
            waiting: Mutex::default(),
            slow: path.to_owned(),
        })
    }

    pub(crate) fn inner(&self) -> &FakeDaemon {
        &self.inner
    }

    pub(crate) async fn until_asked(&self) {
        while self.held().is_empty() {
            tokio::task::yield_now().await;
        }
    }

    pub(crate) fn release(&self) {
        let waiting = std::mem::take(&mut *self.held());
        for (request, respond) in waiting {
            self.inner.request(request, respond);
        }
    }

    fn held(&self) -> MutexGuard<'_, Vec<(DaemonRequest, Responder)>> {
        self.waiting.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

impl DaemonTransport for SlowDaemon {
    fn request(
        &self,
        request: DaemonRequest,
        respond: Responder,
    ) {
        if request.target().as_str() == self.slow {
            return self.held().push((request, respond));
        }
        self.inner.request(request, respond);
    }

    fn relay_endpoint(
        &self,
        scope: &RelayScope,
    ) -> protocol::Result<RelayEndpoint> {
        self.inner.relay_endpoint(scope)
    }
}
