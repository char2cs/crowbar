use crate::extensions::runtime::host::host_extension_set::HostExtensionSet;
use crate::model::live::ChangeSignal;

impl HostExtensionSet {
    pub(crate) fn wake(
        &self,
        signal: ChangeSignal,
    ) {
        self.on_contributions(move |_, _| signal());
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;
    use std::sync::atomic::{AtomicUsize, Ordering};

    use daemonapi::FakeDaemon;
    use protocol::{DaemonTransport, HostId};

    use super::*;

    fn counting(count: &Arc<AtomicUsize>) -> ChangeSignal {
        let count = Arc::clone(count);
        Arc::new(move || {
            count.fetch_add(1, Ordering::SeqCst);
        })
    }

    #[tokio::test]
    async fn the_signal_fires_once_for_each_contribution_read() {
        let daemon = FakeDaemon::shared();
        daemon.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[]}"#,
        );
        daemon.ok(
            "GET",
            "/v1/extensions",
            r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#,
        );
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let set = HostExtensionSet::new(transport);
        let woken = Arc::new(AtomicUsize::new(0));
        set.wake(counting(&woken));
        let host = HostId::new("lab").unwrap();
        set.on(&host).connect().await.unwrap();
        assert_eq!(woken.load(Ordering::SeqCst), 1);
    }
}
