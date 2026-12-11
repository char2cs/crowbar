use std::sync::Arc;

use daemonapi::Client;
use tokio::sync::OnceCell;

use crate::error::Result;
use crate::extensions::host_extensions::HostExtensions;

pub(crate) struct Connected {
    pub(crate) extensions: Arc<HostExtensions>,
    first_read: OnceCell<()>,
}

impl Connected {
    pub(crate) fn new(client: Client) -> Self {
        Self {
            extensions: Arc::new(HostExtensions::new(client)),
            first_read: OnceCell::new(),
        }
    }

    pub(crate) async fn connect_once(&self) -> Result<()> {
        self.first_read
            .get_or_try_init(|| self.extensions.connect())
            .await
            .copied()
    }
}
