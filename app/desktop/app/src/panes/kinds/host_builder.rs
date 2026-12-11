use std::path::Path;
use std::sync::Arc;

use panehost::{DirBundle, ExtensionBundles, PaneBundles, PaneHost, PaneProtocol, PaneTables};
use protocol::{DaemonTransport, ExtensionId, HostId};
use store::extensions::HostExtensionSet;
use webview::HostConfig;

use crate::app_options::AppOptions;
use crate::error::Result;
use crate::panes::kinds::core_panes::register_core_panes;
use crate::panes::kinds::desktop_reports::DesktopReports;

pub(crate) const WEBVIEW_DIR: &str = "webview";

const SCHEME: &str = "crowbar";

pub(crate) fn build_host(
    options: &AppOptions,
    (transport, reports): (Arc<dyn DaemonTransport>, DesktopReports),
    is_file: impl Fn(&Path) -> bool,
) -> Result<(PaneHost, ExtensionBundles)> {
    let extensions = ExtensionBundles::default();
    let tables = PaneTables::default();
    let bundles = PaneBundles {
        core: Arc::new(DirBundle::new(
            options.resolve_panes_dir(std::env::current_exe().ok().as_deref(), is_file)?,
        )),
        extensions: extensions.clone(),
    };
    let protocol = PaneProtocol::new(SCHEME, Arc::clone(&transport), bundles, tables.clone());
    let webviews = webview::Host::native(HostConfig {
        scheme: SCHEME.into(),
        protocol: Arc::new(protocol),
        data_dir: Some(options.state_dir().join(WEBVIEW_DIR)),
    })?;
    webviews.follow_caret(reports.caret)?;
    webviews.follow_motion(reports.motion)?;
    let config = panehost::Config {
        scheme: SCHEME.into(),
        host: HostId::new("local")?,
        page_handler: Some(Arc::new(|event| match event {
            webview::PageEvent::Navigating(link) => platform::follow_link(&link, None),
            _ => true,
        })),
    };
    let mut host = PaneHost::new(config, webviews, tables, transport);
    register_core_panes(host.registry_mut(), &options.chat_entry)?;
    host.set_keybindings(keymap::Keymap::defaults().forwarded(&[]))?;
    Ok((host, extensions))
}

pub(crate) async fn publish_ui_digests(
    set: &HostExtensionSet,
    bundles: &ExtensionBundles,
    host: &HostId,
) {
    match set.ui_digests(host).await {
        Ok(digests) => digests
            .into_iter()
            .for_each(|digest| publish_one(bundles, host, digest)),
        Err(error) => {
            tracing::warn!(%host, %error, "the extensions of this host are not reachable");
        },
    }
}

fn publish_one(
    bundles: &ExtensionBundles,
    host: &HostId,
    (id, digest): (String, String),
) {
    match ExtensionId::new(&id) {
        Ok(extension) => bundles.publish((host.clone(), extension), digest),
        Err(error) => tracing::warn!(%host, %id, %error, "an extension id is not addressable"),
    }
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;
    use std::sync::Mutex;

    use protocol::{DaemonRequest, RelayEndpoint, RelayScope, Responder};

    use super::*;
    use crate::error::Error;
    use crate::test_support::NoDaemon;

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
            _scope: &RelayScope,
        ) -> protocol::Result<RelayEndpoint> {
            Err(protocol::Error::Timeout)
        }
    }

    #[tokio::test]
    async fn an_unreachable_host_is_asked_for_its_own_extensions_only() {
        let askers = Arc::new(Askers(Mutex::new(Vec::new())));
        let set = HostExtensionSet::new(Arc::clone(&askers) as Arc<dyn DaemonTransport>);
        let host = HostId::new("build-box").unwrap();
        publish_ui_digests(&set, &ExtensionBundles::default(), &host).await;
        let asked = askers.0.lock().unwrap();
        assert!(!asked.is_empty());
        assert!(asked.iter().all(|asked| asked == "build-box"), "{asked:?}");
    }

    fn options(panes: PathBuf) -> AppOptions {
        AppOptions {
            panes_dir: Some(panes),
            chat_entry: "chat/index.html".into(),
            home: PathBuf::from("/nonexistent-home"),
            daemon_binary: None,
        }
    }

    #[test]
    fn a_missing_bundle_stops_the_host_before_any_web_view_exists() {
        let missing = PathBuf::from("/nonexistent-crowbar-panes");
        let transport = Arc::new(NoDaemon::timing_out());
        let reports = DesktopReports {
            caret: Arc::new(|_| ()),
            motion: Arc::new(|_| ()),
        };
        let error =
            build_host(&options(missing.clone()), (transport, reports), |_| false).unwrap_err();
        assert!(
            matches!(&error, Error::PanesMissing(entry) if entry.starts_with(&missing)),
            "{error}"
        );
    }
}
