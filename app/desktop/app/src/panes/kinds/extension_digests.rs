use std::sync::Arc;

use panehost::{Found, PaneMenus, UiDigests};
use protocol::{ExtensionId, HostId};
use store::extensions::HostExtensionSet;
use tokio::runtime::Handle;

pub(crate) struct ExtensionDigests {
    set: Arc<HostExtensionSet>,
    runtime: Handle,
    menus: Option<PaneMenus>,
}

impl ExtensionDigests {
    pub(crate) fn new(
        set: Arc<HostExtensionSet>,
        runtime: Handle,
    ) -> Self {
        Self {
            set,
            runtime,
            menus: None,
        }
    }

    pub(crate) fn declaring(
        self,
        menus: PaneMenus,
    ) -> Self {
        Self {
            menus: Some(menus),
            ..self
        }
    }
}

impl UiDigests for ExtensionDigests {
    fn digest(
        &self,
        (host, extension): (HostId, ExtensionId),
        found: Found,
    ) {
        let set = Arc::clone(&self.set);
        let menus = self.menus.clone();
        self.runtime.spawn(async move {
            let digest = set.ui_digest(&host, extension.as_str()).await;
            declare_menus(
                menus.as_ref().filter(|_| digest.is_ok()),
                &set,
                (&host, &extension),
            );
            found(digest.map_err(|error| protocol::Error::HostUnavailable(Box::new(error))));
        });
    }
}

fn declare_menus(
    menus: Option<&PaneMenus>,
    set: &HostExtensionSet,
    (host, extension): (&HostId, &ExtensionId),
) {
    let Some(menus) = menus else {
        return;
    };
    menus.declared().declare(
        (host.clone(), extension.clone()),
        set.menu_items(host, extension.as_str()),
    );
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;

    use protocol::{DaemonRequest, DaemonTransport, RelayEndpoint, RelayScope, Responder};
    use tokio::sync::oneshot;

    use super::*;

    struct Askers(Mutex<Vec<String>>);

    impl DaemonTransport for Askers {
        fn request(
            &self,
            request: DaemonRequest,
            respond: Responder,
        ) {
            self.0.lock().unwrap().push(request.host().to_string());
            respond(Err(protocol::Error::Timeout));
        }

        fn relay_endpoint(
            &self,
            scope: &RelayScope,
        ) -> protocol::Result<RelayEndpoint> {
            self.0.lock().unwrap().push(scope.host().to_string());
            Err(protocol::Error::Timeout)
        }
    }

    #[tokio::test]
    async fn an_unreachable_host_has_no_bundle_and_is_asked_only_for_its_own_extensions() {
        let askers = Arc::new(Askers(Mutex::new(Vec::new())));
        let set = HostExtensionSet::new(Arc::clone(&askers) as Arc<dyn DaemonTransport>);
        let digests = ExtensionDigests::new(Arc::new(set), Handle::current());
        let (sender, receiver) = oneshot::channel();
        let owner = (
            HostId::new("build-box").unwrap(),
            ExtensionId::new("git").unwrap(),
        );
        digests.digest(
            owner,
            Box::new(move |digest| assert!(sender.send(digest).is_ok())),
        );
        assert!(matches!(
            receiver.await.unwrap(),
            Err(protocol::Error::HostUnavailable(_))
        ));
        let asked = askers.0.lock().unwrap();
        assert!(!asked.is_empty());
        assert!(asked.iter().all(|asked| asked == "build-box"), "{asked:?}");
    }
}
