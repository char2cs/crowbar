use std::path::{Path, PathBuf};

use protocol::{ExtensionId, HostId};
use webkit2gtk::{SettingsExt as _, WebViewExt as _};
use wry::WebViewExtUnix as _;

use crate::hosted_page::view::Kind;

pub(in super::super) fn forbid_dns_prefetching(
    view: &wry::WebView,
    kind: &Kind,
) {
    if !matches!(kind, Kind::Extension { .. }) {
        return;
    }
    if let Some(settings) = view.webview().settings() {
        settings.set_enable_dns_prefetching(false);
    }
}

pub(in super::super) fn data_dir(
    root: &Path,
    (host, extension): (&HostId, &ExtensionId),
    install: &str,
) -> PathBuf {
    root.join("ext")
        .join(host.as_str())
        .join(extension.as_str())
        .join(install)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_extension_stores_its_data_under_host_extension_and_install() {
        let host = HostId::new("build-box").unwrap();
        let git = ExtensionId::new("git").unwrap();
        let dir = data_dir(Path::new("/data"), (&host, &git), "i1");
        assert_eq!(dir, Path::new("/data/ext/build-box/git/i1"));
        assert_ne!(dir, data_dir(Path::new("/data"), (&host, &git), "i2"));
    }
}
