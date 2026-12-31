use std::path::Path;
use std::sync::Arc;

use pagefeed::ExtensionDigests;
use panehost::{
    Config, DirBundle, ExtensionBundles, PaneBundles, PaneHost, PaneProtocol, PaneTables,
    register_core_panes,
};
use protocol::HostId;
use webview::{HostConfig, PageEvent};

use crate::phone::link::connection::Connection;
use crate::phone::link::error::Result;

const SCHEME: &str = "crowbar";
pub(super) const THIS_PHONE: &str = "local";
const CHAT: &str = "chat/index.html";
const PAGES: &str = "webview";

impl Connection {
    pub fn page_host(
        &self,
        (dist, state): (&Path, &Path),
        open: impl FnOnce(HostConfig) -> webview::Result<webview::Host>,
    ) -> Result<PaneHost> {
        let tables = PaneTables::default();
        let (extensions, runtime) = (Arc::clone(&self.extensions), self.runtime.handle().clone());
        let digests = ExtensionDigests::new(extensions, runtime, &tables);
        let bundles = PaneBundles {
            core: Arc::new(DirBundle::new(dist)),
            extensions: ExtensionBundles::new(Arc::new(digests)),
        };
        let daemons = Arc::clone(&self.daemons);
        let protocol = PaneProtocol::new(SCHEME, Arc::clone(&daemons), bundles, tables.clone());
        let webviews = open(HostConfig {
            scheme: SCHEME.into(),
            protocol: Arc::new(protocol),
            data_dir: Some(state.join(PAGES)),
        })?;
        let config = Config {
            scheme: SCHEME.into(),
            host: HostId::new(THIS_PHONE).map_err(panehost::Error::from)?,
            page_handler: Some(Arc::new(stays_in_the_app)),
        };
        let mut host = PaneHost::new(config, webviews, tables, daemons);
        register_core_panes(host.registry_mut(), CHAT)?;
        Ok(host)
    }
}

fn stays_in_the_app(event: PageEvent) -> bool {
    match event {
        PageEvent::Navigating(link) => platform::follow_link(&link, None),
        _ => true,
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use webview::MockPlatform;

    use super::*;
    use crate::phone::link::error::Error;
    use crate::phone::shown::test_support::linked::started;

    const PLACES: (&str, &str) = (
        "/nonexistent-crowbar-home/dist",
        "/nonexistent-crowbar-home",
    );

    #[test]
    fn the_app_s_pages_are_served_from_beside_it_and_kept_in_its_home() {
        let mut asked = Vec::new();
        let open = |config: HostConfig| {
            asked.push((config.scheme, config.data_dir));
            Ok(webview::Host::with_platform(Rc::new(
                MockPlatform::default(),
            )))
        };
        let places = (Path::new(PLACES.0), Path::new(PLACES.1));
        assert!(started(&[]).page_host(places, open).is_ok());
        let kept = Path::new(PLACES.1).join("webview");
        assert_eq!(asked, [("crowbar".to_owned(), Some(kept))]);
        let refused = started(&[]).page_host(places, |_| Err(webview::Error::HostStopped));
        assert!(matches!(refused, Err(Error::WebView(_))));
    }

    #[test]
    fn a_page_can_do_all_but_lead_the_app_elsewhere() {
        for (event, stays) in [
            (PageEvent::Pressed, true),
            (
                PageEvent::Navigating("crowbar://local/panes/core/chat/index.html".into()),
                true,
            ),
        ] {
            assert_eq!(stays_in_the_app(event), stays);
        }
    }
}
