use std::sync::Arc;

use tokio::runtime::Handle;

use crate::error::Error;
use crate::relay::accept::listening::bind_at_once;
use crate::relay::grants::ExactOrigins;
use crate::relay::{Relay, RelayConfig};
use crate::transport::Transport;

impl Relay {
    pub fn open(
        runtime: &Handle,
        transport: Arc<Transport>,
        origin: &str,
    ) -> Result<Self, Error> {
        let _entered = runtime.enter();
        let listener = bind_at_once().map_err(Error::Bind)?;
        let policy = ExactOrigins::new(vec![origin.to_owned()], origin);
        Self::start_on(
            listener,
            transport,
            Arc::new(policy),
            RelayConfig::default(),
        )
    }

    pub async fn serve(
        transport: Arc<Transport>,
        origin: &str,
    ) -> Result<Self, Error> {
        let policy = ExactOrigins::new(vec![origin.to_owned()], origin);
        Self::start(transport, Arc::new(policy), RelayConfig::default()).await
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::hosts::HostRegistry;
    use crate::transport::MemoryTokenStore;

    #[test]
    #[ignore = "real-infra: binds loopback TCP ports"]
    fn a_relay_is_open_before_its_runtime_has_run_anything() {
        let mut runtime = tokio::runtime::Builder::new_current_thread();
        let runtime = runtime.enable_all().build().unwrap();
        let hosts = Arc::new(HostRegistry::in_memory());
        let transport = Transport::remote_only(hosts, Arc::new(MemoryTokenStore::default()));
        let relay = Relay::open(runtime.handle(), Arc::new(transport), "crowbar://core");
        assert_ne!(relay.unwrap().addr().port(), 0);
    }
}
