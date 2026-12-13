use std::path::Path;
use std::sync::Arc;

use panehost::{DirBundle, ExtensionBundles, PaneBundles, PaneHost, PaneProtocol};
use protocol::HostId;
use webview::HostConfig;

use crate::app_options::AppOptions;
use crate::error::Result;
use crate::panes::kinds::core_panes::register_core_panes;
use crate::panes::kinds::host_inputs::HostInputs;

pub(crate) const WEBVIEW_DIR: &str = "webview";

const SCHEME: &str = "crowbar";

pub(crate) fn build_host(
    options: &AppOptions,
    inputs: HostInputs,
    is_file: impl Fn(&Path) -> bool,
) -> Result<PaneHost> {
    let HostInputs {
        transport,
        reports,
        tables,
        digests,
    } = inputs;
    let bundles = PaneBundles {
        core: Arc::new(DirBundle::new(
            options.resolve_panes_dir(std::env::current_exe().ok().as_deref(), is_file)?,
        )),
        extensions: ExtensionBundles::new(Arc::new(digests)),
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
    Ok(host)
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;

    use panehost::PaneTables;
    use protocol::DaemonTransport;
    use store::extensions::HostExtensionSet;

    use super::*;
    use crate::error::Error;
    use crate::panes::kinds::desktop_reports::DesktopReports;
    use crate::panes::kinds::extension_digests::ExtensionDigests;
    use crate::test_support::NoDaemon;

    fn options(panes: PathBuf) -> AppOptions {
        AppOptions {
            panes_dir: Some(panes),
            chat_entry: "chat/index.html".into(),
            home: PathBuf::from("/nonexistent-home"),
            daemon_binary: None,
        }
    }

    fn silent_reports() -> DesktopReports {
        DesktopReports {
            caret: Arc::new(|_| ()),
            motion: Arc::new(|_| ()),
        }
    }

    #[test]
    fn a_missing_bundle_stops_the_host_before_any_web_view_exists() {
        let missing = PathBuf::from("/nonexistent-crowbar-panes");
        let transport = Arc::new(NoDaemon::timing_out());
        let runtime = tokio::runtime::Builder::new_current_thread()
            .build()
            .unwrap();
        let set = HostExtensionSet::new(Arc::clone(&transport) as Arc<dyn DaemonTransport>);
        let tables = PaneTables::default();
        let digests = ExtensionDigests::new(
            Arc::new(set),
            runtime.handle().clone(),
            (tables.menus.clone(), tables.installs.clone()),
        );
        let inputs = HostInputs {
            transport,
            reports: silent_reports(),
            tables,
            digests,
        };
        let error = build_host(&options(missing.clone()), inputs, |_| false).unwrap_err();
        let Error::PanesMissing(entry) = &error else {
            panic!("{error}");
        };
        assert!(entry.starts_with(&missing), "{entry:?}");
    }
}
